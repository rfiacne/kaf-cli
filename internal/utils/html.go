package utils

import (
	"bytes"
	"strings"
)

const (
	htmlPStart = `<p class="content">`
	htmlPEnd   = "</p>"
)

// AddPart 把一行正文包成段落。
// 以 == 、** 、-- 、// 结尾的行视为分隔线,直接写入正文不包段落。
func AddPart(buff *bytes.Buffer, content string) {
	if strings.HasSuffix(content, "==") ||
		strings.HasSuffix(content, "**") ||
		strings.HasSuffix(content, "--") ||
		strings.HasSuffix(content, "//") {
		buff.WriteString(content)
		return
	}
	buff.WriteString(htmlPStart)
	buff.WriteString(content)
	buff.WriteString(htmlPEnd)
}
