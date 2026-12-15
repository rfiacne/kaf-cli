package settings

import (
	"path/filepath"
	"strconv"
	"strings"

	kafcli "github.com/ystyle/kaf-cli"
)

// Values 是一本书(或「默认设置」页那份模板)当前所有可编辑设置项的纯值快照:
// 字段存的是界面上的字面量(「自动」「同目录 cover.png」这些),不是命令行取值。
// 界面侧用 values() 从信号读出来,往回换算成 kafcli.Book 走 BookOf。
type Values struct {
	Bookname string
	Author   string
	Out      string
	Lang     string
	Encoding string
	Epub     bool
	Azw3     bool
	Mobi     bool

	// 章节规则。留空表示沿用核心库的默认值,与命令行不传 -match 一致。
	Match    string
	VolMatch string
	Exclude  string
	Unknown  string
	Separate bool
	Tips     bool

	// 封面与排版。Cover 与 CoverFile 二者取一:选了本地图片就以图片为准。
	Cover      string
	CoverFile  string
	OrlyColor  string
	OrlyIdx    string
	Align      string
	Indent     string
	Bottom     string
	LineHeight string
	TitleSize  string
	CSSFile    string
}

// Base 造一本只填了文件名的 Book:先把命令行的参数默认值灌进来,再让
// SetDefault 补剩下的。默认值因此全项目只定义一处,图形界面不自己猜。
// 路径非空但文件已经不在了(入队后被删)返回 ok=false,界面据此标失败。
func Base(path string) (kafcli.Book, bool) {
	// path 为空是「默认设置」页那份容器:它没有 txt,但同样要拿到命令行默认值,
	// 否则那一页的规则与排版会是空的（而对话框里却有值），两种视角对不上。
	if path != "" && !FileExists(path) {
		return kafcli.Book{}, false
	}
	book := NewBook(path)
	if err := kafcli.NewBookFlags(book).Parse(nil); err != nil {
		return kafcli.Book{}, false
	}
	kafcli.SetDefault(book)
	book.Filename = path
	return *book, true
}

// BookOf 把这份值拼成要交给 kafcli 的 Book。下拉与勾选里存的是给人看的
// 字面量,到这儿才换成命令行认的值;输出用绝对路径,不受进程工作目录影响。
// path 是这本书的 txt 路径:文件已经不在(入队后被删)返回 ok=false,
// 界面据此标失败,含义与搬走前的 queueItem.bookOf 一致。
func (v Values) BookOf(path string) (kafcli.Book, bool) {
	book, ok := Base(path)
	if !ok {
		return kafcli.Book{}, false
	}
	name := strings.TrimSpace(v.Bookname)
	if name == "" {
		name = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	book.Bookname = name
	book.Author = strings.TrimSpace(v.Author)
	book.Lang = LangValue(v.Lang)
	book.Encoding = EncodingValue(v.Encoding)
	book.Format = FormatList(v.Epub, v.Azw3, v.Mobi)
	book.Out = outPath(v.Out, name)
	v.applyRules(&book)
	v.applyDesign(&book)
	return book, true
}

// applyRules 把「章节与正则」页上的格子盖到 book 上。留空的不改,沿用默认值,
// 与命令上不传 -match 完全一致。
func (v Values) applyRules(book *kafcli.Book) {
	book.Match = orDefault(v.Match, book.Match)
	book.VolumeMatch = orDefault(v.VolMatch, book.VolumeMatch)
	book.ExclusionPattern = orDefault(v.Exclude, book.ExclusionPattern)
	book.UnknownTitle = orDefault(v.Unknown, book.UnknownTitle)
	book.SeparateChapterNumber = v.Separate
	// -tips 默认 true(命令行如此),它会在书的首尾各插一章「制作说明」。
	// 图形界面把它摊开成勾选框,因为它直接改变章节列表里能看到的东西。
	book.Tips = v.Tips
}

// applyDesign 把「封面与排版」那一页的选项写进 Book。行高与标题字号留空就是
// 不传这个参数,用阅读器自己的默认值 —— 所以这两个不退回 base 的值。
func (v Values) applyDesign(book *kafcli.Book) {
	if path := strings.TrimSpace(v.CoverFile); path != "" {
		book.Cover = path
	} else {
		book.Cover = CoverValue(v.Cover)
	}
	book.CoverOrlyColor = strings.TrimSpace(v.OrlyColor)
	book.CoverOrlyIdx = OrlyIdxValue(v.OrlyIdx)
	book.Align = v.Align
	book.Indent = uintOr(v.Indent, book.Indent)
	book.Bottom = orDefault(v.Bottom, book.Bottom)
	book.LineHeight = strings.TrimSpace(v.LineHeight)
	book.TitleSize = strings.TrimSpace(v.TitleSize)
	book.CustomCSSFile = strings.TrimSpace(v.CSSFile)
}

// InitialValues 是刚入队(或刚建「默认设置」容器)那一份初值:先摆界面初值,
// 再用命令行那套默认值(含 KAF_CLI_* 环境变量)灌一遍章节规则与排版,
// 用户看到的就是实际会用的。不从表单重拼一遍:默认值只在命令行参数与
// SetDefault 里定一处。
//
// path 为空串就是「默认设置」页那份容器(见 gui 的 newDefaultItem);
// 文件不存在时(Base 报 ok=false)章节规则与排版停在界面初值,与搬走前
// newQueueItem 的分支行为一致。
func InitialValues(path string) Values {
	v := Values{
		Lang: LangZh, Encoding: EncAuto,
		Epub: true, Azw3: false, Mobi: false,
		Tips:  true,
		Cover: CoverAuto, OrlyIdx: OrlyRandom,
		Align: "center", Indent: "2", Bottom: "1em",
	}
	base, ok := Base(path)
	if !ok {
		return v
	}
	v.Match = base.Match
	v.VolMatch = base.VolumeMatch
	v.Exclude = base.ExclusionPattern
	v.Unknown = base.UnknownTitle
	v.Separate = base.SeparateChapterNumber
	v.Tips = base.Tips
	v.Cover = CoverLabel(base.Cover)
	v.OrlyIdx = OrlyIdxLabel(base.CoverOrlyIdx)
	v.Align = orDefault(base.Align, "center")
	v.Indent = strconv.FormatUint(uint64(base.Indent), 10)
	v.Bottom = orDefault(base.Bottom, "1em")
	v.LineHeight = base.LineHeight
	v.TitleSize = base.TitleSize
	return v
}

// outPath 把「输出目录」与书名拼成送给 -out 的值。核心库直接拿它当路径前缀
// 用(book.Out + ".epub"),所以这里要给绝对路径:图形界面从资源管理器里打开时,
// 进程的工作目录可能是任何地方,不能像命令行那样依赖相对路径。
func outPath(dir, bookname string) string {
	bookname = strings.TrimSpace(bookname)
	if bookname == "" {
		bookname = "book"
	}
	if dir == "" {
		return bookname
	}
	return filepath.Join(dir, bookname)
}
