package converter

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/go-shiori/go-epub"

	"github.com/ystyle/kaf-cli/internal/model"
	"github.com/ystyle/kaf-cli/internal/style"
	"github.com/ystyle/kaf-cli/internal/utils"
)

// EpubConverter 生成 epub 格式。
type EpubConverter struct {
	HTMLTitleStart  string // epub 专属章节标题标签
	HTMLTitleEnd    string
	HTMLVolumeStart string // epub 专属卷标题标签
	HTMLVolumeEnd   string
}

// NewEpubConverter 返回一个使用默认标题标签的 epub 转换器。
func NewEpubConverter() *EpubConverter {
	return &EpubConverter{
		HTMLTitleStart:  `<h3 class="title">`,
		HTMLTitleEnd:    "</h3>",
		HTMLVolumeStart: `<h2 class="volume">`,
		HTMLVolumeEnd:   "</h2>",
	}
}

func (convert EpubConverter) wrapTitle(title, content string, separateNumber, isVolume bool) string {
	var buff bytes.Buffer

	if isVolume {
		// 卷名使用专门的样式
		buff.WriteString(convert.HTMLVolumeStart)
		buff.WriteString(escapeHTMLText(title))
		buff.WriteString(convert.HTMLVolumeEnd)
		buff.WriteString(content)
		return buff.String()
	}

	if separateNumber {
		// 尝试分离章节序号和标题
		number, text := parseChapterTitle(title)
		buff.WriteString(convert.HTMLTitleStart)
		if number != "" {
			// 有序号,将序号和标题分开显示
			buff.WriteString(`<span class="chapter-number">`)
			buff.WriteString(escapeHTMLText(number))
			buff.WriteString(`</span>`)
			if text != "" {
				buff.WriteString(escapeHTMLText(text))
			}
		} else {
			// 无序号,直接显示标题
			buff.WriteString(escapeHTMLText(title))
		}
		buff.WriteString(convert.HTMLTitleEnd)
	} else {
		// 不分离,直接显示标题
		buff.WriteString(convert.HTMLTitleStart)
		buff.WriteString(escapeHTMLText(title))
		buff.WriteString(convert.HTMLTitleEnd)
	}
	buff.WriteString(content)
	return buff.String()
}

// 章节序号的几种写法。每个标题都要匹配,因此只编译一次。
var (
	// 第X章/回/节/集
	chapterNumberReg = regexp.MustCompile(`^(第[0-9一二三四五六七八九十零〇百千两 ]+[章回节集])\s*(.*)$`)
	// 数字. 或 数字、(使用 rune 拼接以支持中文顿号)
	digitNumberReg = regexp.MustCompile(`^(\d+[.` + string(rune(0x3001)) + `])\s*(.*)$`)
	// 中文数字. 或 中文数字、
	cnNumberReg = regexp.MustCompile(`^([一二三四五六七八九十]+[.` + string(rune(0x3001)) + `])\s*(.*)$`)
	// 特殊章节名(引子、楔子、序章等)
	specialTitleReg = regexp.MustCompile(`^(引子|楔子|序章|最终章|完本感言|番外)\s*(.*)$`)
)

// parseChapterTitle 解析章节标题,返回序号和标题。
// 支持的格式:
//
//	"第一章 标题" -> number="第一章", text="标题"
//	"第1章 标题"  -> number="第1章", text="标题"
//	"1. 标题"     -> number="1.", text="标题"
//	"一、标题"     -> number="一、", text="标题"
//	"引子"        -> number="引子", text=""
//	"卷名"        -> number="", text="卷名"(没有匹配到序号)
func parseChapterTitle(title string) (number, text string) {
	for _, re := range []*regexp.Regexp{chapterNumberReg, digitNumberReg, cnNumberReg} {
		if matches := re.FindStringSubmatch(title); matches != nil {
			return matches[1], matches[2]
		}
	}
	if matches := specialTitleReg.FindStringSubmatch(title); matches != nil {
		return matches[1], matches[2]
	}
	// 没有匹配到序号格式,返回空序号
	return "", title
}

// Build 生成 epub 文件。进度信息写到 book.Printer,ctx 取消时写完当前章节就退出。
func (convert EpubConverter) Build(ctx context.Context, book model.Book) error {
	p := book.Progress()
	p.Println("正在生成epub")
	start := time.Now()

	tempDir, err := os.MkdirTemp("", "kaf-cli")
	if err != nil {
		return fmt.Errorf("创建临时文件夹失败: %w", err)
	}
	defer func() {
		// 临时目录只是样式文件的中转站,清理失败不影响产物,提示即可。
		if cerr := os.RemoveAll(tempDir); cerr != nil {
			p.Printf("清理临时目录失败: %v", cerr)
		}
	}()

	e, err := epub.NewEpub(book.Bookname)
	if err != nil {
		return fmt.Errorf("创建epub失败: %w", err)
	}
	e.SetLang(book.Lang)
	e.SetAuthor(book.Author)

	options := styleOptions(book)
	// 嵌入字体:成功嵌入后正文使用 embedfont 字体族。
	fontFile, err := embedFont(e, book)
	if err != nil {
		return err
	}
	var fontFace string
	if fontFile != "" {
		options.FontFamily = style.EmbeddedFontFamily
		fontFace = options.FontFace(fontFile)
	}

	// 先套用默认样式模板,再拼接用户自定义 CSS,顺序不能颠倒:
	// 用户 CSS 里的 %(如 width: 100%)不能进入格式化。
	cssContent, err := options.Finalize(options.EpubCSS() + fontFace)
	if err != nil {
		return err
	}

	pageStylesFile := filepath.Join(tempDir, "page_styles.css")
	if err = os.WriteFile(pageStylesFile, []byte(cssContent), 0o600); err != nil {
		return fmt.Errorf("无法写入样式文件: %w", err)
	}
	css, err := e.AddCSS(pageStylesFile, "")
	if err != nil {
		return fmt.Errorf("无法写入样式文件: %w", err)
	}

	if book.Cover != "" {
		img, err := e.AddImage(book.Cover, filepath.Base(book.Cover))
		if err != nil {
			return fmt.Errorf("添加封面失败: %w", err)
		}
		if err := e.SetCover(img, ""); err != nil {
			return fmt.Errorf("设置封面失败: %w", err)
		}
	}

	for i, section := range book.SectionList {
		if i%64 == 0 {
			if err := checkCancel(ctx); err != nil {
				return err
			}
		}
		if len(section.Sections) == 0 {
			_, err := e.AddSection(
				convert.wrapTitle(section.Title, section.Content, book.SeparateChapterNumber, false),
				section.Title,
				"",
				css,
			)
			if err != nil {
				return fmt.Errorf("写入章节失败(%s): %w", section.Title, err)
			}
			continue
		}

		// 这是一个卷(包含子章节)
		volumeFile, err := e.AddSection(
			convert.wrapTitle(section.Title, section.Content, book.SeparateChapterNumber, true),
			section.Title,
			"",
			css,
		)
		if err != nil {
			return fmt.Errorf("写入卷失败(%s): %w", section.Title, err)
		}
		for _, subsection := range section.Sections {
			_, err := e.AddSubSection(
				volumeFile,
				convert.wrapTitle(subsection.Title, subsection.Content, book.SeparateChapterNumber, false),
				subsection.Title,
				"",
				css,
			)
			if err != nil {
				return fmt.Errorf("写入章节失败(%s): %w", subsection.Title, err)
			}
		}
	}

	epubName := book.Out + ".epub"
	p.Println("正在生成电子书...")
	if err := e.Write(epubName); err != nil {
		return fmt.Errorf("写入epub失败(%s): %w", epubName, err)
	}
	p.Println("生成EPUB电子书耗时:", time.Since(start))
	return nil
}

// embedFont 尝试把字体文件嵌入 epub,返回库内分配的字体路径。
// 返回空字符串表示没有嵌入:未配置字体,或字体文件不存在(只提示不失败)。
func embedFont(e *epub.Epub, book model.Book) (string, error) {
	if book.Font == "" {
		return "", nil
	}
	exists, err := utils.IsExists(book.Font)
	if err != nil {
		return "", fmt.Errorf("检查字体文件失败: %w", err)
	}
	if !exists {
		book.Print("字体文件不存在,已跳过嵌入: " + book.Font)
		return "", nil
	}
	fontFile, err := e.AddFont(book.Font, "")
	if err != nil {
		return "", fmt.Errorf("嵌入字体失败: %w", err)
	}
	return fontFile, nil
}
