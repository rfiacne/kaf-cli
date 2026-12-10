package main

import (
	"io"
	"strconv"
	"strings"
	"sync"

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
type Ring struct {
	mu    sync.Mutex
	lines []string
	text  *ui.Signal[string]
	// onUI 把一次改动交回主线程,由 newApp 接上 app.onUI。没接上 (单独用 Ring
	// 的单测) 就地执行。
	onUI func(func())
}

// NewRing 建一个空的日志缓冲。
func NewRing() *Ring { return &Ring{text: ui.NewSignal("")} }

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

// appendLine 入队一行,并把合并后的文本推给界面。
func (r *Ring) appendLine(line string) {
	r.mu.Lock()
	r.lines = append(r.lines, line)
	if over := len(r.lines) - consoleLines; over > 0 {
		// 重新分配一份:直接切片会让旧数组一直被占着。
		r.lines = append([]string(nil), r.lines[over:]...)
	}
	joined := strings.Join(r.lines, "\n")
	r.mu.Unlock()
	r.push(joined)
}

// push 把日志文本交给 text 信号。信号只能主线程改,所以后台写日志时这一步
// 得先交回主线程;已经在主线程上 (onUI 没接) 就直接改。
func (r *Ring) push(joined string) {
	if r.onUI == nil {
		r.text.Set(joined)
		return
	}
	r.onUI(func() { r.text.Set(joined) })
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

// Clear 清空日志。
func (r *Ring) Clear() {
	r.mu.Lock()
	r.lines = nil
	r.mu.Unlock()
	r.push("")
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

// viewConsole 是第四页:命令行预览 + 日志。两块都进卡,和设计稿同一摆法。
func (a *app) viewConsole() {
	if a.cliText == nil {
		a.cliText = ui.NewMemo(a.cliPreview)
	}
	ui.Column().Style(s.Grow(1), s.GapY(10)).Children(func() {
		formCard("命令预览", func() {
			// 命令行可能很长,黑底块里让它自己换行。
			ui.Text(a.cliText).Style(s.Of(s.FontSize(shell.fontMicro), s.Wrap(true), s.LineHeight(1.6),
				s.Font("JetBrains Mono"),
				s.TextColor(shell.consoleFg), s.Background(shell.consoleBg),
				s.Radius(shell.radiusMd), s.Padding(10, 12)))
			ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
				// 设计稿在顶栏行内和底栏各给了一个复制入口;这里先放行内一个。
				ui.Button("复制 CLI").OnClick(a.copyCLI)
				ui.Text("命令行按当前设置生成,可以贴进终端里跑。").Style(mutedStyle)
			})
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
func (a *app) consolePane() {
	ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.MarginY(5), s.Radius(shell.cardR), s.BorderWidth(1),
		s.BorderColor(shell.border), s.Background(shell.card), s.Padding(14, 12), s.Gap(shell.gap15)).
		Children(func() {
			ui.Text("运行日志").Style(cardTitleStyle)
			ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.Radius(shell.radiusMd), s.BorderWidth(1),
				s.BorderColor(shell.border), s.Background(shell.consoleBg), s.Padding(10, 12)).
				Children(func() {
					ui.Text(a.console.display).Style(s.Of(s.FontSize(shell.fontMicro),
						s.Font("JetBrains Mono"), s.TextColor(shell.consoleFg)))
				})
			ui.Row().Style(s.Gap(shell.gap2)).Children(func() {
				ui.Button("清空日志").OnClick(a.console.Clear)
				ui.Text(a.countText).Style(mutedStyle)
			})
		})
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
