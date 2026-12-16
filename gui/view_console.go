package main

import (
	"io"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// consoleLines 是日志面板最多留下的行数。整本书的进度会一直写,不设上限
// 既吃内存也把人淹了。
const consoleLines = 400

// Ring 是控制台日志:固定长度的环形队列,外加一个给界面读的信号。
// kafcli 在后台线程写,界面在主线程读。
//
// 后台只往 pending 里追加(上锁),真正的环形缓冲只在主线程的 flush 里改;
// 这样界面拿到的切片不会和后台写入竞争,也不需要每来一行就复制 400 条给界面。
// 信号只存一个版本号,MyGo 的 keyed ui.List 按 seq 复用行,只重画变了的行。
//
// logEntry 是日志的一行加上入队时刻。设计稿的 log() 给每行都带
// [HH:MM:SS] 前缀(稿子 414-419 行),所以每行入队时就把时间定下来。
type logEntry struct {
	seq  uint64
	ts   string
	line string
}

type Ring struct {
	mu sync.Mutex
	// pending 承接后台写入,由 flush 搬到界面缓冲。
	pending   []logEntry
	nextSeq   uint64
	scheduled bool
	// buf 是 2*consoleLines 的环形窗口,head/count 标出当前连续的可见段;
	// 满了以后每 consoleLines 行才整体搬一次,摊到每行是 O(1)。
	buf   []logEntry
	head  int
	count int
	// rev 只在缓冲内容变化时递增,是界面刷新信号。
	rev *ui.Signal[int]
	// onUI 把一次改动交回主线程,由 newApp 接上 app.onUI。没接上 (单独用 Ring
	// 的单测) 就地执行。
	onUI func(func())
}

// NewRing 建一个空的日志缓冲。
func NewRing() *Ring {
	return &Ring{
		buf: make([]logEntry, consoleLines*2),
		rev: ui.NewSignal(0),
	}
}

// WriteString 追加一段输出:按行切,逐行入队。进度行用 \r 原地刷新,
// 到这儿会变成一次独立输出,所以每刷新一次就多一行——v1 先照实留着,
// 反正有条数上限;真嫌吵再按前缀合并。
// 不能只盯着最后一段:kaf-cli 每次写的都是带行尾换行的整行,最后一段必定是
// 空字串,早先的做法会把整段输出丢掉,日志永远是空的。
func (r *Ring) WriteString(text string) {
	scheduled := false
	r.mu.Lock()
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r", "\n"), "\n") {
		line = strings.TrimRight(line, " \t")
		if line == "" {
			continue
		}
		r.nextSeq++
		r.pending = append(r.pending, logEntry{
			seq:  r.nextSeq,
			ts:   time.Now().Format("15:04:05"),
			line: line,
		})
		if !r.scheduled {
			r.scheduled = true
			scheduled = true
		}
	}
	r.mu.Unlock()
	if scheduled {
		// 一批写只排一次 UI 回调;回调执行前继续来的行会合并进同一次 flush。
		r.postFlush()
	}
}

func (r *Ring) postFlush() {
	if r.onUI == nil {
		r.flush()
		return
	}
	r.onUI(r.flush)
}

// flush 把后台攒下的 pending 搬进环形缓冲并通知界面。只能在主线程跑。
func (r *Ring) flush() {
	r.mu.Lock()
	pending := r.pending
	r.pending = nil
	r.scheduled = false
	for _, e := range pending {
		r.appendToView(e)
	}
	r.mu.Unlock()
	if len(pending) > 0 {
		r.rev.Update(func(n int) int { return n + 1 })
	}
}

func (r *Ring) appendToView(e logEntry) {
	if r.count == consoleLines {
		r.head++
		r.count--
	}
	if r.head+r.count == len(r.buf) {
		copy(r.buf, r.buf[r.head:r.head+r.count])
		r.head = 0
	}
	r.buf[r.head+r.count] = e
	r.count++
}

// entriesValue 给 keyed ui.List 读当前可见的连续段;先读 rev,日志变化时
// 列表才会重新绑定。返回值指向主线程独占的缓冲,调用方不要留到下一次 flush 之后。
func (r *Ring) entriesValue() []logEntry {
	r.rev.Get()
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.buf[r.head : r.head+r.count]
}

// Value 给界面读全部日志。
func (r *Ring) Value() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.count == 0 {
		return ""
	}
	lines := make([]string, r.count)
	for i := 0; i < r.count; i++ {
		lines[i] = r.buf[r.head+i].line
	}
	return strings.Join(lines, "\n")
}

// display 是给界面读的日志文本。读 rev 信号是故意的:日志变化时看它的人
// 才会重新求值。
func (r *Ring) display() string {
	r.rev.Get()
	return r.Value()
}

// Clear 清空日志。
func (r *Ring) Clear() {
	r.mu.Lock()
	r.pending = nil
	r.head, r.count = 0, 0
	r.mu.Unlock()
	r.rev.Update(func(n int) int { return n + 1 })
}

// writerFunc 把函数当成 io.Writer 用。标准库同类的东西在 http 包里,
// 不值得为它多引一个依赖。
type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

// consoleWriter 把 kafcli 的输出接到日志面板上,顺手把最后一行当作当前进度
// 写给底栏:kaf-cli 每有动作就写一行话,「最新一行」就是它正在做的事。
// Ring 自己有锁,后台直接写;底栏是信号,得交回主线程。
func (a *app) consoleWriter() io.Writer {
	return writerFunc(func(p []byte) (int, error) {
		text := string(p)
		if a.console != nil {
			a.console.WriteString(text)
		}
		line := lastLine(text)
		a.onUI(func() { a.progress.Set(line) })
		return len(p), nil
	})
}

// noticeLog 把界面自己的话写进日志,并且弹一条提示。只写日志等于没写——
// 日志在最后一页,用户点完按钮得当场看见回应。
func (a *app) noticeLog(text string) {
	if a.console != nil {
		a.console.WriteString(text + "\n")
	}
	if ctx := a.toastCtx(); ctx != nil {
		ctx.Toast(text)
	}
}

// lastLine 取一段输出里最后一条非空文本。
func lastLine(text string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r", "\n"), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if line := strings.TrimSpace(lines[i]); line != "" {
			return line
		}
	}
	return ""
}

// viewConsole 是第四页:命令行预览 + 日志。
//
// 这一页按设计稿 kaf_cli.html:322-337 摆,与前三页的「白底圆角卡」不同:
// 稿子里这两块都没有卡片描边,只有「标签在上、色块在下」:标签是
// text-xs font-semibold slate-700,命令行块是 bg-slate-900 + text-emerald-400,
// 日志块是 bg-slate-950 + text-slate-300,两者都是 rounded-lg/p-3、无边框。
// 之前这两块都包在 formCard 里、日志色块自己又加了一圈 border,比稿子多两道边。
func (a *app) viewConsole() {
	if a.cliText == nil {
		a.cliText = ui.NewMemo(a.cliPreview)
	}
	ui.Column().Style(s.Grow(1), s.GapY(10)).Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.MarginY(5), s.Gap(shell.gap15)).Children(func() {
			// 稿子把复制入口放在标签行右侧(第 326 行),不是块下面一颗大按钮。
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Text(T().CLIPreviewTitle).Style(cardTitleStyle)
				ui.Button(T().CopyCommand).Style(s.FontSize(shell.fontMicro)).OnClick(a.copyCLI)
			})
			// 命令行可能很长,黑底块里让它自己换行。
			ui.Text(a.cliText).Style(s.Of(s.FontSize(shell.fontMicro), s.Wrap(true), s.LineHeight(1.6),
				s.Font("JetBrains Mono"),
				s.TextColor(shell.consoleFg), s.Background(shell.consoleBg),
				s.Radius(shell.radiusMd), s.Padding(10, 12)))
			ui.Text(T().CLIPreviewHint).Style(mutedStyle)
		})
		a.consolePane()
	})
}

// copyCLI 把命令预览复制进剪贴板,省人手选那一大段。
func (a *app) copyCLI() {
	if err := mygo.Clipboard.Write(transfer.TextData(a.cliPreview())); err != nil {
		a.noticeLog(T().CopyFailed + cleanError(err))
		return
	}
	if ctx := a.toastCtx(); ctx != nil {
		ctx.Toast(T().CopyDone)
	}
}

// consolePane 是日志面板:黑底,自动跟着最新内容,可以清空。
// 不用 formCard:这一张要吃掉页面剩余高度(Grow),让日志框自己滚。
//
// 每行一个 Text,前缀 [HH:MM:SS] [LEVEL] 用暗一档的 slate-500,正文按
// classifyLogLine 定级上色(owner 追加项;档位的出处见 theme.go 与 loglevel.go)。
// 稿子 console-pane 是 bg-slate-950 text-slate-300,行间距 space-y-1=4px,
// 并且**没有边框**——这里不套卡片也不描边,只留标签 + 圆角色块。
func (a *app) consolePane() {
	ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.MarginY(5), s.Gap(shell.gap15)).
		Children(func() {
			ui.Text(T().RunLog).Style(cardTitleStyle)
			ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.Radius(shell.radiusMd),
				s.Background(shell.logBg), s.Padding(10, 12)).
				Children(func() {
					ui.List(a.console.entriesValue, func(e logEntry) uint64 { return e.seq },
						func(e logEntry, _ ui.ListRow) {
							lv := classifyLogLine(e.line)
							fg, w := logLineColor(lv)
							ui.Row().Style(s.Width(s.Fill), s.Gap(0), s.Align(s.Start)).Children(func() {
								ui.Text(logPrefix(e.ts, lv)).Style(s.Of(s.FontSize(shell.fontMicro),
									s.Font("JetBrains Mono"), s.TextColor(shell.logTsFg)))
								ui.Text(e.line).Style(s.Of(s.FontSize(shell.fontMicro),
									s.Font("JetBrains Mono"), s.TextColor(fg), s.FontWeight(w),
									s.Wrap(true), s.Grow(1)))
							})
						}).Style(s.Grow(1), s.Width(s.Fill)).FollowEnd()
				})
			ui.Row().Style(s.Gap(shell.gap2)).Children(func() {
				ui.Button(T().ClearLog).OnClick(a.console.Clear)
				ui.Text(a.countText).Style(mutedStyle)
			})
		})
}

// logLineColor 把日志档位翻成 (字色, 是否加粗):普通/耗时/警告/失败一行一个色,
// 汇总行额外加粗。色号全部在 theme.go 里登记过出处。
func logLineColor(lv logLevel) (s.Color, s.Weight) {
	switch lv {
	case logOK:
		return shell.logOkFg, s.Regular
	case logWarn:
		return shell.logWarnFg, s.Regular
	case logError:
		return shell.logErrFg, s.Regular
	case logMetric:
		return shell.logMetFg, s.Regular
	case logSummary:
		return shell.logSumFg, s.Medium
	default:
		return shell.logInfoFg, s.Regular
	}
}

// countText 是进度条旁边的「处理了几本 / 共几本」。
func (a *app) countText() string {
	total := a.total.Get()
	if total == 0 {
		return ""
	}
	done := a.done.Get()
	if done > total {
		done = total
	}
	return strconv.Itoa(done) + "/" + strconv.Itoa(total)
}
