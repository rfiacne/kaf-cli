package utils

import "strings"

// supportedLangs 是允许写进电子书元数据的语言标签,
// 取值与 CLI 的 -lang 和 MCP 的 lang 参数保持一致。
var supportedLangs = map[string]struct{}{
	"en": {},
	"de": {},
	"fr": {},
	"it": {},
	"es": {},
	"zh": {},
	"ja": {},
	"pt": {},
	"ru": {},
	"nl": {},
}

// DefaultLang 是语言标签非法时使用的回退值。
const DefaultLang = "en"

// ParseLang 校验语言标签。空值或不在支持列表内的标签一律回退到 en,
// 避免把非法值写进 epub/azw3 元数据。大小写和首尾空格不敏感。
func ParseLang(lang string) string {
	lang = strings.ToLower(strings.TrimSpace(lang))
	if _, ok := supportedLangs[lang]; ok {
		return lang
	}
	return DefaultLang
}
