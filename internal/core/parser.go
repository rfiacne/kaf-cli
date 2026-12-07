package core

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/net/html/charset"
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"

	"github.com/ystyle/kaf-cli/internal/model"
	"github.com/ystyle/kaf-cli/internal/utils"
)

// sniffSize 是探测字符编码时采样的字节数。
const sniffSize = 1024

// nopCloser 用于"数据已经在内存里,没有东西需要关闭"的分支。
type nopCloser struct{}

func (nopCloser) Close() error { return nil }

// readTxt 打开 txt 文件并按需转码。
//
// UTF-8 走流式读取,此时返回的 io.Closer 负责关闭文件句柄;其他编码整体转码后
// 从内存读取,文件在返回前已经关闭。调用方必须调用返回的 io.Closer。
// utf8BOM 是 UTF-8 字节序标记。它会让第一行匹配不上章节规则,
// 因此读取时统一剥掉。
var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// cancelCheckEvery 是逐行循环里检查 ctx 取消的间隔(行数)。
// 每行都检查会把系统调用开销叠到几百万行上。
const cancelCheckEvery = 512

func readTxt(book *model.Book, filename string) (*bufio.Reader, io.Closer, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, nopCloser{}, fmt.Errorf("打开文件失败: %w", err)
	}

	br := bufio.NewReader(f)
	head, err := br.Peek(sniffSize)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, nopCloser{}, closeFile(f, fmt.Errorf("读取文件失败: %w", err))
	}
	enc, encName, _ := charset.DetermineEncoding(head, "text/plain")
	hasBOM := bytes.HasPrefix(head, utf8BOM)
	if strings.EqualFold(encName, "utf-8") {
		if hasBOM {
			if _, err = br.Discard(len(utf8BOM)); err != nil {
				return nil, f, fmt.Errorf("跳过文件头 BOM 失败: %w", err)
			}
		}
		return br, f, nil
	}

	// 非 UTF-8:整体读入转码,之后从内存读取,尽早归还文件句柄。
	if _, err = f.Seek(0, io.SeekStart); err != nil {
		return nil, nopCloser{}, closeFile(f, fmt.Errorf("重置读取位置失败: %w", err))
	}
	bs, readErr := io.ReadAll(f)
	if err = closeFile(f, readErr); err != nil {
		return nil, nopCloser{}, fmt.Errorf("读取文件失败: %w", err)
	}
	bs = bytes.TrimPrefix(bs, utf8BOM)

	decoder := pickDecoder(enc, encName)
	book.Decoder = decoder
	out, _, err := transform.Bytes(decoder, bs)
	if err != nil {
		return nil, nopCloser{}, fmt.Errorf("文本解码失败(检测到的编码: %s): %w", encName, err)
	}
	return bufio.NewReader(bytes.NewReader(out)), nopCloser{}, nil
}

// pickDecoder 选择解码器。DetermineEncoding 常把 GB 系列中文编码识别成
// windows-1252,这里回落到 GB18030 以避免中文乱码。
func pickDecoder(enc encoding.Encoding, encName string) *encoding.Decoder {
	if encName == "windows-1252" {
		return simplifiedchinese.GB18030.NewDecoder()
	}
	return enc.NewDecoder()
}

// closeFile 关闭文件:已有错误时原样返回,否则把关闭失败作为错误返回。
func closeFile(f *os.File, err error) error {
	if cerr := f.Close(); cerr != nil && err == nil {
		return fmt.Errorf("关闭文件失败: %w", cerr)
	}
	return err
}

// allowedTags 是允许原样保留的 HTML 标签(EPUB 支持的常用标签),
// 其余标签会被转义成正文文本。
var allowedTags = []string{
	"img", "br", "hr", // 单标签(最常用)
	"p", "span", "div",
	"b", "i", "u", "s", "strong", "em",
	"a", "table", "tr", "td", "th",
}

// allowedTagReg 匹配白名单标签的开标签(含自闭合写法)与闭标签。
// 每行都重新编译正则的开销很大,因此包级只编译一次。
var allowedTagReg = regexp.MustCompile(buildAllowedTagPattern(allowedTags))

func buildAllowedTagPattern(tags []string) string {
	parts := make([]string, 0, len(tags)*2)
	for _, tag := range tags {
		parts = append(parts, `<`+tag+`\b[^<>]*>`, `</`+tag+`\s*>`)
	}
	return strings.Join(parts, "|")
}

// sanitizeHTMLTags 处理一行文本里的 HTML 标签:
// 白名单内的标签原样保留,其余标签转义,避免正文里的 < > 破坏 epub 结构。
func sanitizeHTMLTags(line string) string {
	// 快速检查:没有 < 符号时不进入正则流程。
	if !strings.Contains(line, "<") {
		return line
	}

	matches := allowedTagReg.FindAllStringIndex(line, -1)
	if len(matches) == 0 {
		return escapeTags(line)
	}

	var result strings.Builder
	lastEnd := 0
	for _, match := range matches {
		start, end := match[0], match[1]
		result.WriteString(escapeTags(line[lastEnd:start]))
		result.WriteString(line[start:end])
		lastEnd = end
	}
	result.WriteString(escapeTags(line[lastEnd:]))
	return result.String()
}

func escapeTags(s string) string {
	s = strings.ReplaceAll(s, "<", "&lt;")
	return strings.ReplaceAll(s, ">", "&gt;")
}

// ErrNothingParsed 表示整本读下来既没有章节也没有正文。
// 单独定义是为了调用方能区"文件是空的"和"读文件失败":
// 两者的处理完全不同,前者要改 -match 或者换个文件。
var ErrNothingParsed = errors.New("没有解析到任何内容")

// hasReadableContent 判断解析结果里是否至少有一点真实内容:
// 要么有非空白正文,要么识别到了真正的章节标题(不等于默认的未知章节名)。
// 只有标题没有正文的清单式文件算有内容:它确实有结构。
func hasReadableContent(sections []model.Section, unknownTitle string) bool {
	for _, section := range sections {
		if strings.TrimSpace(section.Content) != "" {
			return true
		}
		if title := strings.TrimSpace(section.Title); title != "" && title != unknownTitle {
			return true
		}
		if hasReadableContent(section.Sections, unknownTitle) {
			return true
		}
	}
	return false
}

// Parse 读取 txt 文件、识别编码和章节,把结果写入 book.SectionList。
// 进度信息写到 book.Printer;ctx 取消时在中途安全退出,不再继续解析。
func Parse(ctx context.Context, book *model.Book) (err error) {
	if book == nil {
		return errors.New("book 不能为 nil")
	}
	p := book.Printer

	p.Println("正在读取txt文件...")
	start := time.Now()

	buf, closer, err := readTxt(book, book.Filename)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := closer.Close(); cerr != nil {
			err = errors.Join(err, fmt.Errorf("关闭文件失败: %w", cerr))
		}
	}()

	var contentList []model.Section
	var title string
	var content bytes.Buffer
	// 大书逐行解析要跑几十秒,每隔一段检查一次取消信号。
	var lineCount int
	for {
		if lineCount%cancelCheckEvery == 0 {
			if cerr := ctx.Err(); cerr != nil {
				return fmt.Errorf("解析已取消: %w", cerr)
			}
		}
		lineCount++

		line, readErr := buf.ReadString('\n')
		if readErr != nil {
			if !errors.Is(readErr, io.EOF) {
				return fmt.Errorf("读取文件出错: %w", readErr)
			}
			if line = strings.TrimSpace(line); line != "" {
				utils.AddPart(&content, line)
			}
			// 最后一章统一在循环外收尾,否则这里追加一次、
			// 下面又追加一次,末章会被写两遍。
			break
		}

		line = strings.TrimSpace(line)
		// 智能处理 HTML 标签:保留 epub 支持的标签,转义其他标签
		line = sanitizeHTMLTags(line)
		if line == "" {
			continue
		}

		// 处理标题(优先匹配卷)
		if utf8.RuneCountInString(line) <= int(book.Max) {
			isVolume := book.VolumeReg != nil && book.VolumeReg.MatchString(line)
			isChapter := book.Reg != nil && book.Reg.MatchString(line)
			isExclusion := book.ExclusionReg != nil && book.ExclusionReg.MatchString(line)

			if !isExclusion && (isVolume || isChapter) {
				if title == "" {
					title = book.UnknownTitle
				}
				if content.Len() > 0 || title != book.UnknownTitle {
					contentList = append(contentList, model.Section{
						Title:   title,
						Content: content.String(),
					})
				}
				title = line
				content.Reset()
				continue
			}
		}
		utils.AddPart(&content, line)
	}

	// 文件结尾:把最后一章写进去。空文件不产生空章节。
	if content.Len() > 0 || title != "" {
		if title == "" {
			title = book.UnknownTitle
		}
		contentList = append(contentList, model.Section{
			Title:   title,
			Content: content.String(),
		})
	}

	sectionList := groupByVolume(book, contentList)

	// 既没识别到章节标题、也没读到正文,这本书就是空的。
	// 继续走下去会产出一本只有封面和制作说明的电子书,还报"转换完成",
	// 指错文件、或者下载了空文件的用户完全看不出已经出错。
	if !hasReadableContent(sectionList, book.UnknownTitle) {
		return fmt.Errorf("%w: %s 是空文件,或者章节标题没被识别(可用 -match 指定标题规则,例: -match \"第.{1,8}章\")",
			ErrNothingParsed, filepath.Base(book.Filename))
	}

	p.Println("读取文件耗时:", time.Since(start))
	p.Println("匹配章节:", model.SectionCount(sectionList))

	if book.Tips {
		tutorial := model.Section{
			Title:   "制作说明",
			Content: model.Tutorial,
		}
		sectionList = append([]model.Section{tutorial}, sectionList...)
		sectionList = append(sectionList, tutorial)
	}

	book.SectionList = sectionList
	return nil
}

// groupByVolume 把线性的章节列表折叠成"卷 -> 子章节"的两层结构。
// 卷名之后的章节挂到该卷下,直到下一卷或遇到完本感言/番外这类独立章节。
func groupByVolume(book *model.Book, contentList []model.Section) []model.Section {
	var sectionList []model.Section
	var volumeSection *model.Section

	flushVolume := func() {
		if volumeSection != nil {
			sectionList = append(sectionList, *volumeSection)
			volumeSection = nil
		}
	}

	standalone := []string{"完本感言", "番外"}
	for _, section := range contentList {
		switch {
		case book.VolumeMatch != "false" && book.VolumeReg != nil && book.VolumeReg.MatchString(section.Title):
			flushVolume()
			temp := section
			volumeSection = &temp
		case hasAnyPrefix(section.Title, standalone):
			flushVolume()
			sectionList = append(sectionList, section)
		default:
			if volumeSection == nil {
				sectionList = append(sectionList, section)
			} else {
				volumeSection.Sections = append(volumeSection.Sections, section)
			}
		}
	}
	flushVolume()
	return sectionList
}

func hasAnyPrefix(s string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if strings.HasPrefix(s, prefix) {
			return true
		}
	}
	return false
}
