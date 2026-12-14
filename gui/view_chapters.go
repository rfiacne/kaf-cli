package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 规则正文很长(默认的正则尤其如此),得允许换行。
var ruleStyle = s.Of(s.FontSize(shell.fontMicro), s.Wrap(true), s.LineHeight(1.6),
	s.TextColor(shell.textSoft))

// chapterForm 是「规则」那三张卡。默认设置页绑 a.defaults，单本弹窗绑
// 点开的那本书——同一套表单，避免两处漂移。
// withParse 控制要不要「试解析」那张卡：它要读某本书的 txt，默认设置页没有
// 文件可读，摆上去只会让人点了报错。
// withList 控制试解析结果里那份章节列表：抽屉里地方小，只留一行结果摘要，
// 完整列表在真正要核对时回「默认设置」页之外的场景已经不需要了。
func (a *app) chapterForm(it *queueItem, withParse, withList bool) {
	formCard("正则规则", func() {
		ui.Text("章节标题正则 -match").Style(labelStyle)
		ui.TextInput(it.match)
		ui.Text("卷标题正则 -vol-match").Style(labelStyle)
		ui.TextInput(it.volMatch)
		ui.Text("排除正则 -exclude(匹配上的行不算章节)").Style(labelStyle)
		ui.TextInput(it.exclude)
		ui.Text("无标题章节的名字 -unknown").Style(labelStyle)
		ui.TextInput(it.unknown)
	})

	formCard("章节排版与附加", func() {
		ui.Text("章节序号与标题分开排版 -separate").Style(labelStyle)
		ui.Checkbox(it.separate, "把「第一章」这类序号单独成段")
		ui.Text("附加章节 -tips").Style(labelStyle)
		ui.Checkbox(it.tips, "在书的首尾加入「制作说明」章节(命令行默认加)")
	})

	if !withParse {
		return
	}
	formCard("试解析", func() {
		// 解析跑在后台,但点下去这一下全在界面线程做完:快照 + 起协程(见 chapters.go)。
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.PrimaryButton("试解析").Disabled(func() bool { return it.parsing.Get() }).
				OnClick(func() { a.startParse(it) })
			ui.Text(func() string {
				if it.parsing.Get() {
					return "解析中…"
				}
				return textOr(it.parseResult.Get(), "还没试过")
			}).Style(s.FontSize(shell.fontMicro), s.TextColor(shell.textStrong))
		})
		if !withList {
			return
		}
		ui.Text("章节列表").Style(labelStyle)
		// 外层整页已经能滚,这里就给个封顶高度,不然套娃滚动会互相抢。
		ui.ScrollView().Style(s.MaxHeight(200), s.Width(s.Fill), s.Radius(shell.radiusMd), s.BorderWidth(1),
			s.BorderColor(shell.border), s.Background(shell.panel), s.Padding(10, 12)).
			Children(func() {
				// 设计稿把章节列成一排小卡片，每行 = 微字(11) 章题 + 极小字(10) 蓝字卷前缀；
				// 这里为了不做「按 ][ 拆卷名」这种碎字符串的活，整行渲成一列极小字(10)。
				// 字号差异记在 gap.md：行高/颜色对得上，卷前缀没单独降一档。
				ui.Text(func() string {
					return textOr(it.parseList.Get(), "点「试解析」后,这里列出识别到的章节标题。")
				}).Style(s.FontSize(shell.fontMini), s.LineHeight(1.7))
			})
	})
}
