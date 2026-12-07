package utils

import (
	"os"
	"strings"
	"unicode"
	"unicode/utf8"
)

// IsExists 判断路径是否存在。只有 stat 出现"不存在"以外的错误时才返回 error。
func IsExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

// maxFileNameBytes 是生成文件名的字节预算。文件系统普遍把单个路径成分限制在
// 255 字节(扩展名另算),而按字符数截断对 emoji 这种 4 字节字符不设防:
// 80 个 emoji 就是 320 字节,落盘时直接 ENAMETOOLONG。
const maxFileNameBytes = 200

// SanitizeFileName 把任意字符串转换成可安全用作文件名的形式:
// 替换路径分隔符等跨平台非法字符、折叠空白、截断超长内容。
// 清理后为空时返回 fallback。
func SanitizeFileName(name, fallback string) string {
	var b strings.Builder
	for _, r := range name {
		switch {
		case r == '/' || r == '\\' || r == ':' || r == '*' ||
			r == '?' || r == '"' || r == '<' || r == '>' || r == '|':
			b.WriteRune('_')
		case unicode.IsSpace(r):
			// 空白统一成一个空格,后面再折叠
			b.WriteRune(' ')
		case unicode.IsControl(r):
			b.WriteRune('_')
		default:
			b.WriteRune(r)
		}
	}

	result := strings.Join(strings.Fields(b.String()), " ")
	result = strings.Trim(result, ". ")

	if len(result) > maxFileNameBytes {
		result = strings.Trim(truncateBytes(result, maxFileNameBytes), ". ")
	}
	if result == "" {
		return fallback
	}
	return result
}

// truncateBytes 把字符串截到 budget 字节以内,并且只在 UTF-8 字符边界上切,
// 不会把一个多字节字符砍成半个乱码。
func truncateBytes(s string, budget int) string {
	if len(s) <= budget {
		return s
	}
	cut := budget
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut]
}
