// Package core 是转换流程的前半段:配置校验与 txt 解析。
//
// 本包不会 panic、不会调用 os.Exit,所有失败都以 error 返回。
package core

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/ystyle/kaf-cli/internal/cover"
	"github.com/ystyle/kaf-cli/internal/model"
	"github.com/ystyle/kaf-cli/internal/utils"
)

// bookInfoReg 从知轩藏书风格的文件名里提取书名和作者,
// 例: 《希灵帝国》（校对版全本）作者：远瞳.txt
var bookInfoReg = regexp.MustCompile(`《(.*)》.*作者[：:](.*).txt`)

// defaultAuthor 是默认作者名,同时用于判断"用户其实还没填作者"。
const defaultAuthor = "YSTYLE"

// Check 校验输入、识别书名和作者(正文开头优先、文件名回退,见 detect.go)、
// 补齐默认值、处理封面并编译正则。生成在线封面是一个网络请求,受 ctx 控制。
func Check(ctx context.Context, book *model.Book, version string) error {
	if book == nil {
		return errors.New("book 不能为 nil")
	}
	book.Version = version
	if err := validateInput(book); err != nil {
		return err
	}
	parseBookInfoFromContent(book)
	parseBookInfoFromFilename(book)
	setDefaultValues(book)
	if err := validateOutputDir(book); err != nil {
		return err
	}
	if err := handleCover(ctx, book); err != nil {
		return err
	}
	return compileRegex(book)
}

func validateInput(book *model.Book) error {
	if !strings.HasSuffix(book.Filename, ".txt") {
		return fmt.Errorf("%w: %s", model.ErrNotTxtFile, book.Filename)
	}
	return validateEncoding(book)
}

// parseBookInfoFromFilename 从文件名推断书名和作者,已显式指定的值不覆盖;
// 先跑的 parseBookInfoFromContent 已填过的值同样不覆盖(正文识别优于文件名)。
// 书名彻底识别不出时保底为「文件名去扩展名」。
func parseBookInfoFromFilename(book *model.Book) {
	title, author := extractMetaFromFilename(book.Filename, maxTitleLen(book))
	if title != "" && book.Bookname == "" {
		book.Bookname = title
	}
	if author != "" && (book.Author == "" || book.Author == defaultAuthor) {
		book.Author = author
	}
	if book.Bookname == "" {
		base := filepath.Base(book.Filename)
		book.Bookname = strings.TrimSuffix(base, filepath.Ext(base))
	}
}

func setDefaultValues(book *model.Book) {
	if book.Out == "" {
		// 只有自动派生的输出名需要清洗:书名可能来自文件名里的《...》,
		// 完全可能带 / : ? 或 ".."。调用方显式传的 -out 是路径,原样尊重。
		book.Out = utils.SanitizeFileName(book.Bookname, "book")
	}
	stripDuplicatedFormatExt(book)
	book.Lang = parseLang(book.Lang)
}

// formatExts 是产物会拼上的扩展名。产物名是"输出名 + 扩展名",所以输出名
// 自己带同样的扩展名会得到 书.epub.epub —— 用户写 -out 书.epub 要的是 书.epub。
var formatExts = []string{".epub", ".mobi", ".azw3"}

// stripDuplicatedFormatExt 去掉输出名末尾重复的格式后缀。
// 只认这三种后缀:书名里的其它点(书.tar、第2.0版)一律不动。
func stripDuplicatedFormatExt(book *model.Book) {
	ext := filepath.Ext(book.Out)
	if ext == "" {
		return
	}
	for _, formatExt := range formatExts {
		if !strings.EqualFold(ext, formatExt) {
			continue
		}
		trimmed := strings.TrimSuffix(book.Out, ext)
		if trimmed == "" {
			// 整个名字就是一个后缀,去掉就什么都不剩了,原样保留。
			return
		}
		book.Out = trimmed
		// 改了用户传进来的值就要说一声。产物实际扩展名由 -format 决定,
		// 这里不猜具体名字,只说后缀按基础名处理了。
		book.Warnings = append(book.Warnings,
			fmt.Sprintf("输出名 %s 的 %s 后缀已按基础名处理(产物会重新拼接格式后缀)", trimmed+ext, ext))
		return
	}
}

// genCover 是 cover.GenCover 的引用,只是为了在测试里替换成
// "封面服务不可用"而不用真去联网。
var genCover = cover.GenCover

// validateOutputDir 在解析开始之前确认输出目录存在。
// 产物真正落盘是在整本书解析完之后,目录不存在的话要白等几十秒
// 才看到一句 "The system cannot find the path specified",又慢又看不出该干什么。
func validateOutputDir(book *model.Book) error {
	dir := filepath.Dir(book.Out)
	info, err := os.Stat(dir)
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("输出目录不存在: %s(请先建好目录,或者改一下 -out)", dir)
	}
	if err != nil {
		return fmt.Errorf("检查输出目录 %s 失败: %w", dir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("输出目录 %s 不是一个目录", dir)
	}
	return nil
}

// handleCover 处理封面配置:空值和 none 表示不使用, gen/orly 表示联网生成,
// 其他值按本地文件处理。封面只是装饰,拿不到不该让整本书转不出来,
// 所以除取消之外均降级为无封面并记一条 Warnings。
func handleCover(ctx context.Context, book *model.Book) error {
	switch book.Cover {
	case "", "none":
		book.Cover = ""
	case "gen", "orly":
		cover, dir, err := genCover(ctx, book.Bookname, book.Author, book.CoverOrlyColor, book.CoverOrlyIdx)
		if err != nil {
			// 取消必须原样传播:那是调用方主动停手,不是封面服务不可用。
			if ctxErr := ctx.Err(); ctxErr != nil {
				return fmt.Errorf("生成封面已取消: %w", ctxErr)
			}
			// 封面服务挂了、离线、返回错误页都不该毁掉一整本书的转换。
			book.Cover = ""
			book.Warnings = append(book.Warnings, fmt.Sprintf("在线封面生成失败(%v),已改用无封面继续转换", err))
			return nil
		}
		book.Cover = cover
		book.CoverTempDir = dir
	default:
		exists, err := utils.IsExists(book.Cover)
		if err != nil {
			return fmt.Errorf("检查封面文件失败: %w", err)
		}
		if !exists {
			// 默认的 cover.png 找不到是常态(拖拽模式),不需要刷屏;
			// 用户显式指定的路径找不到多半是打错字,必须说一声。
			if book.Cover != model.DefaultCoverFile {
				book.Warnings = append(book.Warnings, fmt.Sprintf("指定的封面 %s 不存在,已改用无封面继续转换", book.Cover))
			}
			book.Cover = ""
		}
	}
	return nil
}

var (
	defaultChapterReg   = regexp.MustCompile(model.DefaultMatchTips)
	defaultVolumeReg    = regexp.MustCompile(model.VolumeMatch)
	defaultExclusionReg = regexp.MustCompile(model.DefaultExclusion)
)

// compileRegex 编译章节、卷、排除三类正则,任一非法时立即返回错误,
// 避免运行到一半才静默地产出空章节列表。默认规则直接复用包级编译结果。
func compileRegex(book *model.Book) error {
	if book.Match == "" {
		book.Match = model.DefaultMatchTips
	}
	if book.Match == model.DefaultMatchTips {
		book.Reg = defaultChapterReg
	} else {
		chapterReg, err := regexp.Compile(book.Match)
		if err != nil {
			return fmt.Errorf("章节匹配规则 %s 无效: %w", book.Match, err)
		}
		book.Reg = chapterReg
	}

	if book.VolumeMatch == model.VolumeMatch {
		book.VolumeReg = defaultVolumeReg
	} else {
		volumeReg, err := regexp.Compile(book.VolumeMatch)
		if err != nil {
			return fmt.Errorf("卷匹配规则 %s 无效: %w", book.VolumeMatch, err)
		}
		book.VolumeReg = volumeReg
	}

	if book.ExclusionPattern == "" || book.ExclusionPattern == "false" {
		book.ExclusionReg = nil
		return nil
	}
	if book.ExclusionPattern == model.DefaultExclusion {
		book.ExclusionReg = defaultExclusionReg
		return nil
	}
	exclusionReg, err := regexp.Compile(book.ExclusionPattern)
	if err != nil {
		return fmt.Errorf("排除规则 %s 无效: %w", book.ExclusionPattern, err)
	}
	book.ExclusionReg = exclusionReg
	return nil
}
