package core

import (
	"bytes"
	"strings"
)

const (
	htmlPStart = `<p class="content">`
	htmlPEnd   = "</p>"
)

// addPart 把一行正文包成段落。
// 以 == 、** 、-- 、// 结尾的行视为分隔线,直接写入正文不包段落。
func addPart(buff *bytes.Buffer, content string) {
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

// addPartBytes 与 addPart 同义,直接写字节以避开无标签正文行的字符串分配。
func addPartBytes(buff *bytes.Buffer, content []byte) {
	if len(content) >= 2 {
		tail := content[len(content)-2:]
		if (tail[0] == '=' && tail[1] == '=') ||
			(tail[0] == '*' && tail[1] == '*') ||
			(tail[0] == '-' && tail[1] == '-') ||
			(tail[0] == '/' && tail[1] == '/') {
			buff.Write(content)
			return
		}
	}
	buff.WriteString(htmlPStart)
	buff.Write(content)
	buff.WriteString(htmlPEnd)
}
