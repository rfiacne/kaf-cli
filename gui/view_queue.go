package main

import (
	"fmt"
	"path/filepath"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ystyle/kaf-cli/gui/internal/settings"
)

// 面板样式:右侧元数据框、拖放区与队列卡片行共用。
// 颜色全部取自 shell,不要再写散十六进制。
var (
	cardStyle = s.Of(s.Radius(shell.cardR), s.BorderWidth(1), s.BorderColor(shell.border),
		s.Background(shell.card))
	labelStyle = s.Of(s.FontSize(shell.fontMicro), s.TextColor(shell.textMuted))
)

// viewQueue 是第一页:左边排队顺序,右边选中那本书的元数据。
// 入队即识别,规则与命令行的 kafcli.Check 完全一致。
//
// Align(Stretch) 不是装饰:mygo 的 Row 子元素默认竖直居中,
// 不加它,左列会塌到内容自然高度再被居中——上方悬出大片空白,
// 列内的 Grow(1) 也分不到空间,列表视口被压成一行多(复验缺陷 1/3)。
func (a *app) viewQueue() {
	ui.Row().Style(s.Grow(1), s.Gap(16), s.Align(s.Stretch)).Children(func() {
		a.viewQueueList()
		a.viewQueueDetail()
	})
}

func (a *app) viewQueueList() {
	ui.Column().Style(s.Grow(1), s.GapY(10)).Children(func() {
		// 复验缺陷 3:设计稿在列顶是「待处理文件列表」标题 + 右侧「清空」,
		// 补上它,竖直节奏从这里起头,不留悬空带。
		ui.Row().Style(s.Gap(shell.gap2), s.Align(s.Center)).Children(func() {
			ui.Text(T().QueueTitle).Style(cardTitleStyle)
			ui.Spacer()
			ui.Button(T().ClearAll).Style(s.FontSize(shell.fontMicro)).OnClick(a.clear)
		})
		ui.Row().Style(s.Gap(shell.gap2)).Children(func() {
			// 带图标的加号按钮;文案跟着当前语言,测试按它点按钮(默认中文)。
			ui.PrimaryButton("").OnClick(a.pickFiles).
				Style(s.Direction(s.Horizontal), s.Gap(shell.gap15), s.Align(s.Center)).
				Children(func() {
					icon("file-plus", 12)
					ui.Text(T().AddTxt).Style(s.FontSize(shell.fontMicro))
				})
			ui.Button(T().Remove).Style(s.FontSize(shell.fontMicro)).OnClick(a.removeSelected)
		})

		// 复验缺陷 1:旧版这块带 Grow(1),和列表平分竖直空间,列表视口被压成
		// 一行多。它是全窗口唯一的 OnFileDrop 目标,非空时也不能收——收了就丢
		// 拖拽入队;按调度给的第二个选项:常驻但固定高、不 Grow。
		// 引导文案只在空队列时说,非空时换成紧凑拖放区的一行说明。
		// 稿子的拖放区是 p-3 + text-center 的内容居中;两块文字的竖直居中靠
		// Justify(Center)(主轴=竖直),Align(Center) 只管水平——只写 Align 时
		// 文字贴顶、上下留白不均,就是 owner 标红的第一个问题。
		ui.Column().Style(s.Width(s.Fill), s.Height(88), s.Align(s.Center), s.Justify(s.Center),
			cardStyle, s.BorderStyle(s.Dashed), s.BorderColor(shell.dashed), s.GapY(2)).
			Children(func() {
				ui.Text(func() string {
					if a.count() == 0 {
						return T().DropHintEmpty
					}
					return T().DropHintMore
				}).Style(s.FontSize(shell.fontMicro), s.TextColor(shell.textSoft))
				ui.Text(func() string {
					if a.count() == 0 {
						return T().EmptyQueueText
					}
					return T().ReorderHint
				}).Style(s.FontSize(shell.fontMini), s.TextColor(shell.textFaint))
			}).
			OnFileDrop(a.dropFiles)

		// 括号不能加:传方法本身,由列表在跟踪里调用,队列变了才会重画。
		// 行按设计稿摆平:列表容器无内边距,行自己 px-4 py-2.5(稿子队列行
		// w-full px-4 py-2.5),行间 divide-y divide-slate-100 的 1px 细线;
		// 卡片化描边(灰边、选中蓝边)是扩展画法,owner 嫌廉价,改回稿子:
		// 无描边、选中整行浅蓝底 bg-blue-50/90、悬停 bg-slate-50。
		// 选中色用 SelectionColor 换掉 mygo 默认的「焦点时整行涂蓝」。
		// FocusRing(false) 放在链尾:它来自内嵌的 Element,返回的是 Element
		// 不是 *ListElement,后面接不了列表专有方法。点行后列表拿到键盘
		// 焦点,mygo 会沿整个列表视口画一圈 4px 浅蓝主题环(实测
		// x=225..838,比虚线框还外扩 3px,截图里就是一道蓝框)。设计稿
		// #queue-list(kaf_cli.html:151)没有任何焦点样式,稿内可聚焦控件
		// 一律 focus:outline-none(159/163 行)——作者就不要描边。这里只
		// 关环,不禁用可聚焦性,键盘导航不受影响。
		ui.List(a.itemsValue, func(it queueItem) string { return it.path },
			func(it queueItem, _ ui.ListRow) { a.queueRow(it) }).
			Select(a.sel).
			RowHeight(64).
			Reorder(a.reorder).
			SelectionColor(shell.selRow).
			RowStyle(s.Of(s.Width(s.Fill), s.Radius(0), s.Padding(10, 16), s.Justify(s.Center),
				s.BorderWidth(s.Pad(0, 0, 1, 0)), s.BorderColor(shell.divide),
				s.Hover(s.Background(shell.rail)))).
			Style(s.Grow(1)).
			FocusRing(false)

		ui.Text(func() string {
			return fmt.Sprintf(T().QueueCountFmt, a.count(), a.ready())
		}).Style(labelStyle)
	})
}

// queueRow 是队列里的一行:上行书名与状态 pill,下行小字说明,
// 底下一条只跟着这一本进度的细进度条,行尾带只删这一本的入口。
// 行的底色/悬停/选中/行间细线由列表的 RowStyle 统一给(见 viewQueueList),
// 这里只管行内内容:稿子的队列行是无描边的平铺行,卡片化是旧版扩展画法。
func (a *app) queueRow(it queueItem) {
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Gap(5)).
		// 双击**整行**都开抽屉（owner 2026-12-14：只双击书名时，点在行的空白处
		// 没反应，看起来就像「双击打不开/卡住」）。单次点击仍然只是选中这一行：
		// 选中由列表自己处理，这里只认鼠标按下的第二下。
		OnPointer(func(e ui.PointerEvent) {
			if e.Kind == ui.PointerPress && e.Clicks == 2 {
				a.openRules(a.itemAt(it.path))
			}
		}).
		Children(func() {
			ui.Row().Style(s.Gap(shell.gap2), s.Align(s.Center)).Children(func() {
				ui.Column().Style(s.Grow(1), s.GapY(2)).Children(func() {
					// 双击书名也开抽屉（owner 2026-12-12）：书是这条行的主语，
					// 双击它比去摸右侧那个小按钮顺手。单次点击仍然只是选中这一行。
					ui.Text(func() string {
						return textOr(it.bookname.Get(), filepath.Base(it.path))
					}).Style(s.FontSize(shell.fontXs), s.TextColor(shell.textStrong)).
						OnPointer(func(e ui.PointerEvent) {
							if e.Kind == ui.PointerPress && e.Clicks == 2 {
								a.openRules(a.itemAt(it.path))
							}
						})
					ui.Text(func() string { return a.rowNotice(it) }).Style(s.FontSize(shell.fontMini), s.TextColor(shell.textMuted))
				})
				// 状态 pill 跟着状态换色,是「这本到哪了」最直接的可见入口。
				// 展示词走 statusLabel 翻成当前语言,状态码本身不变。
				ui.Text(func() string { return statusLabel(it.status.Get()) }).Style(pillStyle(it.status))
				// 规则与排版是这本的属性：行上直接开弹窗，不必先选中再切页。
				// 用带文字的次级小按钮而不是纯图标：图标按钮在无头测试里没有可点
				// 的名字，用户也得猜；「规则」两个字足够短，不挤行。
				// 行渲染拿的是副本，弹窗要改的是队列里真正那一项，否则「试解析」
				// 写回的编号对不上（见 state.go 的 parseToken）。
				ui.Button(T().RulesBtn).
					Style(s.FontSize(shell.fontMini)).
					OnClick(func() { a.openRules(a.itemAt(it.path)) })
				// 复验缺陷 2:设计稿行尾只有一个小小的 ✕。换成图标按钮,
				// 无障碍名跟着当前语言,测试也按它点(默认中文);文字按钮会把行尾挤到裁切。
				ui.Button("").
					Style(s.Width(30), s.Height(28), s.Padding(0), s.Align(s.Center), s.Justify(s.Center), s.TextColor(shell.textMuted)).
					Label(T().RemoveOne).
					OnClick(func() { a.removeAt(a.find(it.path)) }).
					Children(func() { icon("x", 14) })
			})
			ui.ProgressBar(it.progress).Style(s.Height(3), s.Width(s.Fill),
				s.Background(shell.waitBg),
				s.TextColor(func() s.Color {
					if it.status.Get() == statusDone {
						return shell.okFg // 完成:绿;在转:蓝
					}
					return shell.accent
				}))
		})
}

// rowNotice 是队列行上的那行小字:有失败原因就写原因,否则写原文件名。
// 状态不再写在它里——右边的 pill 负责状态,两处都写就成了重复。
func (a *app) rowNotice(it queueItem) string {
	if notice := it.notice.Get(); notice != "" {
		return notice
	}
	return filepath.Base(it.path)
}

// viewQueueDetail 是右侧的元数据表单,只画选中的那本书。
func (a *app) viewQueueDetail() {
	ui.Column().Style(s.Width(300), s.GapY(4), s.PaddingX(14), s.PaddingY(12), cardStyle).
		Children(func() {
			// 表单跟着选中项整体重建。DynamicOn 只跟踪它的 key,
			// 字段各自绑自己的信号,所以改一个字段不会重画整页。
			ui.DynamicOn(a.selected, func(it *queueItem) {
				if it == nil {
					// 空态说明按稿子的空态样式摆:居中、弱化色(text-slate-400)。
					// 之前它顶在卡片左上角、下面整片空白,owner 标红要居中。
					ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center)).
						Children(func() {
							ui.Text(T().DetailEmpty).
								Style(s.FontSize(shell.fontXs), s.TextColor(shell.textFaint))
						})
					return
				}

				ui.Text(T().Title).Style(labelStyle)
				ui.TextInput(it.bookname)
				ui.Text(T().Author).Style(labelStyle)
				ui.TextInput(it.author)
				// 自动识别的结果随时可手改;这个按钮用与入队探测同一套识别逻辑重跑一遍。
				// 控件等级按稿子的次级小按钮(同「清空」「复制 CLI」那一档:11px、细边框、
				// 右对齐),不整宽压在字段与「输出目录」之间冒充主操作(owner 复核意见)。
				ui.Row().Style(s.Gap(shell.gap2), s.Align(s.Center)).Children(func() {
					ui.Spacer()
					ui.Button(T().Redetect).Style(s.FontSize(shell.fontMicro)).OnClick(func() { a.redetectFromContent(it) })
				})

				ui.Text(T().OutDir).Style(labelStyle)
				ui.Row().Style(s.Gap(shell.gap2), s.Align(s.Center)).Children(func() {
					ui.Text(func() string { return textOr(it.out.Get(), T().OutUnset) }).
						Style(s.FontSize(shell.fontXs), s.TextColor(shell.textSoft), s.Grow(1))
					ui.Button(T().Choose).OnClick(func() { a.pickOutDir(it) })
				})

				ui.Text(T().LangField).Style(labelStyle)
				// 存值(auto/zh-Hans/…)参与命令行参数与持久化,不能翻;
				// 只把展示名翻成当前语言(见 optionName)。
				ui.SelectNamed(it.lang, settings.Langs, optionName)
				ui.Text(T().EncField).Style(labelStyle)
				ui.SelectNamed(it.encoding, settings.Encodings, optionName)

				ui.Text(T().FormatField).Style(labelStyle)
				ui.Row().Style(s.Gap(shell.gap3)).Children(func() {
					ui.Checkbox(it.epub, "epub")
					ui.Checkbox(it.azw3, "azw3")
					ui.Checkbox(it.mobi, "mobi")
				})

				ui.Text(func() string {
					notice := it.notice.Get()
					label := statusLabel(it.status.Get())
					if notice == "" {
						return T().StatusPrefix + label
					}
					return T().StatusPrefix + label + " — " + notice
				}).Style(s.FontSize(shell.fontMicro), s.TextColor(shell.dangerFg))
			})
		})
}

// pickFiles 打开系统文件选择框。它自己会弹模态循环,所以直接在点击里调用。
func (a *app) pickFiles() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:   mygo.FocusedWindow(),
		Title:    T().PickTxtTitle,
		Multiple: true,
		Filters:  []mygo.FileFilter{{Name: T().TxtFilter, Extensions: []string{"txt"}}},
	})
	if err != nil {
		// 取消是 (nil, nil) 走到下面拿到空列表;能拿到 err 就是真失败,留痕。
		a.noticeLog(T().PickFilesFailed + err.Error())
		return
	}
	a.enqueuePicked(paths)
}

// dropFiles 接收从资源管理器拖进来的文件,夹在里面的非 txt 会被滤掉。
func (a *app) dropFiles(paths []string) {
	a.enqueue(paths)
}

// pickOutDir 为选中这本书换输出目录。
func (a *app) pickOutDir(it *queueItem) {
	dirs, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:      mygo.FocusedWindow(),
		Title:       T().PickOutTitle,
		Directory:   true,
		DefaultPath: it.out.Get(),
	})
	if err != nil {
		// 取消是 (nil, nil),空手回来不必声张;能拿到 err 就是真失败,留痕。(复验缺陷 4)
		a.noticeLog(T().PickOutFailed + err.Error())
		return
	}
	if len(dirs) == 0 {
		return
	}
	it.out.Set(dirs[0])
}

// textOr 在文字为空时给个占位,免得界面出现看不见的空行。
func textOr(text, fallback string) string {
	if text == "" {
		return fallback
	}
	return text
}
