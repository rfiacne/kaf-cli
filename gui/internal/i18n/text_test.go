package i18n

import (
	"reflect"
	"testing"
)

// TestTextTablesComplete 钉住 zh/en 两张表的对等性:字段全是字符串、
// 两边都没有零值字段。新加字段漏填任何一边,这里就红。
func TestTextTablesComplete(t *testing.T) {
	zh, en := Chinese(), English()
	zt, et := reflect.TypeOf(zh), reflect.TypeOf(en)
	if zt != et {
		t.Fatalf("两张表类型不同: %v vs %v", zt, et)
	}
	zv, ev := reflect.ValueOf(zh), reflect.ValueOf(en)
	for i := range zt.NumField() {
		f := zt.Field(i)
		if f.Type.Kind() != reflect.String {
			t.Errorf("字段 %s 不是 string(%v),Text 只允许纯字符串字段", f.Name, f.Type)
			continue
		}
		if zv.Field(i).String() == "" {
			t.Errorf("中文字段 %s 没填", f.Name)
		}
		if ev.Field(i).String() == "" {
			t.Errorf("英文字段 %s 没填", f.Name)
		}
	}
	if zt.NumField() < 90 {
		t.Errorf("Text 字段数 %d 少于预期,是不是误删了字段?", zt.NumField())
	}
}

// TestTextLangsDiffer 抽查几组必须真正翻译了的字段(而不是两边同字)。
func TestTextLangsDiffer(t *testing.T) {
	zh, en := Chinese(), English()
	for _, pair := range []struct {
		name   string
		zh, en string
	}{
		{"QueueTitle", zh.QueueTitle, en.QueueTitle},
		{"NavConsole", zh.NavConsole, en.NavConsole},
		{"StDone", zh.StDone, en.StDone},
		{"TrayQuit", zh.TrayQuit, en.TrayQuit},
	} {
		if pair.zh == pair.en {
			t.Errorf("%s 中英文案相同(%q),没翻译", pair.name, pair.zh)
		}
	}
}
