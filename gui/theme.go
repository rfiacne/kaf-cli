package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// shell 是设计稿(G:/Projects/kaf-cli/kaf_cli.html)定下来的颜色与尺寸。
// 全界面只从这里取,别再往控件上写散的十六进制色号与裸数字:界面看起来
// 「不像设计稿」的最大来源不是某个控件,而是颜色与尺寸没有统一出处。
//
// 每条的出处 = 设计稿里的 Tailwind 类与出现次数(2026-12-10 逐条 grep 核对)。
// 设计稿走 Tailwind CDN 3.4.17 且没有 tailwind.config 覆盖,类名数值即官方默认
// 刻度(rounded-lg=8px、gap-2=8px、text-xs=12px)。设计稿没用过 text-sm/
// text-base(0 次),常用字号只有 text-xs;桌面密度的 13/15 等中间档在稿里没有
// 刻度,相关字面量保留原位并注明,p-4(16) 同理(gui 现用 14/18/20 系自有节奏)。
var shell = struct {
	accent     s.Color // blue-600 ×20,主行动色
	activeBg   s.Color // blue-50 ×7,选中导航的底色,也是「转换中」pill 的底
	activeFg   s.Color // blue-700,选中导航的字色
	rail       s.Color // slate-50,侧栏与底栏的底
	panel      s.Color // 表单区更浅的底
	card       s.Color // 卡片与队列行的白底
	border     s.Color // slate-200,卡片与分隔的描边
	dashed     s.Color // slate-300,空状态虚线框
	textStrong s.Color // slate-900,标题与强调字
	textSoft   s.Color // slate-700,正文
	textMuted  s.Color // slate-500 ×19,标签与说明字
	textFaint  s.Color // slate-400,最弱一级的说明字
	ok         s.Color // emerald-500,「就绪」状态点
	okFg       s.Color // emerald-600 ×1,「已完成」pill 的字
	okBg       s.Color // emerald-50 ×3,「已完成」pill 的底
	danger     s.Color // red-600 ×1,「失败」pill 的字
	dangerFg   s.Color // red-700,失败说明文字
	dangerBg   s.Color // red-50 ×1,「失败」pill 的底
	waitFg     s.Color // slate-500 ×19,「待处理」pill 的字
	waitBg     s.Color // slate-100 ×3,「待处理」pill 的底
	consoleBg  s.Color // 日志面板的深色底
	consoleFg  s.Color // 日志文字
	// 运行日志按行上色(owner 追加项)。稿子明写的只有两个:面板底
	// bg-slate-950(稿子 333 行)与普通行/OK 行 text-slate-300 /
	// text-emerald-400(稿子 log() 414-423 行);下面其余色号是按 owner
	// 「按日志类型上色」的要求做的扩展,不是稿子里有的。
	logBg     s.Color // slate-950 ×1,稿子明写:运行日志面板的底
	logInfoFg s.Color // slate-300,稿子明写:普通行(进度类)的字色
	logOkFg   s.Color // emerald-400,稿子明写:OK 行的字色
	logSumFg  s.Color // slate-100,扩展:「加入 N 本。」汇总行提亮一档
	logMetFg  s.Color // slate-400,扩展:耗时/统计行弱化一档
	logWarnFg s.Color // amber-400,扩展:警告行
	logErrFg  s.Color // red-400,扩展:失败/错误行
	logTsFg   s.Color // slate-500,扩展:[HH:MM:SS] [LEVEL] 前缀暗一档
	divide    s.Color // slate-100 ×2,稿子明写:队列列表 divide-y 的行间细线
	selRow    s.Color // 稿子明写:队列行选中底 bg-blue-50/90 叠在白底上的实色
	cardR     float32 // 卡片圆角 = rounded-lg ×10(8px)
	radiusMd  float32 // 小圆角 = rounded-md ×12(6px):按钮、代码块、内嵌面板
	pillR     float32 // 胶囊圆角 = rounded-full ×8(Tailwind 9999px,999 等效)
	fontXs    float32 // 小字 = text-xs ×35(12px);text-sm/text-base 设计稿未用
	fontMicro float32 // 微字 = text-[11px] ×24(11px):表单标签、说明行、CLI 预览
	fontMini  float32 // 极小字 = text-[10px] ×9(10px):pill、副标题、状态点计数
	fontNano  float32 // 微毫字 = text-[9px] ×1(9px):设计稿只用在封面卡右下角的「EPUB」角标
	gap2      float32 // 间距 = gap-2 ×18(8px)
	gap3      float32 // 间距 = gap-3 ×5(12px)
	gap15     float32 // 间距 = gap-1.5 ×8(6px):图标与文字之间
	railW     float32 // 侧栏宽度
	barH      float32 // 底栏高度
}{
	accent:     s.Hex("#2563eb"),
	activeBg:   s.Hex("#eff6ff"),
	activeFg:   s.Hex("#1d4ed8"),
	rail:       s.Hex("#f8fafc"),
	panel:      s.Hex("#fafafa"),
	card:       s.Hex("#ffffff"),
	border:     s.Hex("#e2e8f0"),
	dashed:     s.Hex("#cbd5e1"),
	textStrong: s.Hex("#0f172a"),
	textSoft:   s.Hex("#334155"),
	textMuted:  s.Hex("#64748b"),
	textFaint:  s.Hex("#94a3b8"),
	ok:         s.Hex("#10b981"),
	okFg:       s.Hex("#059669"),
	okBg:       s.Hex("#ecfdf5"),
	danger:     s.Hex("#dc2626"),
	dangerFg:   s.Hex("#b91c1c"),
	dangerBg:   s.Hex("#fef2f2"),
	waitFg:     s.Hex("#64748b"),
	waitBg:     s.Hex("#f1f5f9"),
	// 命令预览块的颜色按设计稿 kaf_cli.html:329 的 #cli-preview 抄:
	// bg-slate-900 #0f172a + text-emerald-400 #34d399。之前用的是自拟的
	// #0b1220 + #d1d5db,深底灰字,与稿子那块绿字黑底的「终端感」不符。
	consoleBg: s.Hex("#0f172a"),
	consoleFg: s.Hex("#34d399"),
	logBg:     s.Hex("#020617"),
	logInfoFg: s.Hex("#cbd5e1"),
	logOkFg:   s.Hex("#34d399"),
	logSumFg:  s.Hex("#f1f5f9"),
	logMetFg:  s.Hex("#94a3b8"),
	logWarnFg: s.Hex("#fbbf24"),
	logErrFg:  s.Hex("#f87171"),
	logTsFg:   s.Hex("#64748b"),
	divide:    s.Hex("#f1f5f9"),
	// bg-blue-50 #eff6ff 的 90% 叠在白底上:r=239*.9+255*.1≈241,
	// g≈247,b=255,即 #f1f7ff。选中态要这个实色,不用半透明。
	selRow:    s.Hex("#f1f7ff"),
	cardR:     8,
	radiusMd:  6,
	pillR:     999,
	fontXs:    12,
	fontMicro: 11,
	fontMini:  10,
	fontNano:  9,
	gap2:      8,
	gap3:      12,
	gap15:     6,
	railW:     200,
	barH:      48,
}

// statusPillColors 是队列行状态 pill 的三色,照抄设计稿队列行的
// text-emerald-600/bg-emerald-50(已完成)、text-blue-600/bg-blue-50(转换中)、
// text-slate-500/bg-slate-100(待处理)。设计稿没画失败态,按同一套补红。
func statusPillColors(status string) (fg, bg s.Color) {
	switch status {
	case statusRunning:
		return shell.accent, shell.activeBg
	case statusDone:
		return shell.okFg, shell.okBg
	case statusFailed, statusBad:
		return shell.danger, shell.dangerBg
	default: // 待处理与就绪:还没开干,不该抢眼睛
		return shell.waitFg, shell.waitBg
	}
}

// pillStyle 把状态文字包成设计稿那种圆角小胶囊。字号 = 设计稿队列行 pill 的
// text-[10px]。颜色跟着状态走,
// 所以两个颜色属性给的是函数:MyGo 会在跟踪里取值,状态一变就重画。
func pillStyle(status *ui.Signal[string]) s.Attr {
	return s.Of(s.FontSize(shell.fontMini), s.Padding(8, 3), s.Radius(shell.pillR),
		s.TextColor(func() s.Color {
			fg, _ := statusPillColors(status.Get())
			return fg
		}),
		s.Background(func() s.Color {
			_, bg := statusPillColors(status.Get())
			return bg
		}))
}

// cardTitleStyle 是卡片题头的小标题 = 设计稿卡题的 text-xs font-semibold。
var cardTitleStyle = s.Of(s.FontSize(shell.fontXs), s.FontWeight(s.Bold), s.TextColor(shell.textStrong))

// formCard 是设计稿里的设置卡:白底圆角,题头在上,设置项在里。
// 正则、排版、CLI 三页都按这个摆,表单页看起来才是同一个应用。
// 卡与卡的间隔用 MarginY:调用处多是一串并列的卡,没有父容器给 gap。
func formCard(title string, body func()) {
	ui.Box().Style(s.Width(s.Fill), s.MarginY(5), s.Radius(shell.cardR), s.BorderWidth(1),
		s.BorderColor(shell.border), s.Background(shell.card), s.Padding(14, 12), s.Gap(shell.gap15)).
		Children(func() {
			ui.Text(title).Style(cardTitleStyle)
			body()
		})
}

// kafTheme 是窗口固定的主题。SetTheme 有两个作用:界面不再跟随系统的
// 深浅色,更关键的是不再跟随 Windows 强调色 (ui/window.go:207 的 followed
// 只在没设过主题时才把系统强调色盖到 Accent 上——本机强调色是红,主按钮
// 就跟着变红,这是「不像设计稿」的单点最大原因)。
func kafTheme() *ui.Theme {
	t := ui.LightTheme() // 底子本来就是 blue-600,只把中性色换成设计稿的 slate
	t.Font = "Inter"     // registerFonts 注册过的拉丁子集;中文由系统回退补
	t.Surface = shell.rail
	t.Border = shell.border
	t.Text = shell.textStrong // slate-900
	t.TextMuted = shell.textMuted
	return t
}
