package utils

import (
	"os"
	"strings"
	"unicode"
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

// maxFileNameLen 是生成文件名时保留的最大字符数,
// 用于避免超长书名触发文件系统的文件名长度上限。
const maxFileNameLen = 80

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

	if runes := []rune(result); len(runes) > maxFileNameLen {
		result = strings.Trim(string(runes[:maxFileNameLen]), ". ")
	}
	if result == "" {
		return fallback
	}
	return result
}
