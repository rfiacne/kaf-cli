package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/ystyle/kaf-cli/gui/internal/settings"
)

// memStore 是 prefStore 的内存实现,只给单测用:跑测试不该往 %AppData% 里写东西。
// 两个方法都宁可报「没有」也不强转:类型不对是调用方搞错了,不该 panic。
type memStore struct {
	values map[string]any
	err    error // 非 nil 时 Set 一律失败,用来测写不进去怎么办
}

// errWrongPrefsType 只可能由写错的单测触发,生产代码走不到。
var errWrongPrefsType = errors.New("memStore 只收 prefs")

func (m *memStore) Get(key string, v any) bool {
	saved, ok := m.values[key].(settings.Prefs)
	if !ok {
		return false
	}
	out, ok := v.(*settings.Prefs)
	if !ok {
		return false
	}
	*out = saved
	return true
}

func (m *memStore) Set(key string, v any) error {
	if m.err != nil {
		return m.err
	}
	saved, ok := v.(settings.Prefs)
	if !ok {
		return errWrongPrefsType
	}
	if m.values == nil {
		m.values = map[string]any{}
	}
	m.values[key] = saved
	return nil
}

// 新书继承的是「默认设置」页那份模板,不是「上次编辑过的那本」。
// owner 2026-12-12 定（item 30）：默认值只在一处，单本改动不污染默认。
func TestNewItemInheritsDefaultSettings(t *testing.T) {
	a := newApp()
	a.store = &memStore{}
	a.addPaths(context.Background(), []string{writeTXT(t, "第一本.txt")})
	it := a.selected()
	if it == nil {
		t.Fatal("第一本没被选中")
	}
	// 改这本自己的排版:不该影响下一本。
	it.align.Set("right")
	it.azw3.Set(true)
	// 改「默认设置」页那份模板:这才是新书要继承的东西。
	a.defaults.align.Set("right")
	a.defaults.lang.Set(settings.LangEnglish)
	a.defaults.lineHeight.Set("1.8")
	a.defaults.mobi.Set(true)
	a.addPaths(context.Background(), []string{writeTXT(t, "第二本.txt")})
	got := itemNamed(t, a, "第二本.txt")
	if got.align.Get() != "right" || got.lang.Get() != settings.LangEnglish {
		t.Errorf("对齐 %q / 语种 %q,想要 right / %q", got.align.Get(), got.lang.Get(), settings.LangEnglish)
	}
	if got.lineHeight.Get() != "1.8" || !got.mobi.Get() {
		t.Errorf("行高 %q / mobi %v,想要 1.8 / true", got.lineHeight.Get(), got.mobi.Get())
	}
	if got.azw3.Get() {
		t.Errorf("azw3 %v:单本改的 azw3 不该漏进默认值", got.azw3.Get())
	}
	if got.bookname.Get() != "第二本" {
		t.Errorf("书名 %q,想要「第二本」——记住的设置不该盖掉书名", got.bookname.Get())
	}
	if got.coverFile.Get() != "" {
		t.Errorf("本地封面 %q,不该被记下来传给下一本", got.coverFile.Get())
	}
}

// 验收那条:改参数 → 关窗 → 重开,参数还在。这里用同一个 memStore 换一个新
// app 表示「重开」,读盘的那一步交给 plugins/preferences 自己。
func TestPrefsSurviveRestart(t *testing.T) {
	store := &memStore{}
	first := newApp()
	first.store = store
	first.addPaths(context.Background(), []string{writeTXT(t, "一本.txt")})
	first.defaults.align.Set("justify")
	first.defaults.encoding.Set(settings.EncGBK)
	first.defaults.mobi.Set(true)
	first.defaults.bottom.Set("2em")
	first.rememberPrefs() // 相当于关窗时那一下
	second := newApp()
	second.store = store
	second.addPaths(context.Background(), []string{writeTXT(t, "二本.txt")})
	got := itemNamed(t, second, "二本.txt")
	if got.align.Get() != "justify" || got.encoding.Get() != settings.EncGBK {
		t.Errorf("重开后 对齐 %q / 编码 %q,想要 justify / %q",
			got.align.Get(), got.encoding.Get(), settings.EncGBK)
	}
	if !got.mobi.Get() || got.bottom.Get() != "2em" {
		t.Errorf("重开后 mobi %v / 段后 %q,想要 true / 2em", got.mobi.Get(), got.bottom.Get())
	}
}

// 一次都没记过 (第一次打开) 时必须沿用核心库给的默认值,不能让空设置把表单
// 抹平。
func TestNewItemKeepsDefaultsWhenNothingRemembered(t *testing.T) {
	a := newApp()
	a.store = &memStore{}
	path := writeTXT(t, "一本.txt")
	a.addPaths(context.Background(), []string{path})
	it := itemNamed(t, a, "一本.txt")
	if it.align.Get() != "center" || it.cover.Get() != settings.CoverAuto {
		t.Errorf("对齐 %q / 封面 %q,想要 center / %q", it.align.Get(), it.cover.Get(), settings.CoverAuto)
	}
	if it.out.Get() != filepath.Dir(path) {
		t.Errorf("输出目录 %q,想要 txt 所在目录 %q", it.out.Get(), filepath.Dir(path))
	}
	if it.match.Get() == "" {
		t.Error("章节正则为空,默认值被抹掉了")
	}
}

// 界面上留空的意思是「沿用默认」,所以记下来的空串不该盖掉默认值。
func TestRememberedEmptyFieldsKeepDefaults(t *testing.T) {
	a := newApp()
	a.store = &memStore{values: map[string]any{
		settings.PrefsKey: settings.Prefs{Lang: settings.LangEnglish},
	}}
	a.addPaths(context.Background(), []string{writeTXT(t, "一本.txt")})
	it := itemNamed(t, a, "一本.txt")
	if it.lang.Get() != settings.LangEnglish {
		t.Errorf("语种 %q,想要 %q", it.lang.Get(), settings.LangEnglish)
	}
	if it.align.Get() != "center" || it.match.Get() == "" {
		t.Errorf("对齐 %q / 章节正则 %q,空设置不该把默认值抹平", it.align.Get(), it.match.Get())
	}
}

// 没选中任何书时，「默认设置」页那份模板照样要存得下去——这正是 D 方案
// 要的：默认值有自己的家，不再依赖「当前选中哪本书」。
func TestRememberPrefsWritesDefaultsWithoutSelection(t *testing.T) {
	store := &memStore{values: map[string]any{settings.PrefsKey: settings.Prefs{Align: "justify"}}}
	a := newApp()
	a.store = store
	a.ensureDefaults()
	// 没有入队任何书，直接在默认页上改一项。
	a.defaults.indent.Set("4")
	a.rememberPrefs()
	var p settings.Prefs
	if !store.Get(settings.PrefsKey, &p) {
		t.Fatal("没写进 store")
	}
	if p.Align != "justify" || p.Indent != "4" {
		t.Errorf("存下来的 %+v,想要 align=justify、indent=4", p)
	}
}

// 写不进去要有声,不然用户以为记住了,下次打开全没了。
func TestRememberPrefsReportsWriteFailure(t *testing.T) {
	a := newApp()
	a.store = &memStore{err: errors.New("磁盘满了")}
	a.addPaths(context.Background(), []string{writeTXT(t, "一本.txt")})
	a.rememberPrefs()
	if !strings.Contains(a.console.Value(), "没能记住设置") {
		t.Errorf("日志里没有写失败这件事,当前日志 %q", a.console.Value())
	}
}

// memStore 证明不了真文件那一环。这里把用户数据目录改到临时目录,让
// pluginStore 走真的 plugins/preferences:存下去的设置能读回来,而且真的落在
// 偏好目录里 —— 相当于一次「存盘 + 重开」。
//
// 用完要把 PathUserData 还原,否则同一个包里的下一个用例会读到临时目录。
func TestPluginStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	mygo.App.SetPath(mygo.PathUserData, dir)
	t.Cleanup(func() { mygo.App.SetPath(mygo.PathUserData, "") })
	want := settings.Prefs{OutDir: `D:\书`, Lang: settings.LangZh, Align: "justify", Mobi: true, LineHeight: "1.8"}
	store := pluginStore{}
	if err := store.Set(settings.PrefsKey, want); err != nil {
		t.Fatalf("存设置失败: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "preferences.json")); err != nil {
		t.Errorf("偏好文件没落在 %s: %v", dir, err)
	}
	var got settings.Prefs
	if !store.Get(settings.PrefsKey, &got) {
		t.Fatal("读不到刚才存的设置")
	}
	if got != want {
		t.Errorf("读回 %+v,想要 %+v", got, want)
	}
}

// itemNamed 按文件名找队列项,找不到就直接失败。
func itemNamed(t *testing.T, a *app, name string) *queueItem {
	t.Helper()
	for i := range a.items {
		if filepath.Base(a.items[i].path) == name {
			return &a.items[i]
		}
	}
	t.Fatalf("队列里没有 %s,当前 %d 本", name, len(a.items))
	return nil
}
