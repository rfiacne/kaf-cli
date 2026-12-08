package converter

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/ystyle/kaf-cli/internal/model"
	"github.com/ystyle/kaf-cli/internal/progress"
	"github.com/ystyle/kaf-cli/internal/utils"
)

// Dispatcher 按 book.Format 生成需要的格式。
type Dispatcher struct {
	Book *model.Book

	// 以下几个是测试注入点,为 nil 时使用真实实现。
	//
	// 存在的理由:多格式失败聚合是命令行退出码和 mcp 调用结果的判断依据,
	// 而用真实转换器很难构造出"一个格式失败、其他格式成功"这种组合
	// (需要撑满磁盘这类不可控条件)。这几条路径不能只靠推理保证。
	buildEpub   func(context.Context, model.Book) error
	buildAzw3   func(context.Context, model.Book) error
	buildMobi   func(context.Context, model.Book) error
	convertMobi func(ctx context.Context, epubPath, lang string, p *progress.Printer) error
	// lookKindlegen 注入后可以在"有 kindlegen"和"没有"两条路径之间切换。
	lookKindlegen func() string
}

// Convert 生成配置要求的全部格式。
//
// 单个格式失败不会中断其余格式,所有失败会合并成一个 error 返回,
// 命令行退出码和 mcp 的调用结果都据此判断。
// 进度信息写到 book.Printer;ctx 取消时不再启动后续格式。
func (d *Dispatcher) Convert(ctx context.Context) error {
	if d.Book == nil {
		return errors.New("book 不能为 nil")
	}
	book := d.Book
	p := book.Printer

	buildEpub, buildAzw3, buildMobi := d.buildEpub, d.buildAzw3, d.buildMobi
	if buildEpub == nil {
		buildEpub = NewEpubConverter().Build
	}
	if buildAzw3 == nil {
		buildAzw3 = NewAzw3Converter().Build
	}
	if buildMobi == nil {
		buildMobi = NewMobiConverter().Build
	}
	convertMobi := d.convertMobi
	if convertMobi == nil {
		convertMobi = ConvertToMobi
	}
	lookKindlegen := d.lookKindlegen
	if lookKindlegen == nil {
		lookKindlegen = utils.LookKindlegen
	}

	// 联网生成的封面是临时文件,转换结束后统一清理。
	defer func() {
		if book.CoverTempDir == "" {
			return
		}
		if err := os.RemoveAll(book.CoverTempDir); err != nil {
			p.Printf("清理封面临时目录失败: %v", err)
		}
		book.CoverTempDir = ""
	}()

	start := time.Now()
	p.Println()

	wantEpub, isMobi, isAzw3 := formatsToBuild(book.Format)
	kindlegen := lookKindlegen()
	// kindlegen 是从 epub 转 mobi 的:要 mobi 且有 kindlegen 时,即使没点名 epub
	// 也得先产出它。没有 kindlegen 时由第三方库直接生成 mobi,不需要 epub。
	isEpub := wantEpub || (isMobi && kindlegen != "")

	var errs []error

	if isEpub {
		if err := buildEpub(ctx, *book); err != nil {
			errs = append(errs, fmt.Errorf("生成epub失败: %w", err))
		} else {
			p.Println()
		}
	}

	if isAzw3 {
		if err := checkCancel(ctx); err != nil {
			errs = append(errs, err)
		} else if err := buildAzw3(ctx, *book); err != nil {
			errs = append(errs, fmt.Errorf("生成azw3失败: %w", err))
		}
	}

	if isMobi {
		// 有 kindlegen 时由 epub 转换(质量最好),否则退回第三方库生成。
		if err := checkCancel(ctx); err != nil {
			errs = append(errs, err)
		} else if kindlegen != "" {
			if err := convertMobi(ctx, book.Out+".epub", book.Lang, p); err != nil {
				errs = append(errs, err)
			}
		} else if err := buildMobi(ctx, *book); err != nil {
			errs = append(errs, fmt.Errorf("生成mobi失败: %w", err))
		}
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}

	p.Println("\n转换完成! 总耗时:", time.Since(start))
	return nil
}

// formatsToBuild 返回用户点名要产出的格式:epub、mobi、azw3。
//
// 取值是逗号分隔的格式名,空格与认不出的名字忽略。mobi 不顺带要 epub,
// 要不要额外产出 epub 取决于有没有 kindlegen,那由 Convert 判断。
// 一个名字都认不出来时按 all 处理,与历史行为一致。
func formatsToBuild(format string) (buildEpub, buildMobi, buildAzw3 bool) {
	for _, name := range strings.Split(format, ",") {
		switch strings.TrimSpace(name) {
		case "epub":
			buildEpub = true
		case "mobi":
			buildMobi = true
		case "azw3":
			buildAzw3 = true
		}
	}
	if !buildEpub && !buildMobi && !buildAzw3 {
		return true, true, true
	}

	return buildEpub, buildMobi, buildAzw3
}
