package main

import (
	"github.com/egoist/mygo/plugins/preferences"
	"github.com/ystyle/kaf-cli/gui/internal/settings"
)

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
func (a *app) rememberedPrefs() (settings.Prefs, bool) {
	if a.store == nil {
		return settings.Prefs{}, false
	}
	var p settings.Prefs
	if !a.store.Get(settings.PrefsKey, &p) {
		return settings.Prefs{}, false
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
	if err := a.store.Set(settings.PrefsKey, a.defaults.values().Prefs()); err != nil {
		a.noticeLog(T().RememberFailed + cleanError(err))
	}
}
