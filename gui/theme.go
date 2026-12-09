package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// shell 是设计稿(kaf_cli.html,Tailwind 调色板)定下来的颜色与尺寸。
// 全界面只从这里取,别再往控件上写散的十六进制色号:界面看起来
// 「不像设计稿」的最大来源不是某个控件,而是颜色与尺寸没有统一出处。
var shell = struct {
	accent    s.Color // blue-600,主行动色
	activeBg  s.Color // blue-50,选中导航的底色
	activeFg  s.Color // blue-700,选中导航的字色
	rail      s.Color // slate-50,侧栏与底栏的底
	panel     s.Color // 表单区更浅的底
	border    s.Color // slate-200,卡片与分隔的描边
	textFaint s.Color // slate-400,最弱一级的说明字
	ok        s.Color // emerald-500,「就绪」状态点
	cardR     float32 // 卡片圆角
	railW     float32 // 侧栏宽度
	barH      float32 // 底栏高度
}{
	accent:    s.Hex("#2563eb"),
	activeBg:  s.Hex("#eff6ff"),
	activeFg:  s.Hex("#1d4ed8"),
	rail:      s.Hex("#f8fafc"),
	panel:     s.Hex("#fafafa"),
	border:    s.Hex("#e2e8f0"),
	textFaint: s.Hex("#94a3b8"),
	ok:        s.Hex("#10b981"),
	cardR:     8,
	railW:     200,
	barH:      48,
}

// kafTheme 是窗口固定的主题。SetTheme 有两个作用:界面不再跟随系统的
// 深浅色,更关键的是不再跟随 Windows 强调色 (ui/window.go:207 的 followed
// 只在没设过主题时才把系统强调色盖到 Accent 上——本机强调色是红,主按钮
// 就跟着变红,这是「不像设计稿」的单点最大原因)。
func kafTheme() *ui.Theme {
	t := ui.LightTheme() // 底子本来就是 blue-600,只把中性色换成设计稿的 slate
	t.Surface = shell.rail
	t.Border = shell.border
	t.Text = s.Hex("#0f172a")      // slate-900
	t.TextMuted = s.Hex("#64748b") // slate-500
	return t
}
