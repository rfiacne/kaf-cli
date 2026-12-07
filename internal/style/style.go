// Package style 负责组装写进电子书的 CSS。
//
// 默认样式模板里带 %s 占位符,必须先套用占位符再拼接用户自定义 CSS,
// 否则用户 CSS 中的 %(例如 width: 100%)会被当成格式动词破坏样式。
package style

import (
	"fmt"
	"os"
	"strings"
)

// 各格式的默认样式模板。
const (
	// EpubCSS 的 %s 依次是:标题对齐、标题字号、段落间距、缩进字数、额外声明。
	EpubCSS = `
            h2.volume {
                text-align: center;
                font-size: 2.2em;
                margin: 1.5em 0 1em 0;
                padding: 0.5em 0;
                border-top: 3px double #666;
                border-bottom: 3px double #666;
                background: linear-gradient(to bottom, #f9f9f9, #ffffff);
                font-weight: bold;
            }
            h3.title {
                text-align: %s;
                font-size: %sem;
                margin: 1em 0;
            }
            h3.title span.chapter-number {
                display: block;
                font-size: 0.65em;
            }
            .content { margin-bottom: %s; text-indent: %dem; %s }
        `
	// Azw3CSS 的 %s 依次是:标题对齐、段落间距、缩进字数、额外声明。
	Azw3CSS = `
            .title {text-align: %s}
            .content { margin-bottom: %s; text-indent: %dem; %s }
        `
	// Azw3TitleTag 是 azw3 章节标题的内联样式标签,%s 为标题对齐方式。
	Azw3TitleTag = `<h3 style="text-align:%s;">`
	// FontFaceCSS 是 epub 嵌入字体时追加的 @font-face 规则,%s 为字体文件路径。
	FontFaceCSS = `
@font-face {
  font-family: %s;
  src: url(%s) format('truetype');
}
`
	// EmbeddedFontFamily 是嵌入字体后正文使用的字体族名。
	EmbeddedFontFamily = `"embedfont"`
)

// defaultTitleSize 是 TitleSize 未指定时的标题字号(单位 rem)。
const defaultTitleSize = "1.8"

// Options 描述一本书的正文与标题样式参数。
type Options struct {
	Align         string // 标题对齐方式
	Bottom        string // 段落间距
	Indent        uint   // 段落缩进字数
	TitleSize     string // 标题字号数值(不含单位),空值使用 1.8
	LineHeight    string // 行高,空值表示不设置
	FontFamily    string // 正文字体族,空值表示不设置(嵌入字体成功后填入)
	CustomCSS     string // 用户自定义 CSS 原文
	CustomCSSFile string // 用户自定义 CSS 文件路径,优先于 CustomCSS
}

// TitleSizeOrDefault 返回标题字号的数值部分,未指定时使用默认值。
func (o Options) TitleSizeOrDefault() string {
	if o.TitleSize == "" {
		return defaultTitleSize
	}
	return o.TitleSize
}

// extra 返回追加到正文规则的额外声明。
func (o Options) extra() string {
	var b strings.Builder
	if o.LineHeight != "" {
		fmt.Fprintf(&b, "line-height: %s;", o.LineHeight)
	}
	if o.FontFamily != "" {
		fmt.Fprintf(&b, "font-family: %s;", o.FontFamily)
	}
	return b.String()
}

// EpubCSS 返回 epub 的默认正文样式(已代入全部占位符,不含用户自定义部分)。
func (o Options) EpubCSS() string {
	return fmt.Sprintf(EpubCSS, o.Align, o.TitleSizeOrDefault(), o.Bottom, o.Indent, o.extra())
}

// Azw3CSS 返回 azw3 的默认正文样式(已代入全部占位符,不含用户自定义部分)。
func (o Options) Azw3CSS() string {
	return fmt.Sprintf(Azw3CSS, o.Align, o.Bottom, o.Indent, o.extra())
}

// Azw3TitleTag 返回套用了标题样式的标签模板。
func (o Options) Azw3TitleTag() string {
	return fmt.Sprintf(Azw3TitleTag, o.Align)
}

// FontFace 返回嵌入字体的 @font-face 规则。
func (o Options) FontFace(fontPath string) string {
	return fmt.Sprintf(FontFaceCSS, EmbeddedFontFamily, fontPath)
}

// Finalize 把基础样式与用户自定义 CSS 按原文拼接。
// 自定义内容可以来自文件(优先)或内联字段,未配置时原样返回 base。
func (o Options) Finalize(base string) (string, error) {
	custom, err := o.customCSS()
	if err != nil {
		return "", err
	}
	if custom == "" {
		return base, nil
	}
	return base + "\n" + custom, nil
}

// customCSS 返回用户自定义 CSS 的原文。
func (o Options) customCSS() (string, error) {
	if o.CustomCSSFile == "" {
		return o.CustomCSS, nil
	}
	bs, err := os.ReadFile(o.CustomCSSFile)
	if err != nil {
		return "", fmt.Errorf("读取自定义CSS文件失败: %w", err)
	}
	return string(bs), nil
}
