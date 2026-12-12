package main

import (
	"context"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 选中书后,排版页的页题与副题必须留在表单上方,表单自己滚。
// 回归 item 17:mygo v1.0.0-beta.6 的 Row 底子自带 Align(Center)
// (ui/engine.go:1976),Row 里不给 Height(Fill) 的 ScrollView 会按内容
// 自然高量出(ui/layout_flex.go:905),再被负 room 居中摆进行里
// (ui/layout_flex.go:1105),整块罩到页题上方,还因为盒子等于内容高而
// 无从滚动——页题被盖死、滚轮滚不动。修复见 view_design.go 的 Height(s.Fill)。
func TestDesignHeaderStaysAboveForm(t *testing.T) {
	a, tt := newWindowedApp(t)
	a.addPaths(context.Background(), []string{writeTXT(t, "一本.txt")})
	a.sel.Set(a.items[0].path)
	if err := tt.Click("封面与排版"); err != nil {
		t.Fatalf("click 封面与排版: %v", err)
	}
	if !waitText(tt, "封面图", 2*time.Second) {
		t.Fatalf("选中书后排版页没出表单,可见文案 %q", tt.Texts())
	}
	sub, ok := tt.Find("这些参数决定 epub 的封面与样式表。行高、标题字号留空时交给阅读器自己决定。")
	if !ok {
		t.Fatalf("页题下面的副题找不到了,可见文案 %q", tt.Texts())
	}
	card, ok := tt.Find("封面图")
	if !ok {
		t.Fatal("第一张卡「封面图」找不到了")
	}
	if card.Y < sub.Y+sub.H {
		t.Errorf("表单盖到页题区:副题底边 y=%.0f,第一张卡顶边 y=%.0f", sub.Y+sub.H, card.Y)
	}
	// 内容比可视区高,滚轮必须能把第三张卡滚上来(修好了才滚得动)。
	before, ok := tt.Find("自定义样式表")
	if !ok {
		t.Fatal("第三张卡「自定义样式表」找不到了")
	}
	tt.Scroll(ui.Point{X: 600, Y: 400}, 0, 300)
	tt.Advance(100 * time.Millisecond)
	after, ok := tt.Find("自定义样式表")
	if !ok || after.Y >= before.Y {
		t.Errorf("表单区滚轮滚不动:滚前 y=%.0f,滚后 y=%.0f(ok=%v)", before.Y, after.Y, ok)
	}
}
