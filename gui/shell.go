package main

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 界面的骨架:左侧导航 + 右侧内容 + 底栏,对齐设计稿 kaf_cli.html。
// 旧版用 ui.Tabs 的横向标签,和设计稿的骨架就对不上;页面切换本身
// 交给 ui.TabPanels 盯 a.page 信号,导航长什么样与它解耦。

// navRail 是左侧栏:品牌、四项导航、底部入队入口与一行小字。
func (a *app) navRail() {
	ui.Column().Style(
		s.Width(shell.railW), s.Height(s.Fill),
		s.Background(shell.rail), s.BorderWidth(1), s.BorderColor(shell.border),
		s.Padding(12), s.GapY(4),
	).Children(func() {
		ui.Row().Style(s.Gap(shell.gap2), s.Align(s.Center), s.Padding(4), s.PaddingY(8)).Children(func() {
			ui.Box().Style(
				s.Width(22), s.Height(22), s.Radius(shell.radiusMd), s.Background(shell.accent),
				s.Align(s.Center), s.Justify(s.Center),
			).Children(func() {
				// 设计稿品牌位是 lucide 的书本图标;颜色跟着文字色走,这里要白。
				icon("book-open", 14).Style(s.TextColor(s.Hex("#ffffff")))
			})
			ui.Column().Style(s.GapY(1)).Children(func() {
				ui.Text("kaf-cli").Style(brandStyle)
				// 设计稿品牌位只有图标与名字,没这行副标题;桌面端补的格式提示,
				// 取稿内最弱字色 slate-400,字号比副标题 10 再低一档——差异记在 gap.md。
				ui.Text("TXT → EPUB / AZW3 / MOBI").
					Style(s.FontSize(shell.fontNano), s.TextColor(shell.textFaint))
			})
		})

		// 三页：队列与日志天生是「应用级」；规则与排版是某本书的属性，
		// 归到「默认设置」（新书继承的那套）+ 队列行上的「规则与排版」弹窗，
		// 不再占两个应用级页签（owner 2026-12-12 定的 D 方案，见 item 30）。
		a.navItem(0, T().NavQueue, "list-checks")
		a.navItem(1, T().NavDefaults, "settings")
		a.navItem(2, T().NavConsole, "terminal")

		ui.Spacer()

		// 底部入口对应设计稿的拖放区:点它选文件,.txt 也可以直接拖进窗口
		// (窗口级 OnFileDrop 在队列页那份不变)。虚线描边是设计稿的形状语言。
		ui.Column().Style(
			s.Width(s.Fill), s.Padding(10), s.GapY(2),
			s.Radius(shell.cardR), s.BorderWidth(1), s.BorderColor(shell.accent),
			s.BorderStyle(s.Dashed),
			s.Hover(s.Background(shell.activeBg)),
		).Children(func() {
			ui.Row().Style(s.Gap(shell.gap15), s.Align(s.Center)).Children(func() {
				icon("file-plus", 13)
				ui.Text(T().DropEntry).Style(s.FontSize(shell.fontMicro), s.FontWeight(s.Bold),
					s.TextColor(shell.activeFg))
			})
			ui.Text(T().AutoDetectHint).Style(s.FontSize(shell.fontMini), mutedStyle)
		}).OnClick(a.pickFiles)
		ui.Text(T().InProcessHint).
			Style(s.FontSize(shell.fontMini), s.TextColor(shell.textFaint), s.Padding(4))
	})
}

// navItem 是侧栏里的一项,图标用设计稿那套 lucide。label 在建树时读
// 当前语言,切语言会随 DynamicOn 重建。选中态用反应式的底色与字色,
// 读 a.page 发生在属性绑定里,不算 Untracked。
func (a *app) navItem(idx int, label, iconName string) {
	on := func() bool { return a.page.Get() == idx }
	ui.Row().Style(
		s.Width(s.Fill), s.Padding(6, 12), s.Gap(shell.gap2), s.Align(s.Center),
		s.Radius(shell.radiusMd),
		s.Hover(s.Background(shell.activeBg)),
		s.Background(func() s.Color {
			if on() {
				return shell.activeBg
			}
			return s.Color{}
		}),
		s.TextColor(func() s.Color {
			if on() {
				return shell.activeFg
			}
			return s.Color{}
		}),
		s.When(on, s.FontWeight(s.Bold)),
	).OnClick(func() { a.page.Set(idx) }).Children(func() {
		icon(iconName, 14)
		ui.Text(label).Style(s.FontSize(shell.fontXs))
		if idx == 0 {
			// 队列条数徽章:设计稿在「转换队列」右侧那个小圆角计数,
			// 字号 = 其 text-[10px] font-mono。
			ui.Text(func() string { return strconv.Itoa(a.count()) }).Style(
				s.FontSize(shell.fontMini), s.Font("JetBrains Mono"), mutedStyle,
			)
		}
	})
}

// bottomBar 是底栏:状态点、状态文字、进度、计数,右侧操作按钮。
// 内容与旧版一致,形状对齐设计稿(通栏、浅底、上缘描边)。
func (a *app) bottomBar() {
	ui.Row().Style(
		s.Width(s.Fill), s.Height(shell.barH), s.PaddingX(16), s.Gap(10),
		s.Align(s.Center), s.Background(shell.rail),
		s.BorderWidth(1), s.BorderColor(shell.border),
	).Children(func() {
		// 状态点:就绪绿色,在转蓝色。
		ui.Box().Style(s.Width(8), s.Height(8), s.Radius(4), s.Background(func() s.Color {
			if a.running.Get() {
				return shell.accent
			}
			return shell.ok
		}))
		ui.Text(a.statusText).Style(mutedStyle)
		ui.ProgressBar(a.percent).Style(s.Width(140))
		ui.Text(a.countText).Style(s.FontSize(shell.fontMicro), s.TextColor(shell.textFaint))
		ui.Spacer()
		// 设计稿底栏按钮带图标:停止是方框,开始是三角。
		// Button("") 保留 children,图标和文字就是同一个按钮的两块内容。
		ui.Button("").Disabled(func() bool { return !a.running.Get() }).OnClick(a.stopAll).
			Style(s.Direction(s.Horizontal), s.Gap(shell.gap15), s.Align(s.Center)).
			Children(func() {
				icon("square", 12)
				ui.Text(T().Stop).Style(s.FontSize(shell.fontMicro))
			})
		ui.PrimaryButton("").Disabled(func() bool { return !a.readyToStart() }).OnClick(a.start).
			Style(s.Direction(s.Horizontal), s.Gap(shell.gap15), s.Align(s.Center)).
			Children(func() {
				icon("play", 12)
				ui.Text(T().StartConvert).Style(s.FontSize(shell.fontXs))
			})
	})
}
