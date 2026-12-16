package core

// 本文件负责「书名/作者」的自动识别,分两层:正文开头优先,文件名回退。
// 识别逻辑全部是独立纯函数(输入行/字符串,输出候选),单元测试不用写整本书;
// Check 与 GUI 的「从内容重新识别」走的都是同一套规则,不存在第二份口径。

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/transform"

	"github.com/ystyle/kaf-cli/internal/model"
)

const (
	// detectScanLines 是正文侧扫描的非空行上限。书名/作者元信息总在 txt 最前面
	// 几十行内,200 行是留足余量的封顶;绝不整本扫——百万字大书那是纯浪费。
	detectScanLines = 200
	// detectHeadBytes 是正文侧读取的字节上限:200 行中文约十几 KB,64KB 绰绰有余,
	// 对大文件来说读这点头的开销可以忽略。
	detectHeadBytes = 64 * 1024
	// metaTitleLenCap 是书名候选的绝对长度上限(字符数):网文/出版物书名几乎不会
	// 超过 30 字,更长的行基本是正文/宣传语;它比 -max 更严,-max 只能在此之下更紧。
	metaTitleLenCap = 30

	// sourceContent/sourceFilename 是 BookMeta.TitleSource/AuthorSource 的两种取值:
	// 逐字段标记结果是从哪一层识别出来的,便于调用方(和测试)区分置信来源。
	sourceContent  = "正文"
	sourceFilename = "文件名"
)

// BookMeta 是书名/作者识别结果:字段为空表示那一项没识别出来。
// TitleSource/AuthorSource 分别标明两个字段各自的来源("正文"/"文件名"),
// 空串=该字段未识别——来源是逐字段的:只认到作者而书名为空时,
// AuthorSource="正文"而 TitleSource="";不提供整体 Source,以免让人误以为
// 整体标了「正文」的书名也来自正文(item24 实测反馈)。
type BookMeta struct {
	Bookname     string
	TitleSource  string
	Author       string
	AuthorSource string
}

var (
	// authorLabelReg 匹配「作者：X」「著 者: X」这类独立作者行。
	authorLabelReg = regexp.MustCompile(`^\s*(?:作\s*者|著\s*者)\s*[：:]\s*(\S.*)$`)
	// authorTitleReg 匹配同一行里的「X 作者：Y」:前半段是书名候选,后半段是作者。
	authorTitleReg = regexp.MustCompile(`^(.{1,60}?)\s*(?:作\s*者|著\s*者)\s*[：:]\s*(\S.*)$`)
	// booknameLabelReg 匹配「书名：X」标签行。
	booknameLabelReg = regexp.MustCompile(`^\s*书\s*名\s*[：:]\s*(\S.*)$`)
	// bracketTitleReg 匹配以《X》开头的行;整行只剩《X》加噪声时书名才算数。
	bracketTitleReg = regexp.MustCompile(`^《([^》]+)》`)
	// bracketAnyReg 在行内找第一个《X》(处理「作者：辰东《神墓》」)。
	bracketAnyReg = regexp.MustCompile(`《([^》]+)》`)
	// chapterStartReg 匹配「第X章/节/回……」开头。这类候选一律不当书名/作者。
	chapterStartReg = regexp.MustCompile(`^第\s*[0-9〇零一二两三四五六七八九十百千万]+\s*[章回节卷集部篇折幕话]`)
	// titleBadPunctReg:句末句读与括号引号——不分证据强弱一律拒绝。
	// 网文/轻小说书名可以带「，、：·？！」(如「我大学生，你让去先登斩将？」),
	// 但几乎没有书名带「。；…」或括号引号,带这些的是正文/宣传语特征。
	titleBadPunctReg = regexp.MustCompile("[。；…（）()【】\\[\\]<>《》「」『』“”\"']")
	// titleWeakPunctReg:弱证据路径(「X 作者：Y」的同行裸前缀、书名号外的标签行等)
	// 额外拒绝的书名标点:这类路径截出来的「首发，」式残句高频出现,宁可错杀;
	// 强证据路径(紧邻作者行/独占行/书名号内)放行「，、？！」等书名级标点
	// (「我大学生，你让去先登斩将？」「苟成武圣：从每日结算开始」这类真书名)。
	titleWeakPunctReg = regexp.MustCompile("[，、：·？！.,:;!]")
	// titleClauseEndReg:以连接性标点或冒号收尾的候选几乎必是被截断的句子/词条
	// (「他叫辰东，」「简介：」),连强证据路径也拒——真书名不以这些字符结尾。
	titleClauseEndReg = regexp.MustCompile("[，、：:,]$")

	// noiseURLReg 匹配 http(s):// 与 www. 开头的网址(不吞书名号,网址后的《X》还得用)。
	noiseURLReg = regexp.MustCompile(`(?i)(?:https?://|www\.)[^\s，。、《》]+`)
	// noiseBracketReg 匹配含版本/站点噪声词的括号组,如「（校对版全本）」「(完结)」「【知轩藏书】」。
	noiseBracketReg = regexp.MustCompile(`(?i)[（(【\[][^（）()\[\]【】]{0,24}?(?:校对|校订|精校|完结|完本|全本|手打|整理|扫描|下载|txt|e书|知轩|藏书|首发)[^（）()\[\]【】]{0,24}?[)）】\]]`)
	// noiseWordsReg 匹配不带括号的版本/站点噪声词。
	noiseWordsReg = regexp.MustCompile(`(?i)知轩藏书|txt下载|e书|手打|校对版全本|校对版|精校版`)
	// tailTxtReg 匹配候选里残留的 .txt 后缀。
	tailTxtReg = regexp.MustCompile(`(?i)\.txt$`)
	// emptyBracketReg 匹配噪声被清洗后剩下的空括号。
	emptyBracketReg = regexp.MustCompile(`[（(【\[]\s*[)）】\]]`)
	// trailingCreditReg 匹配作者末尾的「著」「译」署名。
	trailingCreditReg = regexp.MustCompile(`[著译]$`)

	// filenameAuthorTitleReg 匹配「作者：远瞳《希灵帝国》.txt」。
	filenameAuthorTitleReg = regexp.MustCompile(`^作者[：:]\s*(.+?)《(.+?)》\.txt$`)
	// filenameSplitReg 匹配「书名 - 作者.txt」「书名_作者.txt」:
	// 只按第一个分隔符切一刀,且两侧都必须过各自校验——宁可漏认,不可错认。
	filenameSplitReg = regexp.MustCompile(`^(.+?)\s*[-_]\s*(.+?)\.txt$`)
)

// DetectBookMeta 从 txt 正文开头识别书名和作者,识别不出的字段再回退文件名补齐。
// 只读文件开头约 detectHeadBytes 字节,不修改 book 的任何字段,
// 因此可以反复探测(GUI 的「从内容重新识别」按钮用的就是它)。
// 两个来源都识别不出的字段连同其来源均为空串,保底回退(书名=文件名去扩展名等)由调用方决定。
func DetectBookMeta(book *model.Book) BookMeta {
	meta := BookMeta{}
	if book == nil {
		return meta
	}
	maxLen := maxTitleLen(book)
	title, author := detectContentMeta(book, maxLen)
	if title != "" {
		meta.Bookname, meta.TitleSource = title, sourceContent
	}
	if author != "" {
		meta.Author, meta.AuthorSource = author, sourceContent
	}
	if meta.Bookname == "" || meta.Author == "" {
		ftitle, fauthor := extractMetaFromFilename(book.Filename, maxLen)
		if meta.Bookname == "" && ftitle != "" {
			meta.Bookname, meta.TitleSource = ftitle, sourceFilename
		}
		if meta.Author == "" && fauthor != "" {
			meta.Author, meta.AuthorSource = fauthor, sourceFilename
		}
	}
	return meta
}

// parseBookInfoFromContent 供 Check 调用:把正文识别结果写进书里。
// 用户显式指定的值一律不覆盖;作者的「不像用户填的」判断沿用 defaultAuthor 那套,
// 与 parseBookInfoFromFilename 同一个口径,不新造第二份。
func parseBookInfoFromContent(book *model.Book) {
	// 用户已同时给出书名和作者时,正文扫描结果不可能覆盖任何一个字段,
	// 直接跳过整次读文件。
	if book.Bookname != "" && book.Author != "" && book.Author != defaultAuthor {
		return
	}
	title, author := detectContentMeta(book, maxTitleLen(book))
	if title != "" && book.Bookname == "" {
		book.Bookname = title
	}
	if author != "" && (book.Author == "" || book.Author == defaultAuthor) {
		book.Author = author
	}
}

// detectContentMeta 是「读文件头 → 纯函数识别」的组合封装。
// 读不到文件(不存在、没权限)时返回空:正文识别失败是回退,不是错误。
func detectContentMeta(book *model.Book, maxLen int) (title, author string) {
	return extractMetaFromContent(readHeadLines(book, detectScanLines), maxLen)
}

// readHeadLines 读取文件开头最多 maxLines 个非空行(已 TrimSpace):
// 只读前 detectHeadBytes 字节,编码探测与 readTxt 共用 pickEncoding/pickDecoder,
// 非 UTF-8 也只转码这几个字节。任何读取失败返回 nil——识别是锦上添花,不报错。
//
// 关文件走 closeFile(与 parser.go 同一口径:已有错误原样保留,否则把关闭失败
// 当错误)。只读句柄关失败说明不了什么,但对调用方来说仍是「没读到」,
// 返回 nil 即可。
func readHeadLines(book *model.Book, maxLines int) []string {
	f, err := os.Open(book.Filename)
	if err != nil {
		return nil
	}
	lines, err := headLinesOf(f, book, maxLines)
	if cerr := closeFile(f, err); cerr != nil {
		return nil
	}
	return lines
}

// headLinesOf 是 readHeadLines 里真正干活的那半:只管读,不管关。
// 分成两层是为了让关闭错误有明确去处,而不是写一个 check-blank 的 defer。
func headLinesOf(f *os.File, book *model.Book, maxLines int) ([]string, error) {
	br := bufio.NewReaderSize(f, detectHeadBytes)
	head, err := br.Peek(detectHeadBytes)
	if len(head) == 0 || (err != nil && !errors.Is(err, io.EOF)) {
		return nil, err
	}
	enc, encName, err := pickEncoding(book, head)
	if err != nil {
		return nil, err
	}
	head = bytes.TrimPrefix(head, utf8BOM)
	// 截断处可能正好切开一个多字节字符,transform 会带 ErrShortSrc 返回已解出的部分,
	// 尾部那一行残行匹配不上任何元信息规则,丢弃即可。
	out, _, derr := transform.Bytes(pickDecoder(enc, encName), head)
	if len(out) == 0 && derr != nil {
		return nil, derr
	}

	var lines []string
	rest := out
	for len(lines) < maxLines && len(rest) > 0 {
		var line []byte
		if i := bytes.IndexByte(rest, '\n'); i >= 0 {
			line, rest = rest[:i], rest[i+1:]
		} else {
			line, rest = rest, nil
		}
		if s := strings.TrimSpace(string(line)); s != "" {
			lines = append(lines, s)
		}
	}
	return lines, nil
}

// extractMetaFromContent 从正文开头的非空行识别书名和作者,纯函数,直接单测。
// 入参是已 TrimSpace 的行(空行会被跳过);输出两个候选,空串=没识别出来。
// maxLen 是书名/作者长度上限(来自 maxTitleLen,<=0 按不限处理);
// 书名另受 metaTitleLenCap=30 的绝对上限约束,见 cleanTitleLevel。
//
// 规则按扫描顺序:「书名：X」标签行 → 独占一行的《X》(行尾允许纯噪声) →
// 「作者: X」标签行(顺带处理「作者：辰东《神墓》」与「上一行书名、下一行作者」
// 的相邻行形态) → 同一行的「X 作者：Y」。书名为先到先得不改;作者同理。
func extractMetaFromContent(lines []string, maxLen int) (title, author string) {
	prev := ""
	for _, raw := range lines {
		// 两个字段都已有结果后,后文不可能再改变它们,提前结束。
		if title != "" && author != "" {
			break
		}
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		// 「书名：X」标签行。
		if m := booknameLabelReg.FindStringSubmatch(line); m != nil {
			if title == "" {
				title = cleanTitle(m[1], maxLen)
			}
			prev = ""
			continue
		}
		// 独占一行的《X》:书名号之后只剩噪声(如「（校对版全本）」)才算书名。
		if m := bracketTitleReg.FindStringSubmatch(line); len(m) > 0 && cleanMetaNoise(line[len(m[0]):]) == "" {
			if title == "" {
				title = cleanTitleStrong(m[1], maxLen)
			}
			prev = ""
			continue
		}
		// 「作者：X」「著者: X」标签行。
		if m := authorLabelReg.FindStringSubmatch(line); m != nil {
			value := m[1]
			// 「作者：辰东《神墓》」:《》里的当书名,前半段才是作者。
			if bm := bracketAnyReg.FindStringIndex(value); bm != nil {
				if title == "" {
					title = cleanTitleStrong(value[bm[0]:bm[1]], maxLen)
				}
				value = value[:bm[0]]
			}
			if author == "" {
				author = cleanAuthor(value, maxLen)
			}
			// 「希灵帝国」换行「作者：远瞳」:上一行像书名时当作书名。
			// 紧邻作者行是强证据:允许「我大学生，你让去先登斩将？」这类带标点书名。
			if title == "" {
				title = cleanTitleStrong(prev, maxLen)
			}
			prev = ""
			continue
		}
		// 同一行的「X 作者：Y」。
		if m := authorTitleReg.FindStringSubmatch(line); m != nil {
			if author == "" {
				author = cleanAuthor(m[2], maxLen)
			}
			if title == "" {
				prefix := strings.TrimSpace(m[1])
				if bm := bracketTitleReg.FindStringSubmatch(prefix); bm != nil {
					// 前缀整体就是一个《X》:书名号内,强证据。
					title = cleanTitleStrong(bm[1], maxLen)
				} else {
					// 裸前缀是弱证据:同行前缀高频是宣传语残句,标点一律拒。
					title = cleanTitle(prefix, maxLen)
				}
			}
			prev = ""
			continue
		}
		prev = line
	}
	return title, author
}

// extractMetaFromFilename 从文件名提取书名与作者,纯函数。
// 优先级:知轩藏书风格(《X》……作者：Y) → 「作者:X《Y》」 → 「书名 - 作者」「书名_作者」。
// 知轩风格沿用既有规则 bookInfoReg:它匹配整个传入路径(保持旧行为,
// 路径分隔符交给下游 SanitizeFileName 兑底),且清洗后为空时回退用原始捕获组,
// 这样「《..》作者：某人.txt」这类病态名字的旧行为(交给消毒器)不变;
// 后两种形态是补充,只匹配文件名本身,校验不过就整体放弃(宁可漏认)。
func extractMetaFromFilename(filename string, maxLen int) (title, author string) {
	if m := bookInfoReg.FindStringSubmatch(filename); m != nil {
		// 书名取自《》内,强证据;清洗后为空仍回退原始捕获组(兼容旧行为)。
		title, author = cleanTitleStrong(m[1], maxLen), cleanAuthor(m[2], maxLen)
		if title == "" {
			title = strings.TrimSpace(m[1])
		}
		if author == "" {
			author = strings.TrimSpace(m[2])
		}
		if title != "" || author != "" {
			return title, author
		}
	}
	base := filepath.Base(filename)
	if m := filenameAuthorTitleReg.FindStringSubmatch(base); m != nil {
		if a, t := cleanAuthor(m[1], maxLen), cleanTitleStrong(m[2], maxLen); t != "" || a != "" {
			return t, a
		}
	}
	if m := filenameSplitReg.FindStringSubmatch(base); m != nil {
		if t, a := cleanTitle(m[1], maxLen), cleanAuthor(m[2], maxLen); t != "" && a != "" {
			return t, a
		}
	}
	return "", ""
}

// normalizeMetaLen 把长度上限归一化:<=0 按不限处理(与 maxTitleLen 对越界值
// 「按不限长处理」的语义一致),这样纯函数可以被测试直接调用,不必先造一本书。
func normalizeMetaLen(maxLen int) int {
	if maxLen <= 0 {
		return math.MaxInt
	}
	return maxLen
}

// cleanMetaNoise 去掉候选串里的站点/版本噪声:网址、「（校对版全本）」式括号组、
// 「txt下载/知轩藏书/E书/手打」这类噪声词、残留的 .txt 后缀,最后压缩空白。
// 只剥分隔类空白与符号(空格/中竖线/破折号/半角点);中文句读(，。？！、；…)故意
// 不剥——它们是「这是句子还是书名」的关键特征,留给 cleanTitleLevel 判定
// (否则「他叫辰东，」会被洗成「他叫辰东」而误判成书名)。
func cleanMetaNoise(s string) string {
	s = noiseURLReg.ReplaceAllString(s, "")
	s = noiseBracketReg.ReplaceAllString(s, "")
	s = noiseWordsReg.ReplaceAllString(s, "")
	s = tailTxtReg.ReplaceAllString(s, "")
	s = emptyBracketReg.ReplaceAllString(s, "")
	s = strings.Join(strings.Fields(s), " ")
	return strings.Trim(s, " |·-—_.《》")
}

// cleanTitle 是弱证据路径的书名判定(实现见 cleanTitleLevel)。
// cleanTitleStrong 是强证据路径——紧邻作者行的上一行、独占一行的短行、
// 书名号内——的书名判定:这些位置出现「我大学生，你让去先登斩将？」这类
// 带标点书名的概率远高于残句,因此放行书名级标点「，、：·？！」。
func cleanTitle(s string, maxLen int) string { return cleanTitleLevel(s, maxLen, false) }

// cleanTitleStrong 是强证据路径的书名判定,见 cleanTitle 说明。
func cleanTitleStrong(s string, maxLen int) string { return cleanTitleLevel(s, maxLen, true) }

// cleanTitleLevel 清洗候选再判「是不是书名」,不合格返回空串。不分证据强弱的防线:
// 清洗后为空;长度超过 min(maxLen, metaTitleLenCap=30)(超限丢弃);
// 以「第X章/节/回」开头;以数字开头(如「001 楔子」);
// 含「。；…」或括号引号(titleBadPunctReg,正文/宣传语特征);
// 以连接性标点或冒号结尾(被截断的残句/词条,如「他叫辰东，」「简介：」)。
// 证据弱时再额外拒绝书名级标点(titleWeakPunctReg)。
func cleanTitleLevel(s string, maxLen int, strong bool) string {
	t := cleanMetaNoise(s)
	if t == "" {
		return ""
	}
	limit := normalizeMetaLen(maxLen)
	if limit > metaTitleLenCap {
		limit = metaTitleLenCap
	}
	if utf8.RuneCountInString(t) > limit {
		return ""
	}
	if chapterStartReg.MatchString(t) {
		return ""
	}
	if r, _ := utf8.DecodeRuneInString(t); unicode.IsDigit(r) {
		return ""
	}
	if titleBadPunctReg.MatchString(t) || titleClauseEndReg.MatchString(t) {
		return ""
	}
	if !strong && titleWeakPunctReg.MatchString(t) {
		return ""
	}
	return t
}

// cleanAuthor 清洗候选再判「是不是作者」,不合格返回空串。
// 比书名宽松:允许标点(「东野·圭吾」这类译名不该被拒),去掉末尾的「著/译」署名
// 与句读标点(宣传语句尾的「。」不该带进作者名)。
func cleanAuthor(s string, maxLen int) string {
	a := cleanMetaNoise(s)
	a = trailingCreditReg.ReplaceAllString(a, "")
	a = strings.Trim(a, " ，。、；：:;,.!?！？·")
	a = strings.TrimSpace(a)
	if a == "" || utf8.RuneCountInString(a) > normalizeMetaLen(maxLen) {
		return ""
	}
	if chapterStartReg.MatchString(a) {
		return ""
	}
	return a
}
