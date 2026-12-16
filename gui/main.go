// Command kaf-gui 是 kaf-cli 的桌面端:选 TXT、调解析与排版参数、
// 转成 epub / azw3 / mobi,并看到与命令行一致的日志。
//
// 界面由 MyGo 直接绘制(不是 WebView),转换在本进程内调 kafcli 库完成,
// 所以参数、日志、进度与 CLI 走的是同一份代码。
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/ystyle/kaf-cli/gui/internal/settings"
)

func main() {
	// 字体先注册:窗口一建树排版就要用,晚了第一批文字会缺字。
	if err := registerFonts(); err != nil {
		log.Fatalf("内置字体加载失败:%v", err)
	}
	a := newApp()
	// 排版、格式、输出目录这些设置存到系统偏好目录里的 preferences.json;窗口
	// 的位置与大小由下面那个 StateKey 存在同一个目录的 window-state.json。
	a.store = pluginStore{}
	// 关窗、退出、关机前把手上的设置记一笔:「改了参数但没转换就关掉」也算数。
	// 选 OnBeforeQuit 的 Reason 是它不靠「关最后一个窗口会退出」这个默认行为。
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { a.rememberPrefs() })
	mygo.App.WhenReady(func() {
		// 界面语言在搭窗之前定下来:建树时读到的就是当前语言的文案表。
		// store 已在上面接好,LoadUILang 读不到就当 auto(旧 prefs.json 兼容)。
		code := settings.LoadUILang(a.store)
		a.uiLang.Set(code)
		applyLangCode(code, a)
		w := mygo.NewWindow(mygo.WindowOptions{
			Title:     "kaf-cli",
			Width:     1180,
			Height:    760,
			MinWidth:  900,
			MinHeight: 600,
			// 窗口位置与大小存在系统偏好里,下次打开回到原处。
			StateKey: "main",
			Content:  ui.View(a.view),
		})
		// 标题栏与任务栏用设计稿那枚徽标(和侧栏左上角同一枚)。打包后的 exe
		// 已经由 mygo build 嵌了同一张图的 ico,这里再显式设一次是为了开发模式:
		// 裸 go run 的 exe 没嵌资源,不设就落在 Windows 的通用图标上。
		if err := w.SetIcon(appIconPNG); err != nil {
			log.Printf("设窗口图标失败:%v", err)
		}
		// 窗口句柄存下来:通知点击要把窗口提到前台(见 tray.go 与 raise_windows.go)。
		a.win = w
		a.hwnd = w.NativeHandle()
		// 托盘图标:左键切窗口、右键给显示/退出(见 tray.go)。
		a.installTray(w)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
