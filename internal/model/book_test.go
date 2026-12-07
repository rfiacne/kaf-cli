package model

import (
	"bytes"
	"strings"
	"testing"
)

func TestSectionCount(t *testing.T) {
	tests := []struct {
		name string
		in   []Section
		want int
	}{
		{"空列表", nil, 0},
		{"扁平章节", []Section{{}, {}}, 2},
		{"卷下挂子章节", []Section{{Sections: []Section{{}, {}}}}, 3},
		{"混合", []Section{
			{Sections: []Section{{}, {}, {}}},
			{},
			{Sections: []Section{{}}},
		}, 7}, // (1+3) + 1 + (1+1)
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SectionCount(tt.in); got != tt.want {
				t.Errorf("SectionCount = %d, 期望 %d", got, tt.want)
			}
		})
	}
}

func TestSetDefaultFillsZeroValues(t *testing.T) {
	// 默认值可以由环境变量覆盖,测试里先固定住,避免受开发者机器影响。
	t.Setenv("KAF_CLI_ALIGN", "")
	t.Setenv("KAF_CLI_LANG", "")
	t.Setenv("KAF_CLI_FORMAT", "")

	book := Book{Filename: "a.txt"}
	SetDefault(&book)

	if book.Match != DefaultMatchTips {
		t.Errorf("Match 未填默认值")
	}
	if book.VolumeMatch != VolumeMatch {
		t.Errorf("VolumeMatch 未填默认值")
	}
	if book.Author != "YSTYLE" {
		t.Errorf("Author = %q", book.Author)
	}
	if book.UnknownTitle != "章节正文" {
		t.Errorf("UnknownTitle = %q", book.UnknownTitle)
	}
	if book.Max != 35 || book.Indent != 2 {
		t.Errorf("Max/Indent = %d/%d, 期望 35/2", book.Max, book.Indent)
	}
	if book.Align != "center" {
		t.Errorf("Align = %q", book.Align)
	}
	if book.Bottom != "1em" {
		t.Errorf("Bottom = %q", book.Bottom)
	}
	if book.Lang != "zh" {
		t.Errorf("Lang = %q", book.Lang)
	}
	if book.Format != "all" {
		t.Errorf("Format = %q", book.Format)
	}
	if book.CoverOrlyIdx != -1 {
		t.Errorf("CoverOrlyIdx = %d, 期望 -1(随机)", book.CoverOrlyIdx)
	}
	if book.ExclusionPattern != DefaultExclusion {
		t.Errorf("ExclusionPattern 未填默认值")
	}
}

func TestSetDefaultRespectsUserValuesAndEnv(t *testing.T) {
	t.Setenv("KAF_CLI_ALIGN", "left")
	t.Setenv("KAF_CLI_FORMAT", "epub")

	book := Book{Align: "right", Max: 10}
	SetDefault(&book)

	if book.Align != "right" {
		t.Errorf("用户设置的 Align 被覆盖成 %q", book.Align)
	}
	if book.Max != 10 {
		t.Errorf("用户设置的 Max 被覆盖成 %d", book.Max)
	}
	if book.Format != "epub" {
		t.Errorf("KAF_CLI_FORMAT 未生效: %q", book.Format)
	}
}

// CoverOrlyIdx 用 0 表示"随机第 0 张",而零值也是 0:SetDefault 用
// DefaultInt 会把显式的 0 变成 -1。这里记录当前行为,避免无声改变。
func TestSetDefaultCoverOrlyIdxZeroBecomesRandom(t *testing.T) {
	book := Book{CoverOrlyIdx: 0}
	SetDefault(&book)
	if book.CoverOrlyIdx != -1 {
		t.Errorf("CoverOrlyIdx = %d, 期望 -1", book.CoverOrlyIdx)
	}
}

func TestSetDefaultNormalizesCoverNone(t *testing.T) {
	for _, value := range []string{"none", "None", "NONE"} {
		book := Book{Cover: value}
		SetDefault(&book)
		if book.Cover != "" {
			t.Errorf("Cover = %q 应归一化为空字符串, 实际 %q", value, book.Cover)
		}
	}

	book := Book{Cover: "my.png"}
	SetDefault(&book)
	if book.Cover != "my.png" {
		t.Errorf("本地封面路径不应被修改, 实际 %q", book.Cover)
	}
}

func TestStyleOptions(t *testing.T) {
	book := Book{
		Align:         "left",
		Bottom:        "2em",
		Indent:        4,
		TitleSize:     "2.2",
		LineHeight:    "1.6rem",
		CustomCSS:     ".a{}",
		CustomCSSFile: "/tmp/a.css",
	}
	o := book.StyleOptions()
	if o.Align != "left" || o.Bottom != "2em" || o.Indent != 4 ||
		o.TitleSize != "2.2" || o.LineHeight != "1.6rem" ||
		o.CustomCSS != ".a{}" || o.CustomCSSFile != "/tmp/a.css" {
		t.Errorf("StyleOptions 漏传字段: %+v", o)
	}
}

func TestPrintWithoutPrinterIsSilent(t *testing.T) {
	book := Book{}
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("未设置 Printer 时不应 panic: %v", r)
		}
	}()
	book.Print("进度信息")
}

func TestWriteInfo(t *testing.T) {
	book := Book{
		Bookname:    "测试书",
		Author:      "作者",
		Lang:        "zh",
		Match:       "第.{1,8}章",
		VolumeMatch: VolumeMatch,
		Format:      "epub",
		Version:     "v9.9.9",
	}
	var buf bytes.Buffer
	if err := book.WriteInfo(&buf); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{"测试书", "作者", "v9.9.9", "epub"} {
		if !strings.Contains(out, want) {
			t.Errorf("转换信息缺少 %q:\n%s", want, out)
		}
	}
}

func TestNewBookSimple(t *testing.T) {
	t.Setenv("KAF_CLI_ALIGN", "")
	t.Setenv("KAF_CLI_LANG", "")
	t.Setenv("KAF_CLI_FORMAT", "")

	book, err := NewBookSimple("a.txt")
	if err != nil {
		t.Fatal(err)
	}
	if book.Filename != "a.txt" {
		t.Errorf("Filename = %q", book.Filename)
	}
	if book.Format != "all" || book.Lang != "zh" {
		t.Errorf("未套用默认配置: %+v", book)
	}
}
