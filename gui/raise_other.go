//go:build !windows

package main

// raiseWindow 在非 Windows 平台什么都不做：macOS 与 Linux 的窗口管理器
// 自己决定焦点（MyGo 的 Show + Focus 已经够用），不需要再补一步。
func raiseWindow(uintptr) {}
