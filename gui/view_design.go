package main

import (
	"strconv"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// viewDesign 是第三页:封面与排版。这一页的每一项都是命令行上已有的参数,
// 括号里标了对应的 flag,方便回命令行时用同一套设置。
func (a *app) viewDesign() {
	ui.Column().Style(panelStyle).Children(func() {
		ui.Text("封面与排版").Style(sectionStyle)
		ui.Text("这些参数决定 epub 的封面与样式表。行高、标题字号留空时交给阅读器自己决定。").Style(mutedStyle)
		// 与第二章页一样:整页跟着选中项重建,字段各绑各的信号。
		ui.DynamicOn(a.selected, func(it *queueItem) {
			if it == nil {
				a.defaultDesign()
				return
			}
			ui.Row().Style(s.Grow(1), s.Gap(20)).Children(func() {
				// Height(Fill) 不能省:Row 的底子自带 Align(Center)(mygo
				// engine.go:1976),不给高度的 ScrollView 会按内容自然高
				// (layout_flex.go:905)被居中摆进行里(layout_flex.go:1105
				// 的 room/2 是负数),整块盖到页题上方且自身不产生可滚
				// 溢出——选中书后页题被盖、滚轮也滚不动就是这么来的。
				ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					a.designForm(it)
				})
				a.coverPreview(it)
			})
		})
	})
}

// defaultDesign 是没选中书时的只读视图:摆出命令行不传参数时的实际取值。
// 和编辑态一样进卡,不然这一页空态就是一堆裸文字。
func (a *app) defaultDesign() {
	formCard("默认排版", func() {
		ui.Text("先在「转换队列」里选中一本书。下面是不改任何排版参数时的默认值。").Style(mutedStyle)
		book, err := baseBook("")
		if err != nil {
			// 参数表是内置的,走到这里只可能是环境问题,把原因说出来而不藏起来。
			ui.Text("取不到命令行默认值:" + cleanError(err)).Style(mutedStyle)
			return
		}
		for _, line := range []ruleLine{
			{"封面 -cover", book.Cover + "(图片不存在就不用封面)"},
			{"orly 主题色 -cover-orly-color", textOr(book.CoverOrlyColor, "随机")},
			{"orly 图案 -cover-orly-idx", orlyIdxLabel(book.CoverOrlyIdx)},
			{"标题对齐 -align", book.Align},
			{"段落缩进 -indent", uintText(book.Indent)},
			{"段落间距 -bottom", book.Bottom},
			{"行高 -line-height", textOr(book.LineHeight, "不传,阅读器决定")},
			{"标题字号 -title-size", textOr(book.TitleSize, "不传,默认 1.8rem")},
		} {
			ui.Text(line.label).Style(labelStyle)
			ui.Text(line.value).Style(ruleStyle)
		}
	})
}

// designForm 是选中那本书的排版设置,按设计稿分三张卡:封面图 / 段落排版 /
// 自定义样式表。右列的预览卡不在这里,它有自己的容器。
func (a *app) designForm(it *queueItem) {
	formCard("封面图", func() {
		ui.Text("封面模式 -cover").Style(labelStyle)
		ui.Select(it.cover, covers)
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Button("选本地图片").OnClick(func() { a.pickCover(it) })
			ui.Button("改用默认").OnClick(func() { it.coverFile.Set("") })
			ui.Text(func() string {
				if path := it.coverFile.Get(); path != "" {
					return "已选:" + path
				}
				return "没用本地图片"
			}).Style(s.FontSize(shell.fontMini), s.TextColor(shell.textMuted))
		})
		ui.Text("orly 主题色 -cover-orly-color(1-16 或 #hex,留空随机)").Style(labelStyle)
		ui.TextInput(it.orlyColor)
		ui.Text("orly 图案 -cover-orly-idx").Style(labelStyle)
		ui.Select(it.orlyIdx, orlyIdxs())
	})

	formCard("段落排版", func() {
		ui.Text("标题对齐 -align").Style(labelStyle)
		ui.Select(it.align, aligns)
		ui.Text("段落缩进字数 -indent").Style(labelStyle)
		ui.Select(it.indent, indents())
		ui.Text("段落间距 -bottom(可写 em、px)").Style(labelStyle)
		ui.TextInput(it.bottom)
		ui.Text("行高 -line-height(留空用 1.5rem)").Style(labelStyle)
		ui.TextInput(it.lineHeight)
		ui.Text("标题字号 -title-size(单位 rem,留空用 1.8)").Style(labelStyle)
		ui.TextInput(it.titleSize)
	})

	formCard("自定义样式表", func() {
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Button("选 CSS 文件").OnClick(func() { a.pickCSS(it) })
			ui.Button("清除").OnClick(func() { it.cssFile.Set("") })
			ui.Text(func() string { return textOr(it.cssFile.Get(), "只用内置样式") }).
				Style(s.FontSize(shell.fontMicro), s.TextColor(shell.textMuted))
		})
		ui.Text("样式文件会被原样追加到默认样式之后,优先级高于命令行里的 -custom-css。").
			Style(s.FontSize(shell.fontMicro), s.LineHeight(1.6), s.TextColor(shell.textMuted))
	})
}

// coverPreview 只是个示意卡片:看书名作者在对齐方式下摆得顺不顺眼。
// 字号照设计稿 mini-cover:书名 text-xs 粗体、作者 text-[10px]。
// 真的 orly 封面要联网生成,这里不提前拉网络。
func (a *app) coverPreview(it *queueItem) {
	ui.Dynamic(func() {
		ui.Column().Style(coverCardStyle(it.align.Get())).Children(func() {
			ui.Text(func() string { return textOr(it.bookname.Get(), "书名") }).
				Style(s.FontSize(shell.fontXs), s.FontWeight(s.Bold), s.LineHeight(1.4))
			ui.Text(func() string { return textOr(it.author.Get(), "作者") }).
				Style(s.FontSize(shell.fontMini), s.Opacity(0.8))
			ui.Divider()
			ui.Text(func() string { return a.coverLine(it) }).
				Style(s.FontSize(shell.fontMini), s.Opacity(0.75))
		})
	})
}

// coverLine 说一句封面最终会用什么,免得选了 orly 却看见一张假卡片。
func (a *app) coverLine(it *queueItem) string {
	if path := it.coverFile.Get(); path != "" {
		return "封面:本地图片"
	}
	switch it.cover.Get() {
	case coverOrly:
		return "封面:转换时联网生成 orly 色卡"
	case coverNone:
		return "封面:不使用"
	default:
		return "封面:同目录 cover.png"
	}
}

// coverCardStyle 按对齐方式摆卡片。三行字的位置就是 -align 的效果。
func coverCardStyle(align string) s.Attr {
	x := s.Start
	switch align {
	case "center":
		x = s.Center
	case "right":
		x = s.End
	}
	return s.Of(s.Width(240), s.MaxHeight(320), s.Radius(10), s.BorderWidth(1),
		s.BorderColor(shell.border), s.Background(shell.panel),
		s.Padding(18, 16), s.Gap(shell.gap15), s.Justify(s.Center), s.Align(x))
}

// pickCover 选一张本地图片当封面。选了就以它为准,盖过下拉里的三种模式。
func (a *app) pickCover(it *queueItem) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:  mygo.FocusedWindow(),
		Title:   "选择封面图片",
		Filters: []mygo.FileFilter{{Name: "图片", Extensions: []string{"jpg", "jpeg", "png"}}},
	})
	if err != nil {
		// 取消是 (nil, nil) 走空列表分支;能拿到 err 就是真失败,留痕。(复验缺陷 4)
		a.noticeLog("打开封面图片选择框失败:" + err.Error())
		return
	}
	if len(paths) == 0 {
		return // 用户按了取消,没什么可报的
	}
	it.coverFile.Set(paths[0])
}

// pickCSS 选一个自定义样式文件。
func (a *app) pickCSS(it *queueItem) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:  mygo.FocusedWindow(),
		Title:   "选择 CSS 文件",
		Filters: []mygo.FileFilter{{Name: "CSS", Extensions: []string{"css"}}},
	})
	if err != nil {
		// 同 pickCover:真失败才留痕,取消保持安静。(复验缺陷 4)
		a.noticeLog("打开 CSS 文件选择框失败:" + err.Error())
		return
	}
	if len(paths) == 0 {
		return
	}
	it.cssFile.Set(paths[0])
}

// uintText 把 -indent 这种数字参数写成给人看的文字。
func uintText(n uint) string {
	return strconv.FormatUint(uint64(n), 10)
}
