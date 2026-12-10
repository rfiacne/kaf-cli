package main

import (
	"path/filepath"
	"strconv"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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
			ui.Text("待处理文件列表").Style(cardTitleStyle)
			ui.Spacer()
			ui.Button("清空").Style(s.FontSize(shell.fontMicro)).OnClick(a.clear)
		})
		ui.Row().Style(s.Gap(shell.gap2)).Children(func() {
			// 带图标的加号按钮;文案不变,测试按它点按钮。
			ui.PrimaryButton("").OnClick(a.pickFiles).
				Style(s.Direction(s.Horizontal), s.Gap(shell.gap15), s.Align(s.Center)).
				Children(func() {
					icon("file-plus", 12)
					ui.Text("添加 TXT").Style(s.FontSize(shell.fontMicro))
				})
			ui.Button("移除").Style(s.FontSize(shell.fontMicro)).OnClick(a.removeSelected)
		})

		// 复验缺陷 1:旧版这块带 Grow(1),和列表平分竖直空间,列表视口被压成
		// 一行多。它是全窗口唯一的 OnFileDrop 目标,非空时也不能收——收了就丢
		// 拖拽入队;按调度给的第二个选项:常驻但固定高、不 Grow。
		// 引导文案只在空队列时说,非空时换成紧凑拖放区的一行说明。
		ui.Column().Style(s.Width(s.Fill), s.Height(88), s.Align(s.Center), cardStyle,
			s.BorderStyle(s.Dashed), s.BorderColor(shell.dashed), s.GapY(2)).
			Children(func() {
				ui.Text(func() string {
					if a.count() == 0 {
						return "把 .txt 拖进来,或点上面的「添加 TXT」"
					}
					return "拖到这里继续添加"
				}).Style(s.FontSize(shell.fontMicro))
				ui.Text(func() string {
					if a.count() == 0 {
						return "队列为空。书名按文件名识别,作者沿用默认值,都可以改。"
					}
					return "拖动行可以调整转换顺序。"
				}).Style(s.FontSize(shell.fontMini), s.TextColor(shell.textMuted))
			}).
			OnFileDrop(a.dropFiles)

		// 括号不能加:传方法本身,由列表在跟踪里调用,队列变了才会重画。
		ui.List(a.itemsValue, func(it queueItem) string { return it.path },
			func(it queueItem, _ ui.ListRow) { a.queueRow(it) }).
			Select(a.sel).
			RowHeight(64).
			Reorder(a.reorder).
			Style(s.Grow(1))

		ui.Text(func() string {
			return "队列 " + strconv.Itoa(a.count()) + " 本,就绪 " + strconv.Itoa(a.ready()) + " 本"
		}).Style(labelStyle)
	})
}

// queueRow 是队列里的一行:设计稿那种卡片行——上行书名与状态 pill,
// 下行小字说明,底下一条只跟着这一本进度的细进度条,行尾带只删这一本的入口。
func (a *app) queueRow(it queueItem) {
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MarginY(3), s.Radius(shell.cardR),
		s.BorderWidth(1), s.BorderColor(shell.border), s.Background(shell.card),
		s.Padding(12, 8), s.Gap(5)).
		Children(func() {
			ui.Row().Style(s.Gap(shell.gap2), s.Align(s.Center)).Children(func() {
				ui.Column().Style(s.Grow(1), s.GapY(2)).Children(func() {
					ui.Text(func() string {
						return textOr(it.bookname.Get(), filepath.Base(it.path))
					}).Style(s.FontSize(shell.fontXs), s.TextColor(shell.textStrong))
					ui.Text(func() string { return a.rowNotice(it) }).Style(s.FontSize(shell.fontMini), s.TextColor(shell.textMuted))
				})
				// 状态 pill 跟着状态换色,是「这本到哪了」最直接的可见入口。
				ui.Text(func() string { return it.status.Get() }).Style(pillStyle(it.status))
				// 复验缺陷 2:设计稿行尾只有一个小小的 ✕。换成图标按钮,
				// 无障碍名仍是「移除这本」,测试也按它点;文字按钮会把行尾挤到裁切。
				ui.Button("").
					Style(s.Width(30), s.Height(28), s.Padding(0), s.Align(s.Center), s.Justify(s.Center), s.TextColor(shell.textMuted)).
					Label("移除这本").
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
					ui.Text("选中一本书后在这里改书名、作者与输出目录。").Style(s.FontSize(shell.fontXs))
					return
				}

				ui.Text("书名").Style(labelStyle)
				ui.TextInput(it.bookname)
				ui.Text("作者").Style(labelStyle)
				ui.TextInput(it.author)

				ui.Text("输出目录").Style(labelStyle)
				ui.Row().Style(s.Gap(shell.gap2), s.Align(s.Center)).Children(func() {
					ui.Text(func() string { return textOr(it.out.Get(), "(未识别)") }).
						Style(s.FontSize(shell.fontXs), s.TextColor(shell.textSoft), s.Grow(1))
					ui.Button("选择").OnClick(func() { a.pickOutDir(it) })
				})

				ui.Text("语种").Style(labelStyle)
				ui.Select(it.lang, langs)
				ui.Text("文本编码").Style(labelStyle)
				ui.Select(it.encoding, encodings)

				ui.Text("输出格式").Style(labelStyle)
				ui.Row().Style(s.Gap(shell.gap3)).Children(func() {
					ui.Checkbox(it.epub, "epub")
					ui.Checkbox(it.azw3, "azw3")
					ui.Checkbox(it.mobi, "mobi")
				})

				ui.Text(func() string {
					notice := it.notice.Get()
					if notice == "" {
						return "状态:" + it.status.Get()
					}
					return "状态:" + it.status.Get() + " — " + notice
				}).Style(s.FontSize(shell.fontMicro), s.TextColor(shell.dangerFg))
			})
		})
}

// pickFiles 打开系统文件选择框。它自己会弹模态循环,所以直接在点击里调用。
func (a *app) pickFiles() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:   mygo.FocusedWindow(),
		Title:    "选择 TXT 文件",
		Multiple: true,
		Filters:  []mygo.FileFilter{{Name: "TXT 小说", Extensions: []string{"txt"}}},
	})
	if err != nil {
		// 取消是 (nil, nil) 走到下面拿到空列表;能拿到 err 就是真失败,留痕。
		a.noticeLog("打开文件选择框失败:" + err.Error())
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
		Title:       "选择输出目录",
		Directory:   true,
		DefaultPath: it.out.Get(),
	})
	if err != nil {
		// 取消是 (nil, nil),空手回来不必声张;能拿到 err 就是真失败,留痕。(复验缺陷 4)
		a.noticeLog("打开输出目录选择框失败:" + err.Error())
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
