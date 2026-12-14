package main

import "testing"

// 完成通知的内容与「什么时候才发」都是纯判断，这里逐条钉住：
// 窗口最小化时必须发（实测 IsFocused 最小化后仍报 true，所以不能只看它）。

func TestShouldNotifyFinish(t *testing.T) {
	cases := []struct {
		name                        string
		minimized, visible, focused bool
		want                        bool
	}{
		{"前台看着界面", false, true, true, false},
		{"最小化", true, true, true, true},
		{"最小化且失焦", true, true, false, true},
		{"窗口隐藏", false, false, false, true},
		{"窗口在但不聚焦", false, true, false, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := shouldNotifyFinish(c.minimized, c.visible, c.focused); got != c.want {
				t.Errorf("shouldNotifyFinish(%v,%v,%v) = %v, want %v",
					c.minimized, c.visible, c.focused, got, c.want)
			}
		})
	}
}

func TestFinishNoteText(t *testing.T) {
	cases := []struct {
		name                string
		ok, failed          int
		dir                 string
		wantTitle, wantBody string
	}{
		{"全部成功带输出目录", 3, 0, `C:\out`, "转换完成：成功 3 本", `输出目录：C:\out`},
		{"有失败时原因指向日志", 2, 1, `C:\out`, "转换完成：成功 2 本", "失败 1 本，原因见「CLI 与日志」"},
		{"没有目录也没有失败", 1, 0, "", "转换完成：成功 1 本", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			title, body := finishNoteText(c.ok, c.failed, c.dir)
			if title != c.wantTitle || body != c.wantBody {
				t.Errorf("finishNoteText(%d,%d,%q) = (%q,%q), want (%q,%q)",
					c.ok, c.failed, c.dir, title, body, c.wantTitle, c.wantBody)
			}
		})
	}
}
