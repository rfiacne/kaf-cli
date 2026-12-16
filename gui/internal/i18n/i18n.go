// Package i18n 承载 GUI 界面文案的多语言表与当前语言状态。
//
// 这里只允许标准库:文案表是纯数据,语言状态是纯逻辑,便于单测,
// 也让 settings 之类的下层包能安全引用。Signal 接线留在 gui 主包。
package i18n

import "sync"

// Lang 是解析后的具体界面语言。auto 不是 Lang 的取值——
// 解析(auto→Detect)在 SetCode 里完成,存进来的总是 zh 或 en。
type Lang string

const (
	// CodeAuto 是 prefs.json 里 uiLang 的「跟随系统」存储值。
	CodeAuto = "auto"
	// CodeZh 是 uiLang 的简体中文存储值。
	CodeZh = "zh"
	// CodeEn 是 uiLang 的英文存储值。
	CodeEn = "en"
)

const (
	// LangZh 是解析后的简体中文语言。
	LangZh Lang = "zh"
	// LangEn 是解析后的英文语言。
	LangEn Lang = "en"
)

// ParseLang 把存储值解析成 Lang;无法识别的值按 auto 处理。
func ParseLang(s string) Lang {
	switch s {
	case CodeZh:
		return LangZh
	case CodeEn:
		return LangEn
	default:
		// auto 与一切非法值:跟随系统。
		return ""
	}
}

// langChinese 是 Windows PRIMARYLANGID 里中文的编号(LANG_CHINESE=4)。
// 0x0804(zh-CN)、0x0c04(zh-TW)、0x1004(zh-SG)等的低位都是它。
const langChinese = 4

// LangFromLCID 按 LCID 的主语言判中文/非中文,供 Detect 与单测注入用。
// lcid 为 0 视为探测失败,按任务约定回退中文。
func LangFromLCID(lcid uint16) Lang {
	if lcid == 0 {
		return LangZh
	}
	if lcid&0x3FF == langChinese {
		return LangZh
	}
	return LangEn
}

// readLCID 读系统 UI 语言的原始 LCID;非 Windows 平台与探测失败走 err。
var readLCID = readUserUILCID

// Detect 跟随系统 UI 语言:中文→zh,其他→en,探测失败→zh。
func Detect() Lang {
	lcid, err := readLCID()
	if err != nil {
		return LangZh
	}
	return LangFromLCID(lcid)
}

// state 是当前语言与文案表,并发安全;OnChange 回调在锁外触发。
type state struct {
	mu       sync.RWMutex
	lang     Lang
	text     Text
	inited   bool
	nextCB   int
	callback map[int]func(Lang)
}

var cur state

// initLocked 惰性初始化:首次读之前按探测结果落定,调用方需持锁。
func (s *state) initLocked() {
	if s.inited {
		return
	}
	s.lang = Detect()
	s.text = tableFor(s.lang)
	s.inited = true
}

func tableFor(l Lang) Text {
	if l == LangEn {
		return English()
	}
	return Chinese()
}

// Current 返回当前具体语言(zh 或 en)。
func Current() Lang {
	cur.mu.RLock()
	defer cur.mu.RUnlock()
	cur.initLocked()
	return cur.lang
}

// TextNow 返回当前语言的文案表。
func TextNow() Text {
	cur.mu.RLock()
	defer cur.mu.RUnlock()
	cur.initLocked()
	return cur.text
}

// Set 直接指定具体语言并触发变更通知(语言没变则不通知)。
func Set(l Lang) {
	if l != LangEn {
		l = LangZh
	}
	cur.mu.Lock()
	cur.initLocked()
	if cur.lang == l {
		cur.mu.Unlock()
		return
	}
	cur.lang = l
	cur.text = tableFor(l)
	cbs := make([]func(Lang), 0, len(cur.callback))
	for _, fn := range cur.callback {
		cbs = append(cbs, fn)
	}
	cur.mu.Unlock()
	for _, fn := range cbs {
		fn(l)
	}
}

// SetCode 按存储值(auto|zh|en)落定语言:auto 走系统探测。
// 返回解析后的具体语言。
func SetCode(code string) Lang {
	l := ParseLang(code)
	if l == "" {
		l = Detect()
	}
	Set(l)
	return l
}

// OnChange 注册语言变更回调,返回注销函数。回调可能在任意
// Set 调用线程上触发,接到 gui 侧时由调用方自己 Post 回 UI 线程。
func OnChange(fn func(Lang)) func() {
	cur.mu.Lock()
	defer cur.mu.Unlock()
	cur.initLocked()
	id := cur.nextCB
	cur.nextCB++
	if cur.callback == nil {
		cur.callback = map[int]func(Lang){}
	}
	cur.callback[id] = fn
	return func() {
		cur.mu.Lock()
		defer cur.mu.Unlock()
		delete(cur.callback, id)
	}
}
