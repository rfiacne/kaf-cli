package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	kafcli "github.com/ystyle/kaf-cli"
)

// 界面里编码与语种的下拉取值。信号里存的是这些字面量,送给 kafcli 前再换成
// 命令行认的值——「自动」对应空字符串,交给核心库探测。
const (
	encAuto  = "自动"
	encUTF8  = "UTF-8"
	encGB180 = "GB18030"
	encGBK   = "GBK"
	encBig5  = "Big5"

	langZh      = "简体中文"
	langZhTW    = "繁體中文"
	langEnglish = "English"
)

// encodings 是编码下拉的选项,顺序即显示顺序。
var encodings = []string{encAuto, encUTF8, encGB180, encGBK, encBig5}

// langs 是语种下拉的选项。
var langs = []string{langZh, langZhTW, langEnglish}

// encodingValue 把编码下拉的取值换成 -encoding 的值。
func encodingValue(label string) string {
	if label == encAuto {
		return ""
	}
	return strings.ToLower(label)
}

// langValue 把语种下拉的取值换成 -lang 的值。
func langValue(label string) string {
	switch label {
	case langZhTW:
		return "zh-TW"
	case langEnglish:
		return "en"
	default:
		return "zh"
	}
}

// formatList 把三个勾选拼成 -format 的值,一个都没勾时仍产 epub。
func formatList(epub, azw3, mobi bool) string {
	var picked []string
	if epub {
		picked = append(picked, "epub")
	}
	if azw3 {
		picked = append(picked, "azw3")
	}
	if mobi {
		picked = append(picked, "mobi")
	}
	if len(picked) == 0 {
		return "epub"
	}
	return strings.Join(picked, ",")
}

// fileExists 看这个路径是不是一个可读的文件(不是文件夹)。
func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// absPath 把拖进来的相对路径补成绝对路径,好让队列能分辨同一个文件的
// 两种写法。补不出来的原样留着,核心库会给出它自己的报错。
func absPath(path string) string {
	if abs, err := filepath.Abs(path); err == nil {
		return abs
	}
	return path
}

// newBook 按 txt 路径建一份带默认值的 Book,默认值与 CLI 共用 kafcli.SetDefault。
func newBook(path string) *kafcli.Book {
	book := &kafcli.Book{Filename: path}
	kafcli.SetDefault(book)
	return book
}

// bookInfo 是加入队列时想知道的信息,全部来自 kafcli.Check。
type bookInfo struct {
	Bookname string
	Author   string
	// Out 是核心库按书名定下的输出目录,界面直接显示它。
	Out string
}

// probeBook 跑一遍 kafcli.Check:入队时的校验规则与 CLI 完全一致,
// 图形界面不在它之外另立标准。Check 会读 txt 开头约 64KB 从正文识别书名作者
// (识别不到再回退文件名),不会整本读;只有封面选了 orly 才会有网络请求,
// 那是转换时才可能发生的事。
func probeBook(ctx context.Context, book *kafcli.Book) (bookInfo, error) {
	if err := kafcli.Check(ctx, book, kafcli.Version); err != nil {
		return bookInfo{}, err
	}
	return bookInfo{Bookname: book.Bookname, Author: book.Author, Out: book.Out}, nil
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

// canceledText 是取消后写在条目上的说明。
const canceledText = "已取消"

// defaults 返回这本书刚建好、未经用户改动的那份 Book。章节正则的默认值只在
// kafcli.SetDefault 里定一处,界面上摆给用户看的就是它。
func (it *queueItem) defaults() (kafcli.Book, bool) {
	// path 为空是「默认设置」页那份容器:它没有 txt,但同样要拿到命令行默认值,
	// 否则那一页的规则与排版会是空的（而对话框里却有值），两种视角对不上。
	if it.path != "" && !fileExists(it.path) {
		return kafcli.Book{}, false
	}
	// 命令行那套默认值(含 KAF_CLI_* 环境变量)也灌一遍,界面初始值就与只写了
	// 一个文件名的 kaf-cli 一致。
	book, err := baseBook(it.path)
	if err != nil {
		return kafcli.Book{}, false
	}
	return *book, true
}

// baseBook 造一本只填了文件名的 Book:先把命令行的参数默认值灌进来,再让
// SetDefault 补剩下的。默认值因此全项目只定义一处,图形界面不自己猜。
func baseBook(path string) (*kafcli.Book, error) {
	book := newBook(path)
	if err := kafcli.NewBookFlags(book).Parse(nil); err != nil {
		return nil, err
	}
	kafcli.SetDefault(book)
	book.Filename = path
	return book, nil
}

// bookOf 把这一项拼成要交给 kafcli 的 Book。下拉与勾选里存的是给人看的
// 字面量,到这儿才换成命令行认的值;输出用绝对路径,不受进程工作目录影响。
func (it *queueItem) bookOf() (kafcli.Book, bool) {
	book, ok := it.defaults()
	if !ok {
		return kafcli.Book{}, false
	}
	name := strings.TrimSpace(it.bookname.Get())
	if name == "" {
		name = strings.TrimSuffix(filepath.Base(it.path), filepath.Ext(it.path))
	}
	book.Bookname = name
	book.Author = strings.TrimSpace(it.author.Get())
	book.Lang = langValue(it.lang.Get())
	book.Encoding = encodingValue(it.encoding.Get())
	book.Format = formatList(it.epub.Get(), it.azw3.Get(), it.mobi.Get())
	book.Out = outPath(it.out.Get(), name)
	applyRules(&book, it)
	applyDesign(&book, it)
	return book, true
}

// applyRules 把「章节与正则」页上的格子盖到 book 上。留空的不改,沿用默认值,
// 与命令上不传 -match 完全一致。
func applyRules(book *kafcli.Book, it *queueItem) {
	book.Match = orDefault(it.match.Get(), book.Match)
	book.VolumeMatch = orDefault(it.volMatch.Get(), book.VolumeMatch)
	book.ExclusionPattern = orDefault(it.exclude.Get(), book.ExclusionPattern)
	book.UnknownTitle = orDefault(it.unknown.Get(), book.UnknownTitle)
	book.SeparateChapterNumber = it.separate.Get()
	// -tips 默认 true(命令行如此),它会在书的首尾各插一章「制作说明」。
	// 图形界面把它摊开成勾选框,因为它直接改变章节列表里能看到的东西。
	book.Tips = it.tips.Get()
}

// orDefault 在格子里没东西时退回默认值。
func orDefault(value, fallback string) string {
	if v := strings.TrimSpace(value); v != "" {
		return v
	}
	return fallback
}

// 封面三种模式。下拉里存给人看的名字,递给 kafcli 的是 -cover 认的值。
const (
	coverAuto  = "同目录 cover.png"
	coverOrly  = "orly 色卡(联网)"
	coverNone  = "不使用封面"
	orlyRandom = "随机"
)

// covers 是封面下拉的选项,顺序就是界面上的顺序。
var covers = []string{coverAuto, coverOrly, coverNone}

// coverValue 把选项换成 -cover 的取值。图片不存在时核心库会自己退回到无封面。
func coverValue(label string) string {
	switch label {
	case coverOrly:
		return "orly"
	case coverNone:
		return "none"
	default:
		return "cover.png"
	}
}

// coverLabel 是反方向:把默认值换成下拉里那一行。
func coverLabel(value string) string {
	switch value {
	case "orly", "gen":
		return coverOrly
	case "", "none":
		return coverNone
	default:
		return coverAuto
	}
}

// orlyIdxValue 把「随机」换成 -1(kafcli 里 -1 就是随机),其余直接转数字。
func orlyIdxValue(label string) int {
	n, err := strconv.Atoi(strings.TrimSpace(label))
	if err != nil || label == orlyRandom {
		return -1
	}
	return n
}

// orlyIdxLabel 是反方向:把 Book 里的编号换成下拉里那一行。
func orlyIdxLabel(idx int) string {
	if idx < 0 {
		return orlyRandom
	}
	return strconv.Itoa(idx)
}

// orlyIdxs 是图案编号下拉:随机 + 0..41。
func orlyIdxs() []string {
	opts := make([]string, 0, 42)
	opts = append(opts, orlyRandom)
	for i := range 42 {
		opts = append(opts, strconv.Itoa(i))
	}
	return opts
}

// aligns 与 indents 直接拿命令行的取值当选项,少一层翻译。
var aligns = []string{"left", "center", "right"}

// indents 是段落缩进字数(0..6)。真正的默认值只有一个 2,这里给几个常用值。
func indents() []string {
	opts := make([]string, 0, 7)
	for i := range 7 {
		opts = append(opts, strconv.Itoa(i))
	}
	return opts
}

// uintOr 把下拉里的数字转成 uint,转不了就用默认值。
func uintOr(value string, fallback uint) uint {
	n, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || n < 0 {
		return fallback
	}
	return uint(n)
}

// applyDesign 把「封面与排版」那一页的选项写进 Book。行高与标题字号留空就是
// 不传这个参数,用阅读器自己的默认值 —— 所以这两个不退回 base 的值。
func applyDesign(book *kafcli.Book, it *queueItem) {
	if path := strings.TrimSpace(it.coverFile.Get()); path != "" {
		book.Cover = path
	} else {
		book.Cover = coverValue(it.cover.Get())
	}
	book.CoverOrlyColor = strings.TrimSpace(it.orlyColor.Get())
	book.CoverOrlyIdx = orlyIdxValue(it.orlyIdx.Get())
	book.Align = it.align.Get()
	book.Indent = uintOr(it.indent.Get(), book.Indent)
	book.Bottom = orDefault(it.bottom.Get(), book.Bottom)
	book.LineHeight = strings.TrimSpace(it.lineHeight.Get())
	book.TitleSize = strings.TrimSpace(it.titleSize.Get())
	book.CustomCSSFile = strings.TrimSpace(it.cssFile.Get())
}

// job 是开工那一刻抓好的一本要转的书。后台线程不能碰信号:Get 与 Set 都会动
// mygo 里面的反应式全局量,界面线程同时就在跑这些量,-race 抓到过(界面帧里的
// reactive.Owner.Run 撞上后台的 Signal.Get)。所以 bookOf 这种读一堆信号的活
// 全在界面线程做完,递给后台的只剩普通数据。
//
// it 只用来把状态画回那一行,而且只在 onUI 里碰。
type job struct {
	it     *queueItem
	book   kafcli.Book
	usable bool
}

// snapshotJobs 把整队抓成 job。必须在界面线程调用:bookOf 读信号。
func (a *app) snapshotJobs() []job {
	jobs := make([]job, 0, len(a.items))
	for i := range a.items {
		it := &a.items[i]
		book, usable := it.bookOf()
		jobs = append(jobs, job{it: it, book: book, usable: usable})
	}
	return jobs
}

// start 后台开始转换整队。已经在转就不重复开。
func (a *app) start() {
	if !a.readyToStart() {
		return
	}
	// 开工前先把这本书的设置记下来:下次入队的新书默认沿用它。
	a.rememberPrefs()
	// 下面两行必须在开后台之前做完:进了后台就再也不能读信号,也不能碰 post。
	jobs := a.snapshotJobs()
	onUI := a.onUI
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	a.running.Set(true)
	a.total.Set(a.count())
	a.done.Set(0)
	a.percent.Set(0)
	a.touch()
	go func() {
		defer func() {
			// 收尾同样要交回主线程:cancel 字段只在主线程改,否则它和 stopAll 抢。
			onUI(func() {
				a.cancel = nil
				a.running.Set(false)
				a.touch()
			})
		}()
		a.runQueue(ctx, jobs, onUI)
	}()
}

// stopAll 取消正在跑的整队转换。没在跑什么都不做。
func (a *app) stopAll() {
	if a.cancel != nil {
		a.cancel()
	}
}

// runQueue 逐本串行转换,返回成功的本数。串行是有意的:进度里的「第几本」
// 要跟用户在队列里看到的顺序一致,并发跑会让它和 kindlegen 一起乱。
//
// 这个函数跑在后台线程,参数里递进来的全是普通数据:它只允许通过 onUI 改信号,
// 自己一次 Get / Set 都不能做(原因见 job)。除了 productAt 里的 os.Stat,它不碰界面。
func (a *app) runQueue(ctx context.Context, jobs []job, onUI func(func())) int {
	// Printer 整次转换共用一个,输出全接到日志面板。它只写人话不报数字,
	// 所以进度条的数字由 advance 自己数。类型名写不出来(internal/progress
	// 对外不可导入),靠 := 推。
	printer := kafcli.NewPrinter(a.consoleWriter())

	ok := 0
	// product 记最近一本成功的产物在哪,给完成提示那个按钮用。它只看本地文件
	// 不碰信号,所以在后台线程算；读它的是下面那次 onUI,两者之间隔着 post 的
	// channel,递手关系成立。
	var product finishTarget
	for i := range jobs {
		j := &jobs[i] // Book 有四百多字节,按地址递;下面拷一份是因为 kafcli.Convert 会改它
		it := j.it
		book := j.book
		if !j.usable {
			onUI(func() {
				it.fail("文件已经不在了")
				a.advance()
			})
			continue
		}
		if ctx.Err() != nil {
			onUI(func() {
				it.fail(canceledText)
				a.advance()
			})
			continue
		}
		onUI(it.markRunning)
		book.Printer = printer
		if err := kafcli.Convert(ctx, &book); err != nil {
			msg := cleanError(err)
			onUI(func() {
				it.fail(msg)
				a.advance()
			})
			continue
		}
		onUI(func() {
			it.succeed()
			a.advance()
		})
		ok++
		product = productAt(book.Out)
	}
	// 汇总那一行要改信号,所以在主线程上算。失败数用 len(jobs) 而不是队列长度:
	// 开工后队列理应动不了,但拿开工前抓好的数算,怎么都不会算出负数。
	onUI(func() {
		failed := len(jobs) - ok
		a.status.Set("完成 " + strconv.Itoa(ok) + " 本,失败 " + strconv.Itoa(failed) + " 本")
		a.finishToast(ok, failed, product)
	})
	return ok
}

// advance 把进度往前推一本。失败也算推了一本书,不然一本坏书就能把
// 进度条卡在中间。跑完进度条是满的,成败看底栏那行字。
func (a *app) advance() {
	a.done.Update(func(n int) int { return n + 1 })
	if total := a.total.Get(); total > 0 {
		a.percent.Set(float64(a.done.Get()) / float64(total))
	}
}

// cleanError 把错误收成一行。核心库的报错本来就面向用户,这里只保证不夹
// 换行;太长的截断,完整过程在控制台日志里。
func cleanError(err error) string {
	if errors.Is(err, context.Canceled) {
		return canceledText
	}
	text := strings.Join(strings.Fields(err.Error()), " ")
	runes := []rune(text)
	const limit = 120
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit]) + "…"
}
