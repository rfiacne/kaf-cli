package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 样式在这里定义一次,各页复用。
var (
	windowStyle  = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12))
	brandStyle   = s.Of(s.FontSize(18), s.FontWeight(s.Bold))
	sectionStyle = s.Of(s.FontSize(15), s.FontWeight(s.Bold))
	mutedStyle   = s.TextColor(s.Palette.TextMuted)
	panelStyle   = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(4), s.Gap(8))
)

// view 是窗口的全部内容,窗口打开时运行一次。
func (a *app) view() {
	// 转换在后台线程跑,而 MyGo 的信号只能在主线程改:把上下文抓住,
	// 后台的每一次状态改动都靠它送回主线程(ui.Context.Post 的文档就是这么说的)。
	ctx := ui.Current()
	a.setPost(ctx.Post)
	a.ctx = ctx
	ui.Column().Style(windowStyle).Children(func() {
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text("kaf-cli").Style(brandStyle)
			ui.Text("TXT → EPUB / AZW3 / MOBI").Style(mutedStyle)
		})
		ui.Tabs(a.page, "转换队列", "章节与正则", "封面与排版", "CLI 与日志")
		ui.TabPanels(a.page, a.viewQueue, a.viewChapters, a.viewDesign, a.viewConsole)
		ui.Divider()
		ui.Row().Style(s.Gap(10)).Children(func() {
			ui.Text(a.statusText).Style(mutedStyle)
			ui.ProgressBar(a.percent).Style(s.Width(180))
			ui.Text(a.countText).Style(mutedStyle)
			ui.Spacer()
			ui.PrimaryButton("开始转换").Disabled(func() bool { return !a.readyToStart() }).OnClick(a.start)
			ui.Button("停止").Disabled(func() bool { return !a.running.Get() }).OnClick(a.stopAll)
		})
	})
}
