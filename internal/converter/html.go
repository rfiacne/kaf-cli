package converter

import "strings"

// escapeHTMLText 把纯文本转成可以安全放进 XHTML 文本节点的形式。
//
// 章节标题在模型里保持原文:它除了拼进正文 HTML,还要作为电子书目录
// (nav.xhtml / toc.ncx / package.opf)的文本来源,而目录由生成方自己转义一次。
// 要是在解析阶段就转义,目录里会出现 &amp;lt; 这种显示乱码;
// 要是在这里漏掉,正文里的裸 & 和裸 < 会产出不合法的 XHTML。
// 所以转义只发生在"直接拼进 HTML"的这一层。
//
// & 必须最先替换,否则会把随后产生的 &lt; 再转一次。
func escapeHTMLText(s string) string {
	if !strings.ContainsAny(s, "&<>") {
		return s
	}
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	return strings.ReplaceAll(s, ">", "&gt;")
}
