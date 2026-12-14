package main

import (
	"context"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 表单页卡片化(设计稿的 form card):每类设置一张卡,卡有题头。
// 控件本来就在(view_chapters.go 的四格正则、两个勾选),缺的是容器与题头。

// 「默认设置」页把规则三卡与排版三卡摞在一起——默认值只有这一处可改，
// 不需要先选中一本书（owner 2026-12-12 的 D 方案，见 item 30）。
func TestDefaultsPageHasAllCards(t *testing.T) {
	_, tt := newWindowedApp(t)
	if err := tt.Click("默认设置"); err != nil {
		t.Fatalf("click 默认设置: %v", err)
	}
	// 默认设置页没有「试解析」——那要读某本书的 txt，见 chapterForm 的 withParse。
	for _, want := range []string{"正则规则", "章节排版与附加",
		"封面图", "段落排版", "自定义样式表"} {
		if !waitText(tt, want, 2*time.Second) {
			t.Errorf("默认设置页缺卡片题头 %q,可见文案 %q", want, tt.Texts())
		}
	}
}

// 抽屉外面随便点一下空白就关（owner 2026-12-14）。
func TestClickOutsideClosesDrawer(t *testing.T) {
	a, tt := newWindowedApp(t)
	a.addPaths(context.Background(), []string{writeTXT(t, "遮罩书.txt")})
	openRules(t, a, tt, a.items[0].path)
	if !a.editOpen.Get() {
		t.Fatal("抽屉没打开")
	}
	// 队列区域左侧（抽屉在右边 460px 内），属于「边上空白」。
	tt.ClickAt(ui.Point{X: 300, Y: 420})
	tt.Advance(200 * time.Millisecond)
	if a.editOpen.Get() {
		t.Errorf("点抽屉外的空白没关掉抽屉,可见文案 %q", tt.Texts())
	}
	// 抽屉里面点一下不该关。
	a.openRules(a.itemAt(a.items[0].path))
	tt.Advance(200 * time.Millisecond)
	tt.ClickAt(ui.Point{X: 1180 - 230, Y: 300})
	tt.Advance(200 * time.Millisecond)
	if !a.editOpen.Get() {
		t.Error("点抽屉里面把抽屉关了")
	}
}

// 双击行的**空白处**（不是书名）也要开抽屉：owner 2026-12-14 指出，
// 只在书名上认双击时，点行里别的地方没反应，看起来就像「双击打不开」。
func TestDoubleClickRowAnywhereOpensRules(t *testing.T) {
	a, tt := newWindowedApp(t)
	a.addPaths(context.Background(), []string{writeTXT(t, "整行双击.txt")})
	if !waitText(tt, "整行双击", 3*time.Second) {
		t.Fatalf("队列行没出书名,可见文案 %q", tt.Texts())
	}
	// 行尾那块（进度条所在的下半行）离书名很远，属于「行的空白处」。
	row, ok := tt.Find("整行双击")
	if !ok {
		t.Fatalf("找不到行")
	}
	p := ui.Point{X: row.X + 40, Y: row.Y + row.H + 14}
	tt.ClickCount(p, 2)
	tt.Advance(300 * time.Millisecond)
	if !a.editOpen.Get() {
		t.Fatalf("双击行空白处没打开抽屉,可见文案 %q", tt.Texts())
	}
}

// 双击书名也开抽屉：书是行里的主语，双击它比摸右侧小按钮顺手。
func TestDoubleClickBooknameOpensRules(t *testing.T) {
	a, tt := newWindowedApp(t)
	a.addPaths(context.Background(), []string{writeTXT(t, "双击书.txt")})
	if !waitText(tt, "双击书", 3*time.Second) {
		t.Fatalf("队列行没出书名,可见文案 %q", tt.Texts())
	}
	title, ok := tt.Find("双击书")
	if !ok {
		t.Fatalf("找不到书名元素,可见文案 %q", tt.Texts())
	}
	// 双击（clicks=2）应当把这一本的抽屉打开。
	tt.ClickCount(title.Center(), 2)
	tt.Advance(300 * time.Millisecond)
	if !a.editOpen.Get() {
		t.Fatalf("双击书名没打开抽屉,可见文案 %q", tt.Texts())
	}
	if !tt.HasText("只影响这一本") {
		t.Errorf("抽屉内容没出来,可见文案 %q", tt.Texts())
	}
}

// 单本的规则与排版从队列行上的按钮弹出：不必先选中再切页。
func TestRowOpensRulesDialog(t *testing.T) {
	a, tt := newWindowedApp(t)
	a.addPaths(context.Background(), []string{writeTXT(t, "弹窗书.txt")})

	// 行是信号重画出来的,给一帧时间落树(同 queue_card_test 的 waitText)。
	if !waitText(tt, "规则", 3*time.Second) {
		t.Fatalf("队列行上没有「规则」入口,可见文案 %q", tt.Texts())
	}
	if err := tt.Click("规则"); err != nil {
		t.Fatalf("点队列行的规则按钮: %v", err)
	}
	// 抽屉分「规则 / 排版」两页签，一次只挂一半（内容太高会卡）。
	for _, want := range []string{"只影响这一本", "正则规则"} {
		if !waitText(tt, want, 2*time.Second) {
			t.Errorf("抽屉缺 %q,可见文案 %q", want, tt.Texts())
		}
	}
	if err := tt.Click("排版"); err != nil {
		t.Fatalf("点「排版」页签: %v", err)
	}
	for _, want := range []string{"封面图", "段落排版"} {
		if !waitText(tt, want, 2*time.Second) {
			t.Errorf("排版页签缺 %q,可见文案 %q", want, tt.Texts())
		}
	}
	// 回到规则页签再关，确认两页来回都正常。
	if err := tt.Click("规则"); err != nil {
		t.Fatalf("点「规则」页签: %v", err)
	}
	if !waitText(tt, "正则规则", 2*time.Second) {
		t.Errorf("切回规则页签没恢复,可见文案 %q", tt.Texts())
	}
	// 关掉之后弹窗内容消失。
	if err := tt.Click("关闭"); err != nil {
		t.Fatalf("点关闭: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	if tt.HasText("只影响这一本") {
		t.Error("关了弹窗还留着内容")
	}
}

// CLI 页按设计稿是「标签在上、色块在下」,不套卡片;命令行要能一键复制。
func TestConsoleCards(t *testing.T) {
	_, tt := newWindowedApp(t)
	if err := tt.Click("CLI 与日志"); err != nil {
		t.Fatalf("click CLI 与日志: %v", err)
	}
	// 稿子 326 行的标签与按钮原文:等价 kaf-cli 命令 / 复制命令。
	for _, want := range []string{"等价 kaf-cli 命令", "复制命令"} {
		if !waitText(tt, want, 2*time.Second) {
			t.Errorf("CLI 页缺 %q,可见文案 %q", want, tt.Texts())
		}
	}
}
