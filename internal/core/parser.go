package core

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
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
)

// sniffSize 是探测字符编码时采样的字节数。
const sniffSize = 1024

// readBufferSize 是逐行解析的读缓冲。放大到 64KB 可以让绝大多数正文行
// 一次读完,减少系统调用和跨缓冲拼接。
const readBufferSize = 64 * 1024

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

	br := bufio.NewReaderSize(f, readBufferSize)
	head, err := br.Peek(sniffSize)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, nopCloser{}, closeFile(f, fmt.Errorf("读取文件失败: %w", err))
	}
	enc, encName, err := pickEncoding(book, head)
	if err != nil {
		return nil, nopCloser{}, closeFile(f, err)
	}
	hasBOM := bytes.HasPrefix(head, utf8BOM)
	if strings.EqualFold(encName, "utf-8") {
		if hasBOM {
			if _, err = br.Discard(len(utf8BOM)); err != nil {
				return nil, nopCloser{}, closeFile(f, fmt.Errorf("跳过文件头 BOM 失败: %w", err))
			}
		}
		return br, f, nil
	}

	// 非 UTF-8:流式解码,不再把整本书读进内存再转码。
	decoder := pickDecoder(enc, encName)
	book.Decoder = decoder
	if hasBOM {
		if _, err = br.Discard(len(utf8BOM)); err != nil {
			return nil, nopCloser{}, closeFile(f, fmt.Errorf("跳过文件头 BOM 失败: %w", err))
		}
	}
	return bufio.NewReaderSize(transform.NewReader(br, decoder), readBufferSize), f, nil
}

// pickDecoder 选择解码器。DetermineEncoding 常把 GB 系列中文编码识别成
// windows-1252,这里回落到 GB18030 以避免中文乱码。
func pickDecoder(enc encoding.Encoding, encName string) *encoding.Decoder {
	if encName == "windows-1252" {
		return simplifiedchinese.GB18030.NewDecoder()
	}
	return enc.NewDecoder()
}

// pickEncoding 决定用什么编码读文件:book.Encoding 指定优先,留空才自动探测。
//
// 指定了就完全不再探测:探测会替用户改掉明说的编码,猜错时的乱码比报错更难排查。
func pickEncoding(book *model.Book, head []byte) (encoding.Encoding, string, error) {
	if book.Encoding == "" {
		enc, name, _ := charset.DetermineEncoding(head, "text/plain")
		return enc, name, nil
	}
	enc, name := charset.Lookup(book.Encoding)
	if enc == nil {
		return nil, "", fmt.Errorf("不支持的文本编码: %s", book.Encoding)
	}
	return enc, name, nil
}

// validateEncoding 提前拦住拼错的编码名,免得为一个无效参数先跑一次在线封面请求。
func validateEncoding(book *model.Book) error {
	if book.Encoding == "" {
		return nil
	}
	if _, name := charset.Lookup(book.Encoding); name == "" {
		return fmt.Errorf("不支持的文本编码: %s", book.Encoding)
	}
	return nil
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

// sanitizeHTMLTags 处理一行正文里的 HTML 标签:
// 白名单内的标签原样保留,其余标签转义,避免正文里的 < > 破坏 epub 结构。
// 同旽处理裸 &:epub 内部是 XHTML(XML),小说里的 Q&A、AT&T 不转义会让
// 严格解析器直接拒绝整个部件,而宽容的阅读器照样打开,本地很容易看不出来。
func sanitizeHTMLTags(line string) string {
	// 快速检查:既没有 < 也没有 & 时不进入正则流程。
	if !strings.ContainsAny(line, "<&") {
		return line
	}

	// 顺序不能颠倒:必须先转义正文里原有的裸 &,
	// 再让标签处理去产生 &lt; 这类新实体,否则会被二次转义成 &amp;lt;。
	line = escapeBareAmpersands(line)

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

// escapeBareAmpersands 把不构成实体引用的 & 转成 &amp;,
// 已有的 &amp; &#39; &#x27; 这类实体原样保留(不能变成 &amp;amp;)。
//
// 用手写扫描而不是正则:RE2 不支持后行断言,而"后面跟的是不是实体"
// 本来就要看到完整结构才能判断。
func escapeBareAmpersands(s string) string {
	if !strings.Contains(s, "&") {
		return s
	}
	var result strings.Builder
	result.Grow(len(s) + 16)
	for i := 0; i < len(s); {
		if s[i] != '&' {
			result.WriteByte(s[i])
			i++
			continue
		}
		if end := entityEnd(s, i); end > 0 {
			result.WriteString(s[i:end])
			i = end
			continue
		}
		result.WriteString("&amp;")
		i++
	}
	return result.String()
}

// entityEnd 返回从 s[i](必须是 '&')开始的完整实体引用的结束位置;
// 不是合法实体时返回 -1。支持 &#123;、&#x1F; 和 &name; 三种形式,都必须以 ; 结尾。
func entityEnd(s string, i int) int {
	j := i + 1
	if j >= len(s) {
		return -1
	}
	if s[j] == '#' {
		j++
		hex := j < len(s) && (s[j] == 'x' || s[j] == 'X')
		if hex {
			j++
		}
		digits := j
		for j < len(s) && isHexOrDecDigit(s[j], hex) {
			j++
		}
		if j == digits || j >= len(s) || s[j] != ';' {
			return -1
		}
		return j + 1
	}
	start := j
	for j < len(s) && isNameByte(s[j], j > start) {
		j++
	}
	if j == start || j >= len(s) || s[j] != ';' {
		return -1
	}
	return j + 1
}

func isHexOrDecDigit(b byte, hex bool) bool {
	if b >= '0' && b <= '9' {
		return true
	}
	if !hex {
		return false
	}
	lower := b | 0x20
	return lower >= 'a' && lower <= 'f'
}

// isNameByte 判断实体名的一部分:首字符必须是字母,后续允许字母和数字。
func isNameByte(b byte, notFirst bool) bool {
	if (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') {
		return true
	}
	return notFirst && b >= '0' && b <= '9'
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

// maxTitleLen 把 book.Max 收敛到 int 能安全表示的范围后返回,供标题长度比较使用。
//
// Book.Max 是 uint(-max 与 MCP 的 max 都是无符号入口,`-max 18446744073709551615`
// 能被 flag 直接接受),而 utf8.RuneCountInString 返回 int。在调用点直接写
// int(book.Max) 会在 Max > math.MaxInt 时绕成负数,于是没有一行能通过标题长度
// 检查,整本书被当成一章。先夹住再转:超出范围的取值按「不限长」处理。
func maxTitleLen(book *model.Book) int {
	if book.Max > math.MaxInt {
		return math.MaxInt
	}
	return int(book.Max)
}

// lineBuffer 复用同一块底层数组逐行读取,避免每行都新分配字符串。
type lineBuffer struct {
	br      *bufio.Reader
	scratch []byte
}

// readLine 返回一行(含行尾换行)的切片,切片在下一次调用前有效。
func (l *lineBuffer) readLine() ([]byte, error) {
	frag, err := l.br.ReadSlice('\n')
	if !errors.Is(err, bufio.ErrBufferFull) {
		return frag, err
	}
	l.scratch = append(l.scratch[:0], frag...)
	for {
		frag, err = l.br.ReadSlice('\n')
		if errors.Is(err, bufio.ErrBufferFull) {
			l.scratch = append(l.scratch, frag...)
			continue
		}
		l.scratch = append(l.scratch, frag...)
		return l.scratch, err
	}
}

// runeCountAtMost 判断 s 的字符数是否不超过 limit。字节数本身已经不超过上限时
// 直接通过(UTF-8 字符数不可能超过字节数);长行也不必数完,超出上限就提前退出。
func runeCountAtMost(s []byte, limit int) bool {
	if len(s) <= limit {
		return true
	}
	count := 0
	for i := 0; i < len(s); {
		if count == limit {
			return false
		}
		_, size := utf8.DecodeRune(s[i:])
		i += size
		count++
	}
	return true
}

// addContentLine 把一行正文写入当前章节。绝大多数正文既没有 < 也没有 &,
// 直接写字节可以省掉转换字符串和正则白名单的开销。
func addContentLine(content *bytes.Buffer, line []byte) {
	if bytes.IndexByte(line, '<') < 0 && bytes.IndexByte(line, '&') < 0 {
		addPartBytes(content, line)
		return
	}
	addPart(content, sanitizeHTMLTags(string(line)))
}

// Parse 读取 txt 文件、识别编码和章节,把结果写入 book.SectionList。
// 进度信息写到 book.Printer;ctx 取消时在中途安全退出,不再继续解析。
func Parse(ctx context.Context, book *model.Book) (err error) {
	if book == nil {
		return errors.New("book 不能为 nil")
	}
	p := book.Progress()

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
	// 标题长度上限在循环外算一次:逐行重算没意义,还会让热循环里多一次类型转换。
	titleLimit := maxTitleLen(book)
	lines := lineBuffer{br: buf}
	for {
		if lineCount%cancelCheckEvery == 0 {
			if cerr := ctx.Err(); cerr != nil {
				return fmt.Errorf("解析已取消: %w", cerr)
			}
		}
		lineCount++

		rawLine, readErr := lines.readLine()
		if readErr != nil {
			if !errors.Is(readErr, io.EOF) {
				return fmt.Errorf("读取文件出错: %w", readErr)
			}
			if line := bytes.TrimSpace(rawLine); len(line) > 0 {
				addContentLine(&content, line)
			}
			// 最后一章统一在循环外收尾,否则这里追加一次、
			// 下面又追加一次,末章会被写两遍。
			break
		}

		line := bytes.TrimSpace(rawLine)
		if len(line) == 0 {
			continue
		}

		// 标题保持原文、不提前转义:它除了拼进正文 HTML,还要作为 epub 目录
		// (nav.xhtml/toc.ncx/package.opf)的文本来源,而目录由生成方再转义一次;
		// 在这里转义会让目录里出现 &amp;lt; 这种显示乱码。
		// 转义下推到各拼接 HTML 的地方(converter.escapeHTMLText)。
		// 正文没有第二个用途,读入时就转义完。

		// 处理标题(优先匹配卷)
		if (book.VolumeReg != nil || book.Reg != nil) && runeCountAtMost(line, titleLimit) {
			isVolume := book.VolumeReg != nil && book.VolumeReg.Match(line)
			isChapter := book.Reg != nil && book.Reg.Match(line)
			// 只有命中卷/章规则的行才需要排除正则:绝大多数正文行直接跳过。
			if (isVolume || isChapter) && (book.ExclusionReg == nil || !book.ExclusionReg.Match(line)) {
				titleLine := string(line)
				if title == "" {
					title = book.UnknownTitle
				}
				if content.Len() > 0 || title != book.UnknownTitle {
					contentList = append(contentList, model.Section{
						Title:   title,
						Content: content.String(),
					})
				}
				title = titleLine
				content.Reset()
				continue
			}
		}
		addContentLine(&content, line)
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
