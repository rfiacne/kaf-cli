package main

import (
	"context"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 入队会自动选中,但用户是手点列表那一行来选书的。
// 手点(以及重复点同一行)都得保住选中态,否则后三页会空掉。
func TestClickingRowKeepsSelection(t *testing.T) {
	a := newApp()
	path := writeTXT(t, "活着.txt")
	tt := ui.NewTester(a.view, 1140, 700)
	tt.Advance(100 * time.Millisecond)

	a.addPaths(context.Background(), []string{path})
	tt.Advance(200 * time.Millisecond)

	row, ok := tt.Find("活着.txt")
	if !ok {
		row, ok = tt.Find("就绪 · 活着.txt")
	}
	if !ok {
		t.Fatalf("队列里找不到那一行,可见文字:%v", tt.Texts())
	}

	for i := range 2 {
		tt.ClickAt(ui.Point{X: row.X + 30, Y: row.Y + row.H/2})
		tt.Advance(200 * time.Millisecond)
		if got := a.sel.Get(); got != path {
			t.Fatalf("第 %d 次点行后选中变成 %q,应为 %q", i+1, got, path)
		}
	}

	if err := tt.Click("章节与正则"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("章节标题正则 -match") {
		t.Errorf("手点选中后,章节页没给出规则表单")
	}
}
