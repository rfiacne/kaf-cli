package utils

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// LookKindlegen 返回 kindlegen 可执行文件的绝对路径,未安装时返回空字符串。
// 依次查找 PATH 和当前可执行文件所在目录(发布包会把 kindlegen 放在程序旁边)。
func LookKindlegen() string {
	command := "kindlegen"
	if runtime.GOOS == "windows" {
		command = "kindlegen.exe"
	}
	if kindlegen, err := exec.LookPath(command); err == nil {
		return kindlegen
	}
	currentDir, err := os.Executable()
	if err != nil {
		return ""
	}
	kindlegen := filepath.Join(filepath.Dir(currentDir), command)
	// 查找或 stat 出错一律当作"没装",由第三方库兼底生成 mobi。
	exist, err := IsExists(kindlegen)
	if err != nil || !exist {
		return ""
	}
	return kindlegen
}
