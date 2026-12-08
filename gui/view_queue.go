package main

import (
	"path/filepath"
	"strconv"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 面板样式:右侧元数据框与拖放区共用。
var (
	cardStyle = s.Of(s.Radius(8), s.BorderWidth(1), s.BorderColor(s.Hex("#e5e7eb")),
		s.Background(s.Hex("#fafafa")))
	labelStyle = s.Of(s.FontSize(12), s.TextColor(s.Hex("#6b7280")))
)

// viewQueue 是第一页:左边排队顺序,右边选中那本书的元数据。
// 入队即识别,规则与命令行的 kafcli.Check 完全一致。
func (a *app) viewQueue() {
	ui.Row().Style(s.Grow(1), s.Gap(16)).Children(func() {
		a.viewQueueList()
		a.viewQueueDetail()
	})
}

func (a *app) viewQueueList() {
	ui.Column().Style(s.Grow(1), s.GapY(10)).Children(func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.PrimaryButton("添加 TXT").OnClick(a.pickFiles)
			ui.Button("移除").OnClick(a.removeSelected)
			ui.Button("清空").OnClick(a.clear)
		})

		ui.Column().Style(s.Grow(1), s.PaddingY(18), s.Align(s.Center), cardStyle).
			Children(func() {
				ui.Text("把 .txt 拖进来,或点上面的「添加 TXT」").Style(s.FontSize(13))
				ui.Text(func() string {
					if a.count() == 0 {
						return "队列为空。书名按文件名识别,作者沿用默认值,都可以改。"
					}
					return "拖动行可以调整转换顺序。"
				}).Style(labelStyle)
			}).
			OnFileDrop(a.dropFiles)

		// 括号不能加:传方法本身,由列表在跟踪里调用,队列变了才会重画。
		ui.List(a.itemsValue, func(it queueItem) string { return it.path },
			func(it queueItem, _ ui.ListRow) { a.queueRow(it) }).
			Select(a.sel).
			RowHeight(54).
			Reorder(a.reorder).
			Style(s.Grow(1))

		ui.Text(func() string {
			return "队列 " + strconv.Itoa(a.count()) + " 本,就绪 " + strconv.Itoa(a.ready()) + " 本"
		}).Style(labelStyle)
	})
}

// queueRow 是队列里的一行:书名加一行状态。
func (a *app) queueRow(it queueItem) {
	ui.Row().Style(s.PaddingX(12), s.PaddingY(8), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.GapY(2)).Children(func() {
			ui.Text(func() string {
				return textOr(it.bookname.Get(), filepath.Base(it.path))
			}).Style(s.FontSize(14))
			ui.Text(func() string { return a.rowNotice(it) }).Style(labelStyle)
		})
	})
}

// rowNotice 是给队列行看的一句话:状态,外加识别失败的原因。
func (a *app) rowNotice(it queueItem) string {
	status := it.status.Get()
	notice := it.notice.Get()
	if notice != "" {
		return status + ":" + notice
	}
	return status + " · " + filepath.Base(it.path)
}

// viewQueueDetail 是右侧的元数据表单,只画选中的那本书。
func (a *app) viewQueueDetail() {
	ui.Column().Style(s.Width(300), s.GapY(4), s.PaddingX(14), s.PaddingY(12), cardStyle).
		Children(func() {
			// 表单跟着选中项整体重建。DynamicOn 只跟踪它的 key,
			// 字段各自绑自己的信号,所以改一个字段不会重画整页。
			ui.DynamicOn(a.selected, func(it *queueItem) {
				if it == nil {
					ui.Text("选中一本书后在这里改书名、作者与输出目录。").Style(s.FontSize(13))
					return
				}

				ui.Text("书名").Style(labelStyle)
				ui.TextInput(it.bookname)
				ui.Text("作者").Style(labelStyle)
				ui.TextInput(it.author)

				ui.Text("输出目录").Style(labelStyle)
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Text(func() string { return textOr(it.out.Get(), "(未识别)") }).
						Style(s.FontSize(12), s.TextColor(s.Hex("#374151")), s.Grow(1))
					ui.Button("选择").OnClick(func() { a.pickOutDir(it) })
				})

				ui.Text("语种").Style(labelStyle)
				ui.Select(it.lang, langs)
				ui.Text("文本编码").Style(labelStyle)
				ui.Select(it.encoding, encodings)

				ui.Text("输出格式").Style(labelStyle)
				ui.Row().Style(s.Gap(12)).Children(func() {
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
				}).Style(s.FontSize(12), s.TextColor(s.Hex("#b91c1c")))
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
		return // 用户按了取消,没什么可报的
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
	if err != nil || len(dirs) == 0 {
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
