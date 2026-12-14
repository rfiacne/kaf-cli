package main

// 托盘图标与「转换完成」系统通知（owner 选定的 MyGo beta.11 第 3 项）。
//
// 为什么需要：批量转换常要几分钟到几十分钟，用户会把窗口最小化去干别的，
// 完成时如果只在界面里弹 toast，等于没说。这里做两件事：
//   - 托盘图标：左键＝显示/隐藏主窗口，右键菜单给「显示主窗口 / 退出」；
//   - 系统通知：整队跑完时发一条，点它把主窗口拉回前台。
//
// 通知与托盘都只在真正跑起来的应用里创建（mygo 的这些模块需要 app 起来），
// 单元测试里由 installTray / notifyFinished 两个变量替换掉。

import (
	"bytes"
	"image"
	"image/png"
	"log"
	"os"
	"strconv"

	"github.com/egoist/mygo"
)

// trayIconSize 是托盘图标边长。Windows 任务栏按 16px 逻辑尺寸显示，
// 高 DPI 下要 32px；给 32×32 在两种缩放下都不糊。
const trayIconSize = 32

// noTrayEnv 设上任何非空值就不建托盘图标，只给自动化取证用（见 installTray）。
const noTrayEnv = "KAF_NO_TRAY"

// trayIconPNG 把内嵌的 1024×1024 徽标缩成 32×32 的托盘图标。
//
// 只做最近邻缩放：托盘图标 16 个像素宽，插值的好处看不出来，不值得为它引入
// 图像缩放依赖；源图是大色块 + 白线，最近邻也不会出现脏边。
func trayIconPNG() []byte {
	src, err := png.Decode(bytes.NewReader(appIconPNG))
	if err != nil {
		// 图标是编译进包里的资源，解不开是编程错误；返回 nil 让托盘退回系统
		// 默认图标，比整个应用起不来强。
		log.Printf("托盘图标解码失败:%v", err)
		return nil
	}
	b := src.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, trayIconSize, trayIconSize))
	for y := 0; y < trayIconSize; y++ {
		for x := 0; x < trayIconSize; x++ {
			sx := b.Min.X + x*b.Dx()/trayIconSize
			sy := b.Min.Y + y*b.Dy()/trayIconSize
			dst.Set(x, y, src.At(sx, sy))
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, dst); err != nil {
		log.Printf("托盘图标编码失败:%v", err)
		return nil
	}
	return out.Bytes()
}

// installTray 建托盘图标。失败只记日志：没有托盘，应用照常能用，
// 完成通知也照常发。
//
// 左键点图标＝切换主窗口：与 macOS 菜单栏应用的习惯一致，Windows 上也顺手。
// 右键菜单给「显示主窗口」「退出」两项——窗口最小化后没有别的入口能叫回它。
func (a *app) installTray(w *mygo.Window) {
	// 自动化取证时关掉托盘：脚本把窗口挪到屏幕外(-32000,-32000)截图，
	// 托盘图标却还在 owner 眼前，点它出来的是一扇看不见的窗（真事，2026-12-12）。
	if os.Getenv(noTrayEnv) != "" {
		return
	}
	tray, err := mygo.NewTray(mygo.TrayOptions{
		ID:      "kaf-cli",
		Icon:    trayIconPNG(),
		ToolTip: "kaf-cli — TXT → EPUB / AZW3 / MOBI",
		Menu: mygo.NewMenu([]*mygo.MenuItem{
			{Label: "显示主窗口", Click: func(*mygo.MenuItem, *mygo.Window) { a.showWindow() }},
			mygo.Separator(),
			{Label: "退出", Click: func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() }},
		}),
	})
	if err != nil {
		log.Printf("建托盘图标失败:%v", err)
		return
	}
	tray.OnClick(func() {
		if w.IsVisible() && w.IsFocused() {
			w.Hide()
			return
		}
		a.showWindow()
	})
	a.tray = tray
}

// showWindow 把主窗口叫回前台并聚焦。通知点击、托盘点击都走这里。
//
// 光 Show + Focus 不够：Windows 不允许后台进程抢焦点，那是防弹窗滥用的规则。
// 句柄来自 MyGo beta.11 的 Window.NativeHandle（HWND），这里先 Show/Focus，
// 再让系统把窗口提到前台；被系统拒绝时窗口至少已经显示出来。
func (a *app) showWindow() {
	w := a.win
	if w == nil {
		return
	}
	w.Show()
	w.Focus()
	if a.hwnd != 0 {
		raiseWindow(a.hwnd)
	}
}

// finishNotification 是「整队转换完成」的系统通知。
//
// 只有窗口不在前台时才发：用户正盯着界面看的时候，界面里那条带按钮的 toast
// 已经够了，再来一条系统通知是噪音。这个判断放在 notifyFinished 的调用方
// （finishToast 里），这里只负责内容与点击行为。
func (a *app) finishNotification(ok, failed int, target finishTarget) *mygo.Notification {
	title, body := finishNoteText(ok, failed, target.dir)
	note := mygo.NewNotification(mygo.NotificationOptions{
		// 固定 ID：下一次转换的通知盖掉上一次，不在通知中心里堆一串。
		ID:    "convert-finished",
		Title: title,
		Body:  body,
	})
	note.OnClick(func() {
		a.showWindow()
		if target.reveal != "" {
			if err := revealPath(target.reveal); err != nil {
				a.noticeLog("打不开 " + target.dir + "：" + cleanError(err))
			}
		}
	})
	return note
}

// notifyFinished 发完成通知。做成变量是为了单测能换掉：headless tester 里
// 没有真正起来的应用，mygo 的通知模块会拒绝工作。
var notifyFinished = func(a *app, ok, failed int, target finishTarget) {
	if a.win == nil {
		return // 没开窗（单测）：界面 toast 也不需要，直接不通知
	}
	if !shouldNotifyFinish(a.win.IsMinimized(), a.win.IsVisible(), a.win.IsFocused()) {
		return
	}
	note := a.finishNotification(ok, failed, target)
	if err := note.Show(); err != nil {
		// 系统通知被关掉（专注助手、权限）不该打扰转换本身。
		a.noticeLog("系统通知没发出去：" + cleanError(err))
	}
}

// finishNoteText 是完成通知的标题与正文，纯函数，单测直接喂数字。
func finishNoteText(ok, failed int, dir string) (title, body string) {
	title = "转换完成：成功 " + strconv.Itoa(ok) + " 本"
	switch {
	case failed > 0:
		body = "失败 " + strconv.Itoa(failed) + " 本，原因见「CLI 与日志」"
	case dir != "":
		body = "输出目录：" + dir
	}
	return title, body
}

// shouldNotifyFinish 决定「整队跑完」时要不要再发一条系统通知。
//
// 只有用户看不到界面时才发：窗口最小化、隐藏、或者根本不在前台。
// IsFocused 单用不可靠——实测窗口被 SW_MINIMIZE 最小化后它仍报 true，
// 所以最小化单独判一次；IsVisible 收起窗口（Hide）时为假。
func shouldNotifyFinish(minimized, visible, focused bool) bool {
	return minimized || !visible || !focused
}
