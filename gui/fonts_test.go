package main

import (
	"testing"
)

// 字体是嵌入资源:少了、坏了、主题没接上,都该在这里炸。
func TestFontsEmbedAndRegister(t *testing.T) {
	if err := registerFonts(); err != nil {
		t.Fatalf("注册字体失败: %v", err)
	}
	if got := kafTheme().Font; got != "Inter" {
		t.Errorf("主题界面字体是 %q,想要 Inter", got)
	}
}
