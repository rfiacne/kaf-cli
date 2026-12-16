//go:build windows

package i18n

import (
	"errors"
	"fmt"
	"syscall"
)

var (
	user32                   = syscall.NewLazyDLL("user32.dll")
	procGetUserDefaultUILang = user32.NewProc("GetUserDefaultUILanguage")
)

// readUserUILCID 经 user32 读用户默认 UI 语言的 LCID。返回 0 视为失败。
// LazyProc.Call 在找不到导出函数时会直接 panic(实测受限环境里
// user32 被裁剪过就是这种死法),这里先用 Find 探一次,探不到就
// 报错误导 Detect 走「探测失败→中文」的兜底路。
func readUserUILCID() (lcid uint16, err error) {
	defer func() {
		if r := recover(); r != nil {
			lcid, err = 0, errors.New("GetUserDefaultUILanguage unavailable")
		}
	}()
	if err := procGetUserDefaultUILang.Find(); err != nil {
		return 0, err
	}
	// GetUserDefaultUILanguage 只返回 16 位 LCID,寄存器高位是垃圾。
	r, _, ferr := procGetUserDefaultUILang.Call()
	if r == 0 {
		var errno syscall.Errno
		if errors.As(ferr, &errno) && errno != 0 {
			return 0, errno
		}
		return 0, errors.New("GetUserDefaultUILanguage returned 0")
	}
	if r > 0xFFFF {
		return 0, fmt.Errorf("GetUserDefaultUILanguage returned out-of-range LCID %d", r)
	}
	return uint16(r), nil
}
