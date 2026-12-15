package settings

import (
	"encoding/json"
	"strings"
	"testing"
)

// 标签与内部值一一对应,顺序也钉住——界面上的下拉框就是这些顺序。
func TestLabelValueTables(t *testing.T) {
	// 「自动」对应空串,交给核心库探测编码。
	if got := EncodingValue(EncAuto); got != "" {
		t.Errorf("EncodingValue(自动) = %q,想要空串", got)
	}
	if got := EncodingValue(EncGB180); got != "gb18030" {
		t.Errorf("GB18030 = %q,想要 gb18030", got)
	}
	if got := EncodingValue(EncUTF8); got != "utf-8" {
		t.Errorf("UTF-8 = %q,想要 utf-8", got)
	}
	if got := LangValue(LangZhTW); got != "zh-TW" {
		t.Errorf("繁体 = %q,想要 zh-TW", got)
	}
	if got := LangValue(LangEnglish); got != "en" {
		t.Errorf("英文 = %q,想要 en", got)
	}
	if got := LangValue(LangZh); got != "zh" {
		t.Errorf("简体 = %q,想要 zh", got)
	}
	// Render/InitialValues 依赖这三个标签逐字不变。
	if CoverLabel("orly") != CoverOrly || CoverLabel("none") != CoverNone || CoverLabel("cover.png") != CoverAuto {
		t.Errorf("封面反向换算变了: %q / %q / %q",
			CoverLabel("orly"), CoverLabel("none"), CoverLabel("cover.png"))
	}
	if CoverValue(CoverOrly) != "orly" || CoverValue(CoverNone) != "none" || CoverValue(CoverAuto) != "cover.png" {
		t.Errorf("封面正向换算变了")
	}
}

// 三个勾上输出几个;一个都没勾就回退 epub,和 CLI 保持一致。
func TestFormatList(t *testing.T) {
	if got := FormatList(true, false, true); got != "epub,mobi" {
		t.Errorf("FormatList = %q,想要 epub,mobi", got)
	}
	if got := FormatList(false, false, false); got != "epub" {
		t.Errorf("一个都没勾 = %q,想要兜底 epub", got)
	}
}

// 随机封面在界面上叫「随机」,内部是 -1;其它数字原样透传。
func TestOrlyIdxRoundTrip(t *testing.T) {
	if got := OrlyIdxValue(OrlyRandom); got != -1 {
		t.Errorf("随机 = %d,想要 -1", got)
	}
	if got := OrlyIdxValue("3"); got != 3 {
		t.Errorf("3 = %d", got)
	}
	if got := OrlyIdxLabel(-1); got != OrlyRandom {
		t.Errorf("-1 的标签 = %q,想要 %q", got, OrlyRandom)
	}
	if got := OrlyIdxLabel(7); got != "7" {
		t.Errorf("7 的标签 = %q", got)
	}
	// 下拉框的第一个选项必须是「随机」,OrlyIdxs 的第一个元素对应它。
	if OrlyIdxs()[0] != OrlyRandom {
		t.Errorf("封面编号列表第一项 = %q,想要 %q", OrlyIdxs()[0], OrlyRandom)
	}
}

func TestOrDefaultAndUintOr(t *testing.T) {
	if got := orDefault("", "center"); got != "center" {
		t.Errorf("orDefault 空串 = %q", got)
	}
	if got := orDefault("left", "center"); got != "left" {
		t.Errorf("orDefault 非空 = %q", got)
	}
	if got := uintOr("", 2); got != 2 {
		t.Errorf("uintOr(空,2) = %d", got)
	}
	if got := uintOr("4", 2); got != 4 {
		t.Errorf("uintOr(4,2) = %d", got)
	}
}

// 缩进下拉是 0..6 的字数,默认值只有 2,顺序不能漂。
func TestIndentsOptions(t *testing.T) {
	if got := Indents(); len(got) != 7 || got[0] != "0" || got[2] != "2" {
		t.Errorf("Indents() = %v,想要 0..6", got)
	}
	// 封面编号:随机 + 0..41,共 43 项。
	if got := OrlyIdxs(); len(got) != 43 || got[0] != OrlyRandom || got[42] != "41" {
		t.Errorf("OrlyIdxs() = %d 项,首项 %q,想要 43 项、首项 %q", len(got), got[0], OrlyRandom)
	}
	// 语种/编码下拉的顺序也是界面顺序,钉住。
	if len(Langs) != 3 || Langs[0] != LangZh {
		t.Errorf("Langs = %v", Langs)
	}
	if len(Encodings) != 5 || Encodings[0] != EncAuto {
		t.Errorf("Encodings = %v", Encodings)
	}
	if len(Covers) != 3 || Covers[0] != CoverAuto {
		t.Errorf("Covers = %v", Covers)
	}
}

// prefs 文件是用户机器上的存量数据:键名一个都不能改,布尔项 false 也要照写
// (恢复时布尔不该跳过)。这里拿字段全集钉一份 golden JSON。
func TestPrefsGoldenJSON(t *testing.T) {
	raw, err := json.Marshal(Prefs{
		OutDir: "out", Lang: "zh", Encoding: "gb18030",
		Epub: true, Azw3: true, Mobi: true,
		Match: "m", VolMatch: "v", Exclude: "x", Unknown: "u",
		Separate: true, Tips: true,
		Cover: "auto", OrlyColor: "c", OrlyIdx: "r",
		Align: "a", Indent: "i", Bottom: "b", LineHeight: "l", TitleSize: "t",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"outDir":"out","lang":"zh","encoding":"gb18030","epub":true,"azw3":true,"mobi":true,` +
		`"match":"m","volMatch":"v","exclude":"x","unknown":"u","separate":true,"tips":true,` +
		`"cover":"auto","orlyColor":"c","orlyIdx":"r","align":"a","indent":"i",` +
		`"bottom":"b","lineHeight":"l","titleSize":"t"}`
	if string(raw) != want {
		t.Errorf("prefs JSON 变了:\n got %s\nwant %s", raw, want)
	}
	// false 也要写出去:读回来时布尔项不走「空串跳过」。
	if raw2, err := json.Marshal(Prefs{}); err != nil || !strings.Contains(string(raw2), `"epub":false`) {
		t.Errorf("空 Prefs 的 JSON = %s (err %v),想要显式的 epub:false", raw2, err)
	}
}

// Prefs() 抄出来的字段要和表单值一一对上(书相关的字段不在 prefs 里)。
func TestValuesPrefsFields(t *testing.T) {
	v := InitialValues(`D:\books\test.txt`)
	v.Align = "right"
	v.TitleSize = "1.35rem"
	p := v.Prefs()
	if p.OutDir != v.Out || p.Lang != v.Lang || p.Encoding != v.Encoding {
		t.Errorf("prefs 头三项对不上: %+v", p)
	}
	if p.Align != "right" || p.TitleSize != "1.35rem" {
		t.Errorf("改过的字段没抄进去: %+v", p)
	}
	if p.Epub != v.Epub || p.Tips != v.Tips {
		t.Errorf("布尔项没抄进去: %+v", p)
	}
}

// ApplyPrefs:字符串空串跳过(沿用默认),布尔照盖。
func TestApplyPrefsSemantics(t *testing.T) {
	base := Values{Out: "默认目录", Lang: "zh", Align: "center", Epub: true, Tips: true}
	got := ApplyPrefs(base, Prefs{OutDir: "", Lang: "en", Align: "left", Epub: false, Mobi: true})
	if got.Out != "默认目录" {
		t.Errorf("空 outDir 盖掉了默认目录: %q", got.Out)
	}
	if got.Lang != "en" || got.Align != "left" {
		t.Errorf("非空字符串没盖上: %+v", got)
	}
	if got.Epub != false || !got.Mobi {
		t.Errorf("布尔没照盖: epub=%v mobi=%v", got.Epub, got.Mobi)
	}
	// ApplyPrefs 不碰 prefs 之外的字段。
	b2 := Values{Bookname: "书名", CoverFile: `C:\cover.png`, CSSFile: "c.css", Author: "作者"}
	if out := ApplyPrefs(b2, Prefs{Lang: "en"}); out.Bookname != "书名" || out.CoverFile != `C:\cover.png` || out.CSSFile != "c.css" || out.Author != "作者" {
		t.Errorf("ApplyPrefs 动了 prefs 之外的字段: %+v", out)
	}
}
