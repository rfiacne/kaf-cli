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
// kafcli 在后台线程写,界面在主线程读,所以切片自己上锁。
//
// 但锁只护得住 lines,护不住 text:text 是 MyGo 的信号,只能在主线程改。
// 早先 appendLine 在后台线程直接 Set 它,-race 报过竞争(后台的 Set 撞上界面
// 线程正在跑的反应式计算),所以推给界面那一下得先交回主线程——就是下面的 onUI。
// logEntry 是日志的一行加上入队时刻。设计稿的 log() 给每行都带
// [HH:MM:SS] 前缀(稿子 414-419 行),所以每行入队时就把时间定下来;
// lines 仍是不带时刻的原文,老消费方(Value/display/底栏最后一行)不动。
type logEntry struct{ ts, line string }

// logSnapshot 把切片装进可比的指针里:ui.Signal 要求值可比,而信号要的
// 只是「换了一份」这个事实,所以每推一次新建一个快照。
type logSnapshot struct{ entries []logEntry }

type Ring struct {
	mu    sync.Mutex
	lines []string
	// entries 与 lines 同步进,每行多一个时间戳;界面按行上色渲染靠它。
	entries []logEntry
	text    *ui.Signal[string]
	// rows 是带时间戳快照的指针信号:每推一次换一个新指针(指针可比,
	// 切片本身不可比),界面读它,MyGo 才知道日志变了、该重画。
	rows *ui.Signal[*logSnapshot]
	// onUI 把一次改动交回主线程,由 newApp 接上 app.onUI。没接上 (单独用 Ring
	// 的单测) 就地执行。
	onUI func(func())
}

// NewRing 建一个空的日志缓冲。
func NewRing() *Ring {
	return &Ring{text: ui.NewSignal(""), rows: ui.NewSignal((*logSnapshot)(nil))}
}

// WriteString 追加一段输出:按行切,逐行入队。进度行用 \r 原地刷新,
// 到这儿会变成一次独立输出,所以每刷新一次就多一行——v1 先照实留着,
// 反正有条数上限;真嫌吵再按前缀合并。
// 不能只盯着最后一段:kaf-cli 每次写的都是带行尾换行的整行,最后一段必定是
// 空字串,早先的做法会把整段输出丢掉,日志永远是空的。
func (r *Ring) WriteString(text string) {
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r", "\n"), "\n") {
		line = strings.TrimRight(line, " \t")
		if line == "" {
			continue
		}
		r.appendLine(line)
	}
}

// appendLine 入队一行,并把合并后的文本与带时间戳的快照推给界面。
func (r *Ring) appendLine(line string) {
	r.mu.Lock()
	r.lines = append(r.lines, line)
	r.entries = append(r.entries, logEntry{ts: time.Now().Format("15:04:05"), line: line})
	if over := len(r.lines) - consoleLines; over > 0 {
		// 重新分配一份:直接切片会让旧数组一直被占着。
		r.lines = append([]string(nil), r.lines[over:]...)
		r.entries = append([]logEntry(nil), r.entries[over:]...)
	}
	joined := strings.Join(r.lines, "\n")
	entries := &logSnapshot{entries: append([]logEntry(nil), r.entries...)}
	r.mu.Unlock()
	r.push(joined, entries)
}

// push 把日志交给 text 与 rows 两个信号。信号只能主线程改,所以后台写日志时
// 这一步得先交回主线程;已经在主线程上 (onUI 没接) 就直接改。
func (r *Ring) push(joined string, entries *logSnapshot) {
	if r.onUI == nil {
		r.text.Set(joined)
		r.rows.Set(entries)
		return
	}
	r.onUI(func() {
		r.text.Set(joined)
		r.rows.Set(entries)
	})
}

// Value 给界面读全部日志。
func (r *Ring) Value() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return strings.Join(r.lines, "\n")
}

// display 是给界面读的日志文本。读 text 信号是故意的:lines 是普通切片,
// 不读信号 MyGo 就不知道什么时候该重画,日志会一直停在打开那一页时的样子。
func (r *Ring) display() string {
	r.text.Get()
	return r.Value()
}

// snapshot 给界面读带时间戳的逐行快照:它读 rows 信号,当 DynamicOn 的键——
// 每推一次换一个新指针,界面就重建整段;行内容从拿到的快照里取,
// 不在回调里另外读信号(那会报 untracked read)。
func (r *Ring) snapshot() *logSnapshot { return r.rows.Get() }

// Clear 清空日志。
func (r *Ring) Clear() {
	r.mu.Lock()
	r.lines = nil
	r.entries = nil
	r.mu.Unlock()
	r.push("", nil)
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
				ui.Text("等价 kaf-cli 命令").Style(cardTitleStyle)
				ui.Button("复制命令").Style(s.FontSize(shell.fontMicro)).OnClick(a.copyCLI)
			})
			// 命令行可能很长,黑底块里让它自己换行。
			ui.Text(a.cliText).Style(s.Of(s.FontSize(shell.fontMicro), s.Wrap(true), s.LineHeight(1.6),
				s.Font("JetBrains Mono"),
				s.TextColor(shell.consoleFg), s.Background(shell.consoleBg),
				s.Radius(shell.radiusMd), s.Padding(10, 12)))
			ui.Text("命令行按当前设置生成,可以贴进终端里跑。").Style(mutedStyle)
		})
		a.consolePane()
	})
}

// copyCLI 把命令预览复制进剪贴板,省人手选那一大段。
func (a *app) copyCLI() {
	if err := mygo.Clipboard.Write(transfer.TextData(a.cliPreview())); err != nil {
		a.noticeLog("复制命令失败:" + cleanError(err))
		return
	}
	if ctx := a.toastCtx(); ctx != nil {
		ctx.Toast("命令已复制,贴进终端就能跑")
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
			ui.Text("运行日志").Style(cardTitleStyle)
			ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.Radius(shell.radiusMd),
				s.Background(shell.logBg), s.Padding(10, 12)).
				Children(func() {
					// 键函数读 rows 信号(新快照指针即新键),回调里只用参数,
					// 两个信号都在 push 里同一次 onUI 里 Set,不会键新行旧。
					ui.DynamicOn(a.console.snapshot, func(snap *logSnapshot) {
						ui.Column().Style(s.Width(s.Fill), s.GapY(4)).Children(func() {
							if snap == nil {
								return
							}
							for _, e := range snap.entries {
								lv := classifyLogLine(e.line)
								fg, w := logLineColor(lv)
								ui.Row().Style(s.Gap(0), s.Align(s.Start)).Children(func() {
									ui.Text(logPrefix(e.ts, lv)).Style(s.Of(s.FontSize(shell.fontMicro),
										s.Font("JetBrains Mono"), s.TextColor(shell.logTsFg)))
									ui.Text(e.line).Style(s.Of(s.FontSize(shell.fontMicro),
										s.Font("JetBrains Mono"), s.TextColor(fg), s.FontWeight(w),
										s.Wrap(true), s.Grow(1)))
								})
							}
						})
					})
				})
			ui.Row().Style(s.Gap(shell.gap2)).Children(func() {
				ui.Button("清空日志").OnClick(a.console.Clear)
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
