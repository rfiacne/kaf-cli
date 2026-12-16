package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/ystyle/kaf-cli/gui/internal/i18n"
	"github.com/ystyle/kaf-cli/gui/internal/settings"
)

// 界面文案的统一入口。切换机制分两手:currentText 是纯变量,T() 读它,
// 建树时读文案**不碰信号**,免得撞进 mygo 的 Untracked 名单(view_test
// 钉着这条);langSig 只当 ui.DynamicOn 的键用(view.go),Set 一次就
// 把整棵界面重搭。两个都只在界面线程动;后台线程要用文案,在界面线程
// 抓一份副本带走(见 chapters.go 的 startParse)。

var (
	langSig     = ui.NewSignal(i18n.Chinese())
	currentText = i18n.Chinese()
)

// T 返回当前界面语言的文案表。只能在界面线程(或搭树期间)调。
func T() i18n.Text { return currentText }

// appliedLang 是已经应用过的存储值(auto|zh|en),用来挡住界面语言
// 下拉的重复保存(Effect 在建树时也会跑一次)。
var appliedLang string

// applyLangCode 把存储值落定成具体语言:更新文案信号与 i18n 当前值,
// 重建托盘菜单。只能在界面线程调。
func applyLangCode(code string, a *app) {
	if code == appliedLang {
		return
	}
	i18n.SetCode(code)
	t := i18n.TextNow()
	currentText = t
	langSig.Set(t) // DynamicOn 的键:变一次,整棵界面重搭一次
	appliedLang = code
	if a != nil && a.tray != nil {
		a.tray.SetMenu(a.trayMenu())
	}
}

// trayMenu 是托盘右键菜单。installTray 建托盘时用,热切换语言时
// 通过 Tray.SetMenu 重建,菜单文案跟着当前语言走。
func (a *app) trayMenu() *mygo.Menu {
	t := T()
	return mygo.NewMenu([]*mygo.MenuItem{
		{Label: t.TrayShow, Click: func(*mygo.MenuItem, *mygo.Window) { a.showWindow() }},
		mygo.Separator(),
		{Label: t.TrayQuit, Click: func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() }},
	})
}

// optionName 把下拉框存值翻成当前语言的展示名。存值是持久化键也直接
// 参与命令行参数(如传给 kafcli 的 -lang、-cover),不能翻译,只能在
// 展示层翻。表里没有的值(数字、UTF-8、English 等 ASCII)原样显示。
func optionName(v string) string {
	t := T()
	switch v {
	case settings.EncAuto:
		return t.OptEncAuto
	case settings.LangZh:
		return t.OptLangZh
	case settings.LangZhTW:
		return t.OptLangZhTW
	case settings.CoverAuto:
		return t.OptCoverAuto
	case settings.CoverOrly:
		return t.OptCoverOrly
	case settings.CoverNone:
		return t.OptCoverNone
	case settings.OrlyRandom:
		return t.OptOrlyRandom
	}
	return v
}

// statusLabel 把条目状态码(state.go 的那组常量)翻成当前语言的展示词。
// 状态码本身还会参与排序、测试断言与主题取色,所以内部保持原样,
// 只在显示处翻译。
func statusLabel(code string) string {
	t := T()
	switch code {
	case statusWait:
		return t.StWait
	case statusReady:
		return t.StReady
	case statusBad:
		return t.StBad
	case statusRunning:
		return t.StRunning
	case statusDone:
		return t.StDone
	case statusFailed:
		return t.StFailed
	}
	return code
}
