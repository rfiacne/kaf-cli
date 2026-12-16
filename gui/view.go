package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ystyle/kaf-cli/gui/internal/i18n"
	"github.com/ystyle/kaf-cli/gui/internal/settings"
)

// 样式在这里定义一次,各页复用。颜色一律取自 shell (theme.go),
// 别在控件上现写色号。
var (
	brandStyle   = s.Of(s.FontSize(15), s.FontWeight(s.Bold)) // 品牌字;设计稿品牌位没给独立字号,桌面端自定——差异记在 gap.md
	sectionStyle = cardTitleStyle                             // 页面标题 = 设计稿卡题的 text-xs font-semibold
	mutedStyle   = s.TextColor(s.Palette.TextMuted)
	panelStyle   = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(4), s.Gap(shell.gap2))
	contentStyle = s.Of(s.Grow(1), s.Height(s.Fill), s.Padding(20), s.Gap(shell.gap3))
)

// view 是窗口的全部内容,窗口打开时运行一次。
//
// 骨架三块 (对齐设计稿):左侧导航、右侧内容、底栏。导航与底栏在
// shell.go;各页内容还是 viewQueue 等四个函数,由 ui.TabPanels 盯
// a.page 信号切换。
func (a *app) view() {
	// 转换在后台线程跑,而 MyGo 的信号只能在主线程改:把上下文抓住,
	// 后台的每一次状态改动都靠它送回主线程(ui.Context.Post 的文档就是这么说的)。
	ctx := ui.Current()
	a.setPost(ctx.Post, ctx)
	// 主题要在任何控件搭起来之前定死,免得它们先看见一次系统强调色
	// (kafTheme 的注释讲了为什么这是红色按钮的根因)。
	ctx.SetTheme(kafTheme())
	// 界面语言的存储值→落盘+生效。只在这注册一次:文案表变了整棵
	// 树重搭,若把 Effect 放在重建范围内会一次次重复注册。
	ui.Effect(func() {
		code := a.uiLang.Get()
		if code == appliedLang {
			return
		}
		if err := settings.SaveUILang(a.store, code); err != nil {
			a.noticeLog(T().UILangSaveFailed + cleanError(err))
		}
		applyLangCode(code, a)
	})
	// 整棵界面挂在语言信号上:切换时 T() 变了,这里整片重搭,
	// 页面标签、表单、下拉选项名、底栏、弹窗文案全部即时换新。
	ui.DynamicOn(langSig.Get, func(i18n.Text) {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Row().Style(s.Grow(1)).Children(func() {
				a.navRail()
				ui.Column().Style(contentStyle).Children(func() {
					ui.TabPanels(a.page, a.viewQueue, a.viewDefaults, a.viewConsole)
				})
			})
			a.bottomBar()
		})
		// 「这本的规则与排版」弹窗：内容与「默认设置」页同一套表单，只是绑到
		// 点开的那本书（a.editFor）上。放在骨架最后，浮在所有内容之上。
		a.rulesDialog()
	})
}
