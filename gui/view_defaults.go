package main

// 「默认设置」页 + 单本的「规则与排版」弹窗（owner 2026-12-12 定的 D 方案，见 item 30）。
//
// 为什么要改成这样：章节正则与封面排版本来是**某本书的属性**，却被摆在左侧当
// 应用级页签，于是「不选一本书这页就空着」，改配置还得先点一本书。
// 现在分两处：
//   - 「默认设置」页改的是**新书继承的模板**（a.defaults），随时能改，不需要选书；
//   - 队列行上的「规则与排版」按钮弹出**这一本**的同一套表单（a.editFor）。
//
// 两处用的是同一批卡片函数（chapterForm / designForm），所以字段、校验、
// 试解析行为完全一致，不存在「默认页能改、单本页不能改」这种漂移。

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// viewDefaults 是第二页：默认值模板。
func (a *app) viewDefaults() {
	a.ensureDefaults()
	ui.Column().Style(panelStyle).Children(func() {
		ui.Text(T().NavDefaults).Style(sectionStyle)
		ui.Text(T().DefaultsHint).Style(mutedStyle)
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.GapY(8)).Children(func() {
				// 界面语言单独一张卡:它不是新书继承的模板,是应用级设置。
				// 存值 auto|zh|en 落盘到 uiLang 键(见 settings/uiprefs.go),
				// 生效与存盘的接线在 view.go 的 Effect。
				formCard(T().UILangCard, func() {
					ui.SelectNamed(a.uiLang, []string{"auto", "zh", "en"}, func(v string) string {
						switch v {
						case "zh":
							return "简体中文" // 语言自称,不随界面语言翻
						case "en":
							return "English"
						default:
							return T().UILangFollow
						}
					})
				})
				a.chapterForm(a.defaults, false, false)
				a.designForm(a.defaults)
			})
		})
	})
}

// rulesDialog 是「这本的规则与排版」右侧抽屉。
//
// 用 Overlay 而不是 Dialog：Dialog 的底板会把面板居中（backdropBase 的
// Align/Justify 在 baseStyle 里，盖过调用处的 Style，实测推不到右边），
// 而这里要的是贴着右缘的一条竖栏（owner 2026-12-12：弹窗改小一点/右侧抽屉）。
// Overlay 的内容用 Position Absolute 摆在窗口上，因此能精确靠右；它不挡
// 抽屉以外的指针，改规则时还能点左边的队列——比模态弹窗更适合「查一眼再改」。
//
// 分两个页签（规则 / 排版）：两块表单摞在一起时内容高过窗口两倍，滚动时
// 每滚一格都要重排整棵子树，手感就是 owner 说的「很卡」；一次只挂一半，
// 滚动与输入都轻。
func (a *app) rulesDialog() {
	ui.Show(a.editOpen, func() {
		it := a.editFor
		if it == nil {
			return
		}
		ui.Overlay(func() {
			// 遮罩：点抽屉以外的任何地方都关掉（owner 2026-12-14）。它铺满整窗，
			// 因此会吃掉那一击——这正是想要的行为，别让底层队列同时再选中一行。
			// 淡淡压暗一点，让「现在在抽屉里」这件事看得出来。
			// 只铺抽屉左边那块：满窗口铺会盖在抽屉上（遮罩比抽屉后画，压在顶层），
			// 连抽屉里面都点不动。
			ui.Box().Style(
				s.Position(s.Absolute), s.Top(0), s.Left(0), s.Bottom(0), s.Right(drawerW),
				s.Background(s.RGBA(0, 0, 0, 0.12)),
			).OnClick(func() { a.editOpen.Set(false) })
			ui.Column().Style(
				s.Position(s.Absolute), s.Top(0), s.Right(0), s.Width(drawerW),
				// 高度必须**明确成窗口高**：绝对定位的容器里 Fill 解成内容高，
				// 里面的 ScrollView 就拿到一个和内容一样高的视口——看不出可滚溢出，
				// 滚轮自然没反应（owner 说的「卡」）。
				// 高度直接问窗口要（a.win.Bounds()），不再用 Context.Size()：
				// 后者在首帧建树时还是 0，算出来的高度无效，抽屉就退回内容高。
				s.Height(a.windowHeight()-shell.barH),
				s.Background(shell.card), s.BorderWidth(1), s.BorderColor(shell.border),
				s.Padding(16), s.GapY(10),
			).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(shell.gap2)).Children(func() {
					icon("sliders-horizontal", 14)
					ui.Text(func() string { return textOr(it.bookname.Get(), it.path) }).
						Style(s.Of(s.FontSize(shell.fontXs), s.FontWeight(s.Bold), s.TextColor(shell.textStrong)))
					ui.Spacer()
					ui.Button(T().Close).Style(s.FontSize(shell.fontMicro)).OnClick(func() { a.editOpen.Set(false) })
				})
				ui.Text(T().DrawerHint).Style(mutedStyle)
				// 页签：一次只渲染一半表单。
				ui.Row().Style(s.Gap(4)).Children(func() {
					for i, label := range []string{T().RulesBtn, T().TabLayout} {
						idx := i
						on := func() bool { return a.editTab.Get() == idx }
						ui.Button(label).Style(s.Of(
							s.FontSize(shell.fontMicro),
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
						)).OnClick(func() { a.editTab.Set(idx) })
					}
				})
				ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
					ui.DynamicOn(a.editTab.Get, func(tab int) {
						ui.Column().Style(s.Width(s.Fill), s.GapY(8)).Children(func() {
							if tab == 0 {
								a.chapterForm(it, true, false)
								return
							}
							a.designForm(it)
						})
					})
				})
			})
		})
	})
}

// windowHeight 是窗口内容区的高度（DIP）。没开窗（单测）时给个稳妥的默认值，
// 抽屉在测试里也能被量到有界高度。
func (a *app) windowHeight() float32 {
	if a.win == nil {
		return 760
	}
	if h := float32(a.win.Bounds().Height); h > 200 {
		return h
	}
	return 760
}

// drawerW 是右侧抽屉的宽度。够放下一行完整正则输入框，又不至于把队列遮死。
const drawerW = 460

// openRules 打开某一本的规则与排版弹窗。队列行的按钮与右侧面板都调它。
func (a *app) openRules(it *queueItem) {
	if it == nil {
		return
	}
	a.editFor = it
	a.editOpen.Set(true)
}
