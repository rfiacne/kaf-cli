package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 规则正文很长(默认的正则尤其如此),得允许换行。
var ruleStyle = s.Of(s.FontSize(shell.fontMicro), s.Wrap(true), s.LineHeight(1.6),
	s.TextColor(shell.textSoft))

// viewChapters 是第二页:章节正则与试解析。四格规则对应命令行的
// -match / -vol-match / -exclude / -unknown,留空就用默认值。
// 整页可纵向滚动:选中一本书后三张卡摞起来比窗口高。
func (a *app) viewChapters() {
	ui.Column().Style(panelStyle).Children(func() {
		ui.Text("章节与正则").Style(sectionStyle)
		ui.Text("改完规则点「试解析」看命中情况。试解析只读 txt 并列章节,不写文件。").Style(mutedStyle)
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			// 整页跟着选中项重建:四格规则各自绑自己的信号,改一格只重画那一格。
			ui.DynamicOn(a.selected, func(it *queueItem) {
				if it == nil {
					a.defaultRuleTable()
					return
				}
				a.chapterForm(it)
			})
		})
	})
}

// defaultRuleTable 是没选中书时的只读视图:把默认规则摆出来,
// 省得这一页空着,也让用户知道「不填」实际会用什么。
func (a *app) defaultRuleTable() {
	formCard("默认规则", func() {
		ui.Text("先在「转换队列」里选中一本书。下面是不改规则时实际生效的默认值。").Style(mutedStyle)
		for _, line := range defaultRules() {
			ui.Text(line.label).Style(labelStyle)
			ui.Text(line.value).Style(ruleStyle)
		}
	})
}

// chapterForm 是选中那本书的规则编辑区,按设计稿分三张卡摆。
func (a *app) chapterForm(it *queueItem) {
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
