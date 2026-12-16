package i18n

import (
	"errors"
	"sync"
	"testing"
)

// withLCID 把探测源换成固定值,测完还原。
func withLCID(t *testing.T, lcid uint16, err error) {
	t.Helper()
	old := readLCID
	readLCID = func() (uint16, error) { return lcid, err }
	t.Cleanup(func() { readLCID = old })
}

func TestParseLang(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want Lang
	}{
		{"zh", LangZh},
		{"en", LangEn},
		{"auto", ""},
		{"", ""},
		{"fr", ""},
		{"ZH", ""}, // 大小写敏感:存储值由我们写盘,不做宽容
	} {
		if got := ParseLang(tc.in); got != tc.want {
			t.Errorf("ParseLang(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestLangFromLCID(t *testing.T) {
	for _, tc := range []struct {
		name string
		lcid uint16
		want Lang
	}{
		{"zh-CN", 0x0804, LangZh},
		{"zh-TW", 0x0404, LangZh},
		{"zh-HK", 0x0c04, LangZh},
		{"zh-SG", 0x1004, LangZh},
		{"en-US", 0x0409, LangEn},
		{"en-GB", 0x0809, LangEn},
		{"ja-JP", 0x0411, LangEn},
		{"de-DE", 0x0407, LangEn},
		{"探测失败回退中文", 0x0000, LangZh},
	} {
		if got := LangFromLCID(tc.lcid); got != tc.want {
			t.Errorf("%s: LangFromLCID(0x%04x) = %q, want %q", tc.name, tc.lcid, got, tc.want)
		}
	}
}

func TestDetect(t *testing.T) {
	withLCID(t, 0x0409, nil)
	if got := Detect(); got != LangEn {
		t.Errorf("英文系统 Detect = %q, want en", got)
	}
	withLCID(t, 0x0804, nil)
	if got := Detect(); got != LangZh {
		t.Errorf("中文系统 Detect = %q, want zh", got)
	}
	withLCID(t, 0, errors.New("boom"))
	if got := Detect(); got != LangZh {
		t.Errorf("探测失败 Detect = %q, want zh(约定回退)", got)
	}
}

func TestSetCodeAndCurrent(t *testing.T) {
	withLCID(t, 0x0409, nil) // auto 在这套测试里统一解析成 en
	defer Set(LangZh)        // 还原,免得污染其它测试(-shuffle)

	if got := SetCode("en"); got != LangEn {
		t.Fatalf("SetCode(en) = %q", got)
	}
	if Current() != LangEn || TextNow().QueueTitle != English().QueueTitle {
		t.Fatalf("SetCode(en) 之后当前语言不是英文")
	}
	if got := SetCode("zh"); got != LangZh {
		t.Fatalf("SetCode(zh) = %q", got)
	}
	if TextNow().QueueTitle != Chinese().QueueTitle {
		t.Fatalf("SetCode(zh) 之后文案表不是中文")
	}
	// auto:非法值与 auto 一样,走系统探测(这里注入的是 en 系统)。
	if got := SetCode("auto"); got != LangEn {
		t.Fatalf("auto 应走探测,SetCode(auto) = %q", got)
	}
	if got := SetCode("klingon"); got != LangEn {
		t.Fatalf("非法值应走探测,SetCode(klingon) = %q", got)
	}
}

func TestOnChangeFiresAndUnsubscribes(t *testing.T) {
	withLCID(t, 0x0409, nil)
	Set(LangZh) // 从确定的 zh 起步
	var mu sync.Mutex
	hits := 0
	stop := OnChange(func(Lang) {
		mu.Lock()
		hits++
		mu.Unlock()
	})
	Set(LangEn)
	Set(LangEn) // 同值不重复通知
	mu.Lock()
	got := hits
	mu.Unlock()
	if got != 1 {
		stop()
		t.Fatalf("切到 en 应通知 1 次,实得 %d", got)
	}
	stop()
	Set(LangZh)
	mu.Lock()
	got = hits
	mu.Unlock()
	if got != 1 {
		t.Fatalf("注销后不该再通知,实得 %d", got)
	}
}

func TestConcurrentReadWrite(t *testing.T) {
	withLCID(t, 0x0409, nil)
	t.Cleanup(func() { Set(LangZh) })
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for range 50 {
				if i%2 == 0 {
					SetCode("en")
				} else {
					SetCode("zh")
				}
				_ = TextNow().QueueTitle
				_ = Current()
			}
		}(i)
	}
	wg.Wait()
}
