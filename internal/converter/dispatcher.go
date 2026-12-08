package converter

import (
	"context"
	"errors"
	"fmt"
	"os"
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

	isEpub, isMobi, isAzw3 := formatsToBuild(book.Format)
	kindlegen := lookKindlegen()
	// 只要 mobi 且没有 kindlegen 时用第三方库直接生成,不必先产出 epub。
	if book.Format == "mobi" && kindlegen == "" {
		isEpub = false
	}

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

// formatsToBuild 返回指定格式需要产出的文件类型:epub、mobi、azw3。
// 未知取值按 all 处理,与历史行为一致。
func formatsToBuild(format string) (buildEpub, buildMobi, buildAzw3 bool) {
	switch format {
	case "epub":
		return true, false, false
	case "mobi":
		return true, true, false
	case "azw3":
		return false, false, true
	default:
		return true, true, true
	}
}
