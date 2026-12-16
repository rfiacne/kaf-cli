package main

import (
	"strconv"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ystyle/kaf-cli/gui/internal/settings"
)

// designForm 是「排版」那三张卡(封面图 / 段落排版 / 自定义样式表)，
// 默认设置页与单本弹窗共用。原注释:按设计稿分三张卡:封面图 / 段落排版 /
// 自定义样式表。右列的预览卡不在这里,它有自己的容器。
func (a *app) designForm(it *queueItem) {
	formCard(T().CoverCard, func() {
		ui.Text(T().CoverMode).Style(labelStyle)
		ui.SelectNamed(it.cover, settings.Covers, optionName)
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Button(T().PickImage).OnClick(func() { a.pickCover(it) })
			ui.Button(T().UseDefault).OnClick(func() { it.coverFile.Set("") })
			ui.Text(func() string {
				if path := it.coverFile.Get(); path != "" {
					return T().ImagePicked + path
				}
				return T().NoLocalImage
			}).Style(s.FontSize(shell.fontMini), s.TextColor(shell.textMuted))
		})
		ui.Text(T().OrlyColor).Style(labelStyle)
		ui.TextInput(it.orlyColor)
		ui.Text(T().OrlyIdx).Style(labelStyle)
		ui.SelectNamed(it.orlyIdx, settings.OrlyIdxs(), optionName)
	})

	formCard(T().LayoutCard, func() {
		ui.Text(T().AlignLabel).Style(labelStyle)
		ui.Select(it.align, settings.Aligns)
		ui.Text(T().IndentLabel).Style(labelStyle)
		ui.Select(it.indent, settings.Indents())
		ui.Text(T().BottomLabel).Style(labelStyle)
		ui.TextInput(it.bottom)
		ui.Text(T().LineHeightText).Style(labelStyle)
		ui.TextInput(it.lineHeight)
		ui.Text(T().TitleSizeText).Style(labelStyle)
		ui.TextInput(it.titleSize)
	})

	formCard(T().CSSCard, func() {
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Button(T().PickCSS).OnClick(func() { a.pickCSS(it) })
			ui.Button(T().ClearCSS).OnClick(func() { it.cssFile.Set("") })
			ui.Text(func() string { return textOr(it.cssFile.Get(), T().CSSBuiltin) }).
				Style(s.FontSize(shell.fontMicro), s.TextColor(shell.textMuted))
		})
		ui.Text(T().CSSNote).
			Style(s.FontSize(shell.fontMicro), s.LineHeight(1.6), s.TextColor(shell.textMuted))
	})
}

// coverPreview 只是个示意卡片:看书名作者在对齐方式下摆得顺不顺眼。
// 字号照设计稿 mini-cover:书名 text-xs 粗体、作者 text-[10px]。
// 真的 orly 封面要联网生成,这里不提前拉网络。
func (a *app) coverPreview(it *queueItem) {
	ui.Dynamic(func() {
		ui.Column().Style(coverCardStyle(it.align.Get())).Children(func() {
			ui.Text(func() string { return textOr(it.bookname.Get(), T().Title) }).
				Style(s.FontSize(shell.fontXs), s.FontWeight(s.Bold), s.LineHeight(1.4))
			ui.Text(func() string { return textOr(it.author.Get(), T().Author) }).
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
		return T().CoverLocalLine
	}
	switch it.cover.Get() {
	case settings.CoverOrly:
		return T().CoverOrlyLine
	case settings.CoverNone:
		return T().CoverNoneLine
	default:
		return T().CoverAutoLine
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
		Title:   T().PickCoverTitle,
		Filters: []mygo.FileFilter{{Name: T().ImageFilter, Extensions: []string{"jpg", "jpeg", "png"}}},
	})
	if err != nil {
		// 取消是 (nil, nil) 走空列表分支;能拿到 err 就是真失败,留痕。(复验缺陷 4)
		a.noticeLog(T().PickCoverFailed + err.Error())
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
		Title:   T().PickCSSTitle,
		Filters: []mygo.FileFilter{{Name: "CSS", Extensions: []string{"css"}}},
	})
	if err != nil {
		// 同 pickCover:真失败才留痕,取消保持安静。(复验缺陷 4)
		a.noticeLog(T().PickCSSFailed + err.Error())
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
