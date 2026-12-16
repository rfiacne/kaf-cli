package settings

import "testing"

// memStore 是 prefStore 的内存替身,顺便记下动过哪些键。
type memStore struct {
	data   map[string]any
	reads  []string
	writes []string
	fail   error
}

func (m *memStore) Get(key string, v any) bool {
	m.reads = append(m.reads, key)
	old, ok := m.data[key]
	if !ok {
		return false
	}
	switch dst := v.(type) {
	case *string:
		s, ok := old.(string)
		if !ok {
			return false
		}
		*dst = s
		return true
	case *Prefs:
		p, ok := old.(Prefs)
		if !ok {
			return false
		}
		*dst = p
		return true
	}
	return false
}

func (m *memStore) Set(key string, v any) error {
	m.writes = append(m.writes, key)
	if m.fail != nil {
		return m.fail
	}
	if m.data == nil {
		m.data = map[string]any{}
	}
	m.data[key] = v
	return nil
}

func TestLoadUILangMissingKeyIsAuto(t *testing.T) {
	// 旧 prefs.json 缺 uiLang 键:回 "auto",不能碰别的键。
	m := &memStore{data: map[string]any{PrefsKey: Prefs{Lang: "zh"}}}
	if got := LoadUILang(m); got != "auto" {
		t.Fatalf("缺键应回 auto,实得 %q", got)
	}
	for _, k := range m.reads {
		if k == PrefsKey {
			t.Fatal("LoadUILang 不该读 PrefsKey(书籍默认值,含书籍语种)")
		}
	}
	if len(m.writes) != 0 {
		t.Fatal("读不该写盘")
	}
}

func TestLoadUILangRoundTrip(t *testing.T) {
	for _, code := range []string{"zh", "en", "auto"} {
		m := &memStore{}
		if err := SaveUILang(m, code); err != nil {
			t.Fatal(err)
		}
		if got := LoadUILang(m); got != code {
			t.Fatalf("回读 %q 得 %q", code, got)
		}
		if m.writes[0] != UILangKey {
			t.Fatalf("写的键应是 %q,实得 %q", UILangKey, m.writes[0])
		}
	}
}

func TestLoadUILangInvalidFallsBackToAuto(t *testing.T) {
	m := &memStore{data: map[string]any{UILangKey: "klingon"}}
	if got := LoadUILang(m); got != "auto" {
		t.Fatalf("非法值应回 auto,实得 %q", got)
	}
}

func TestLoadUILangNilStore(t *testing.T) {
	if got := LoadUILang(nil); got != "auto" {
		t.Fatalf("nil 存储应回 auto,实得 %q", got)
	}
	if err := SaveUILang(nil, "en"); err != nil {
		t.Fatalf("nil 存储不该报错: %v", err)
	}
}

func TestUILangDoesNotTouchBookLang(t *testing.T) {
	// 书籍语种(Prefs.Lang,传给 kaf-cli -lang)必须原样保留:
	// 读写界面语言不碰 PrefsKey。
	m := &memStore{data: map[string]any{
		PrefsKey:  Prefs{Lang: "zh"},
		UILangKey: "en",
	}}
	if err := SaveUILang(m, "auto"); err != nil {
		t.Fatal(err)
	}
	var p Prefs
	if !m.Get(PrefsKey, &p) {
		t.Fatal("PrefsKey 应还在")
	}
	if p.Lang != "zh" {
		t.Fatalf("书籍语种被改了: %q", p.Lang)
	}
	for _, k := range m.writes {
		if k == PrefsKey {
			t.Fatal("界面语言的写盘不该碰 PrefsKey")
		}
	}
}
