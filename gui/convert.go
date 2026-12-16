package main

import (
	"context"
	"errors"
	"path/filepath"
	"strings"

	kafcli "github.com/ystyle/kaf-cli"
	"github.com/ystyle/kaf-cli/gui/internal/settings"
)

// 设置值的换算(下拉字面量 ↔ 命令行取值)、Values→kafcli.Book 的映射与
// 记住的设置的纯逻辑,都在 gui/internal/settings 里,能用 go test 直接测。
// 这里只留界面与转换线程的接线。

// bookInfo 是加入队列时想知道的信息,只包含轻量识别出的书名和作者。
type bookInfo struct {
	Bookname string
	Author   string
}

// probeBook 只走 kafcli.DetectBookMeta 的轻量路径:入队阶段不需要校验编码、
// 检查封面、编译正则或验证输出目录,那些留给真正转换时的 Check。
// 正文没识别出书名时退回文件名去扩展名,与核心库的保底口径一致。
func probeBook(path string) bookInfo {
	meta := kafcli.DetectBookMeta(settings.NewBook(path))
	name := meta.Bookname
	if name == "" {
		base := filepath.Base(path)
		name = strings.TrimSuffix(base, filepath.Ext(base))
	}
	return bookInfo{Bookname: name, Author: meta.Author}
}

// canceledText 是取消后写在条目上的说明。多语言路径上它只是兜底:
// cleanError 可能在后台线程跑(不能读文案表),真正的展示文案由
// 界面线程用 T().Canceled 覆盖(见 runQueue 的取消分支)。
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
				it.fail(T().FileGone)
				a.advance()
			})
			continue
		}
		if ctx.Err() != nil {
			onUI(func() {
				it.fail(T().Canceled)
				a.advance()
			})
			continue
		}
		onUI(it.markRunning)
		book.Printer = printer
		if err := kafcli.Convert(ctx, &book); err != nil {
			canceled := errors.Is(err, context.Canceled)
			msg := cleanError(err)
			onUI(func() {
				if canceled {
					// cleanError 在后台线程跑,拿不到当前语言;
					// 取消这种能本地化的说法在界面线程补翻。
					msg = T().Canceled
				}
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
		a.status.Set(statusBar{kind: barSummary, ok: ok, failed: failed})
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
