package style

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTitleSizeOrDefault(t *testing.T) {
	if got := (Options{}).TitleSizeOrDefault(); got != defaultTitleSize {
		t.Errorf("未指定时应使用默认字号 %q, got %q", defaultTitleSize, got)
	}
	if got := (Options{TitleSize: "2.4"}).TitleSizeOrDefault(); got != "2.4" {
		t.Errorf("TitleSizeOrDefault = %q, 期望 2.4", got)
	}
}

func TestEpubCSSTemplate(t *testing.T) {
	o := Options{
		Align:      "left",
		Bottom:     "2em",
		Indent:     3,
		TitleSize:  "2.4",
		LineHeight: "1.8rem",
		FontFamily: EmbeddedFontFamily,
	}
	css := o.EpubCSS()

	for _, want := range []string{
		"text-align: left",
		"font-size: 2.4em",
		"margin-bottom: 2em",
		"text-indent: 3em",
		"line-height: 1.8rem;",
		"font-family: \"embedfont\";",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("epub 样式缺少 %q:\n%s", want, css)
		}
	}
	// 占位符必须全部代入,否则会把 %s 写进电子书
	if strings.Contains(css, "%s") {
		t.Error("epub 样式里仍有未替换的占位符")
	}
}

func TestAzw3CSSAndTitleTag(t *testing.T) {
	o := Options{Align: "center", Bottom: "1em", Indent: 2}
	css := o.Azw3CSS()
	if !strings.Contains(css, ".title {text-align: center}") || !strings.Contains(css, "text-indent: 2em") {
		t.Errorf("azw3 样式不符合预期:\n%s", css)
	}
	if strings.Contains(css, "%s") {
		t.Error("azw3 样式里仍有未替换的占位符")
	}
	if got := o.Azw3TitleTag(); got != `<h3 style="text-align:center;">` {
		t.Errorf("Azw3TitleTag = %q", got)
	}
}

// 回归测试:用户自定义 CSS 里的 %(如 width: 100%)以前会被当成格式动词破坏。
func TestFinalizeKeepsPercentInCustomCSS(t *testing.T) {
	o := Options{CustomCSS: ".content { width: 100%; color: red }"}
	got, err := o.Finalize(o.EpubCSS())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "width: 100%") {
		t.Errorf("用户 CSS 被破坏:\n%s", got)
	}
	if strings.Contains(got, "%!") {
		t.Errorf("出现格式化残留(说明用户 CSS 进了 fmt):\n%s", got)
	}
	if !strings.HasPrefix(got, o.EpubCSS()) {
		t.Error("用户 CSS 应追加在默认样式之后")
	}
}

func TestFinalizeWithoutCustomCSSReturnsBase(t *testing.T) {
	got, err := (Options{}).Finalize("base-css")
	if err != nil {
		t.Fatal(err)
	}
	if got != "base-css" {
		t.Errorf("未配置自定义 CSS 时应原样返回, got %q", got)
	}
}

func TestFinalizeCustomCSSFileWinsAndKeepsPercent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "custom.css")
	if err := os.WriteFile(path, []byte("h3.title { width: 50% } /* FILE-MARKER */"), 0o600); err != nil {
		t.Fatal(err)
	}
	o := Options{CustomCSS: "INLINE", CustomCSSFile: path}
	got, err := o.Finalize("base")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "FILE-MARKER") || strings.Contains(got, "INLINE") {
		t.Errorf("应优先使用文件内容: %q", got)
	}
	if !strings.Contains(got, "width: 50%") {
		t.Errorf("文件里的 %% 被破坏: %q", got)
	}
}

func TestFinalizeMissingCustomCSSFileReturnsError(t *testing.T) {
	o := Options{CustomCSSFile: filepath.Join(t.TempDir(), "没有这个文件.css")}
	if _, err := o.Finalize("base"); err == nil {
		t.Fatal("自定义 CSS 文件不存在时必须报错,不能静默产出没有样式的书")
	}
}

func TestFontFace(t *testing.T) {
	got := (Options{}).FontFace("font/abc.ttf")
	if !strings.Contains(got, "@font-face") || !strings.Contains(got, `url(font/abc.ttf)`) {
		t.Errorf("@font-face 规则不符合预期:\n%s", got)
	}
}
