package main

import (
	"github.com/egoist/mygo/plugins/preferences"
	"github.com/egoist/mygo/ui"
)

// prefsKey 是这份设置在偏好文件里的键。
const prefsKey = "book-defaults"

// prefs 是「下一本新书默认长什么样」:输出目录、格式、语种、编码、章节规则与
// 排版参数。
//
// 不记书名、作者和 txt 路径——每本书都不一样,记下来只会把上一本的书名盖到
// 下一本上。也不记本地封面图与 CSS 文件的路径:那是别人电脑上的绝对路径,
// 重开之后十有八九不存在,最坏的情况是把上一本的封面塞给这一本。
type prefs struct {
	OutDir   string `json:"outDir"`
	Lang     string `json:"lang"`
	Encoding string `json:"encoding"`

	Epub bool `json:"epub"`
	Azw3 bool `json:"azw3"`
	Mobi bool `json:"mobi"`

	Match    string `json:"match"`
	VolMatch string `json:"volMatch"`
	Exclude  string `json:"exclude"`
	Unknown  string `json:"unknown"`
	Separate bool   `json:"separate"`
	Tips     bool   `json:"tips"`

	Cover      string `json:"cover"`
	OrlyColor  string `json:"orlyColor"`
	OrlyIdx    string `json:"orlyIdx"`
	Align      string `json:"align"`
	Indent     string `json:"indent"`
	Bottom     string `json:"bottom"`
	LineHeight string `json:"lineHeight"`
	TitleSize  string `json:"titleSize"`
}

// prefStore 读写这份设置。生产用 mygo 的 preferences 插件,单测换成内存版,
// 免得每次跑测试都往用户的 %AppData% 里写东西。
//
// preferences 插件本身是同步的:一次 JSON 读写,自带互斥锁,不是异步接口。
// 它把整份文件换掉再原子改名,所以不存在写一半的偏好文件。
type prefStore interface {
	Get(key string, v any) bool
	Set(key string, v any) error
}

// pluginStore 把 preferences 包的那两个函数包成 prefStore。
type pluginStore struct{}

func (pluginStore) Get(key string, v any) bool { return preferences.Get(key, v) }

func (pluginStore) Set(key string, v any) error { return preferences.Set(key, v) }

// rememberedPrefs 读出记住的设置。没接存储、或者还没记过一次,都返回
// ok=false,调用方就该沿用核心库算出来的默认值。
func (a *app) rememberedPrefs() (prefs, bool) {
	if a.store == nil {
		return prefs{}, false
	}
	var p prefs
	if !a.store.Get(prefsKey, &p) {
		return prefs{}, false
	}
	return p, true
}

// rememberPrefs 把「默认设置」页那份模板写盘。
//
// 以前它抄的是当前选中那本书——于是「新书继承上次编辑值」成了一条看不见的
// 暗规则：改哪本书的排版，下一本新书就跟着变；不选中书时又什么都不记。
// owner 2026-12-12 定：默认值只放「默认设置」页一处，单本的改动不再污染
// 默认（见 item 30）。所以这里只写 a.defaults。
func (a *app) rememberPrefs() {
	if a.store == nil || a.defaults == nil {
		return
	}
	// 先把盘上的值读进来再写：入队第一步就会调这里，若此时 a.defaults 还是
	// 出厂值，写下去等于把用户记住的设置抹成默认（TestPrefsSurviveRestart 钉的就是这条）。
	a.ensureDefaults()
	if err := a.store.Set(prefsKey, a.defaults.prefsValue()); err != nil {
		a.noticeLog("没能记住设置:" + cleanError(err))
	}
}

// prefsValue 从这一项的表单里抄出可以复用的那部分。
func (it *queueItem) prefsValue() prefs {
	return prefs{
		OutDir:     it.out.Get(),
		Lang:       it.lang.Get(),
		Encoding:   it.encoding.Get(),
		Epub:       it.epub.Get(),
		Azw3:       it.azw3.Get(),
		Mobi:       it.mobi.Get(),
		Match:      it.match.Get(),
		VolMatch:   it.volMatch.Get(),
		Exclude:    it.exclude.Get(),
		Unknown:    it.unknown.Get(),
		Separate:   it.separate.Get(),
		Tips:       it.tips.Get(),
		Cover:      it.cover.Get(),
		OrlyColor:  it.orlyColor.Get(),
		OrlyIdx:    it.orlyIdx.Get(),
		Align:      it.align.Get(),
		Indent:     it.indent.Get(),
		Bottom:     it.bottom.Get(),
		LineHeight: it.lineHeight.Get(),
		TitleSize:  it.titleSize.Get(),
	}
}

// applyPrefs 把记住的设置盖到刚入队的书上。
//
// 空串一律跳过:界面上空的意思是「沿用默认」,盖下去就把默认值抹成了空。
// 布尔项不跳过——它们没有「空」这个状态,记下来是什么就是什么。
func (it *queueItem) applyPrefs(p prefs) {
	pick := func(sig *ui.Signal[string], value string) {
		if value != "" {
			sig.Set(value)
		}
	}
	pick(it.out, p.OutDir)
	pick(it.lang, p.Lang)
	pick(it.encoding, p.Encoding)
	pick(it.match, p.Match)
	pick(it.volMatch, p.VolMatch)
	pick(it.exclude, p.Exclude)
	pick(it.unknown, p.Unknown)
	pick(it.cover, p.Cover)
	pick(it.orlyColor, p.OrlyColor)
	pick(it.orlyIdx, p.OrlyIdx)
	pick(it.align, p.Align)
	pick(it.indent, p.Indent)
	pick(it.bottom, p.Bottom)
	pick(it.lineHeight, p.LineHeight)
	pick(it.titleSize, p.TitleSize)

	it.epub.Set(p.Epub)
	it.azw3.Set(p.Azw3)
	it.mobi.Set(p.Mobi)
	it.separate.Set(p.Separate)
	it.tips.Set(p.Tips)
}
