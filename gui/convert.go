package main

import (
	"context"
	"errors"
	"strconv"
	"strings"

	kafcli "github.com/ystyle/kaf-cli"
)

// 设置值的换算(下拉字面量 ↔ 命令行取值)、Values→kafcli.Book 的映射与
// 记住的设置的纯逻辑,都在 gui/internal/settings 里,能用 go test 直接测。
// 这里只留界面与转换线程的接线。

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

// canceledText 是取消后写在条目上的说明。
const canceledText = "已取消"

// job 是开工那一刻抓好的一本要转的书。后台线程不能碰信号:Get 与 Set 都会动
// mygo 里面的反应式全局量,界面线程同时就在跑这些量,-race 抓到过(界面帧里的
// reactive.Owner.Run 撞上后台的 Signal.Get)。所以 BookOf 这种读一堆信号的活
// 全在界面线程做完,递给后台的只剩普通数据。
//
// it 只用来把状态画回那一行,而且只在 onUI 里碰。
type job struct {
	it     *queueItem
	book   kafcli.Book
	usable bool
}

// snapshotJobs 把整队抓成 job。必须在界面线程调用:values() 读信号。
func (a *app) snapshotJobs() []job {
	jobs := make([]job, 0, len(a.items))
	for i := range a.items {
		it := &a.items[i]
		book, usable := it.values().BookOf(it.path)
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
