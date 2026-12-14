//go:build windows

package main

import "syscall"

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	procSetForegroundWin = user32.NewProc("SetForegroundWindow")
	procShowWindow       = user32.NewProc("ShowWindow")
)

// swRestore 是 ShowWindow 的 SW_RESTORE:最小化的窗口先还原再提到前台,
// 否则 SetForegroundWindow 只会把任务栏按钮闪一下。
const swRestore = 9

// raiseWindow 把窗口提到前台。句柄来自 MyGo 的 Window.NativeHandle(HWND)。
//
// 调用方已经 Show + Focus 过,这里补的是 Windows 的防抢焦点规则挡下来的部分:
// 前台进程以外只能闪任务栏。失败不算错误——窗口至少已经显示出来了。
func raiseWindow(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	// 最小化时先还原;还原过的窗口再调一次无副作用。
	_, _, _ = procShowWindow.Call(hwnd, swRestore)
	_, _, _ = procSetForegroundWin.Call(hwnd)
}
