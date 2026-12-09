package main

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// 字体是嵌入资源:少了、坏了、主题没接上,都该在这里炸。
//
// 生效链路三站,每站都有锚点可查:注册 fonts.go:27 ui.RegisterFont →
// 生效名在 ui.FontFamilies() 里可解析(下面断言,排版器真认这两个名字);
// 应用 theme.go:116 t.Font = "Inter" → view.go:30 ctx.SetTheme(kafTheme())。
func TestFontsEmbedAndRegister(t *testing.T) {
	if err := registerFonts(); err != nil {
		t.Fatalf("注册字体失败: %v", err)
	}
	// 注册进了排版器可用名单,才算 family 进入生效路径;
	// 只测 embed 或只测主题字符串都拦不住「注册了但名字对不上」。
	families := ui.FontFamilies()
	names := make([]string, 0, len(families))
	for _, f := range families {
		names = append(names, f.Name)
	}
	for _, want := range []string{"Inter", "JetBrains Mono"} {
		if !slices.Contains(names, want) {
			t.Errorf("family %q 不在可解析名单里(共 %d 个),字体没生效", want, len(names))
		}
	}
	if got := kafTheme().Font; got != "Inter" {
		t.Errorf("主题界面字体是 %q,想要 Inter", got)
	}
}
