package main

import (
	"context"
	"testing"
	"time"
)

// 表单页卡片化(设计稿的 form card):每类设置一张卡,卡有题头。
// 控件本来就在(view_chapters.go 的四格正则、两个勾选),缺的是容器与题头。

// 选中一本书后,正则页应按「正则规则 / 章节排版与附加 / 试解析」三张卡摆开。
func TestChaptersFormCards(t *testing.T) {
	a, tt := newWindowedApp(t)
	a.addPaths(context.Background(), []string{writeTXT(t, "一本.txt")})
	a.sel.Set(a.items[0].path)
	if err := tt.Click("章节与正则"); err != nil {
		t.Fatalf("click 章节与正则: %v", err)
	}
	for _, want := range []string{"正则规则", "章节排版与附加", "试解析"} {
		if !waitText(tt, want, 2*time.Second) {
			t.Errorf("正则页缺卡片题头 %q,可见文案 %q", want, tt.Texts())
		}
	}
}

// 没选中书时的只读默认值也该在卡里,别裸摆一堆文字。
func TestChaptersDefaultCard(t *testing.T) {
	_, tt := newWindowedApp(t)
	if err := tt.Click("章节与正则"); err != nil {
		t.Fatalf("click 章节与正则: %v", err)
	}
	if !waitText(tt, "默认规则", 2*time.Second) {
		t.Errorf("空态没有「默认规则」卡片,可见文案 %q", tt.Texts())
	}
}

// 选中一本书后,排版页应按「封面 / 排版 / 自定义样式」三张卡摆开。
func TestDesignFormCards(t *testing.T) {
	a, tt := newWindowedApp(t)
	a.addPaths(context.Background(), []string{writeTXT(t, "一本.txt")})
	a.sel.Set(a.items[0].path)
	if err := tt.Click("封面与排版"); err != nil {
		t.Fatalf("click 封面与排版: %v", err)
	}
	for _, want := range []string{"封面图", "段落排版", "自定义样式表"} {
		if !waitText(tt, want, 2*time.Second) {
			t.Errorf("排版页缺卡片题头 %q,可见文案 %q", want, tt.Texts())
		}
	}
}

// 排版页没选中书时的默认值同样进卡。
func TestDesignDefaultCard(t *testing.T) {
	_, tt := newWindowedApp(t)
	if err := tt.Click("封面与排版"); err != nil {
		t.Fatalf("click 封面与排版: %v", err)
	}
	if !waitText(tt, "默认排版", 2*time.Second) {
		t.Errorf("空态没有「默认排版」卡片,可见文案 %q", tt.Texts())
	}
}

// CLI 页按设计稿分两张卡,命令预览要能一键复制。
func TestConsoleCards(t *testing.T) {
	_, tt := newWindowedApp(t)
	if err := tt.Click("CLI 与日志"); err != nil {
		t.Fatalf("click CLI 与日志: %v", err)
	}
	for _, want := range []string{"命令预览", "复制 CLI"} {
		if !waitText(tt, want, 2*time.Second) {
			t.Errorf("CLI 页缺 %q,可见文案 %q", want, tt.Texts())
		}
	}
}
