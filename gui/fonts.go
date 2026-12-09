package main

import (
	"embed"
	"fmt"

	"github.com/egoist/mygo/ui"
)

// 界面字体用 Inter,等宽块用 JetBrains Mono,都只保留拉丁部分:
// 从 google/fonts 取可变字体原件(Inter[opsz,wght] 与 JetBrainsMono[wght]),
// 用 pyftsubset 裁到 ASCII + Latin-1 + 常用标点/箭头,字重轴原样保留。
// 中文不在子集里,由 DirectWrite 回退到系统的微软雅黑——这正是设计稿的观感。
// 两款字体都是 SIL OFL 1.1,许可原文就在 assets/fonts/ 各自的 OFL.txt。
//
//go:embed assets/fonts/*.ttf assets/fonts/*OFL.txt
var fontFS embed.FS

// registerFonts 把嵌入字体注册进应用,要在第一个窗口建起来之前调用。
// family 传空串:用字体自己的名字(Inter / JetBrains Mono)。
func registerFonts() error {
	for _, file := range []string{"Inter-Latin.ttf", "JetBrainsMono-Latin.ttf"} {
		data, err := fontFS.ReadFile("assets/fonts/" + file)
		if err != nil {
			return fmt.Errorf("读 %s: %w", file, err)
		}
		if err := ui.RegisterFont(data, ""); err != nil {
			return fmt.Errorf("注册 %s: %w", file, err)
		}
	}
	return nil
}
