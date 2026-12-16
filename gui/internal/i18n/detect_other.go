//go:build !windows

package i18n

import "errors"

// readUserUILCID 在非 Windows 平台不探测,Detect 按约定回退中文。
func readUserUILCID() (uint16, error) {
	return 0, errors.New("ui language detection unsupported on this platform")
}
