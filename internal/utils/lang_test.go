package utils

import "testing"

func TestParseLang(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"支持的语言原样返回", "zh", "zh"},
		{"全部支持语言", "ja", "ja"},
		{"大写归一", "ZH", "zh"},
		{"首尾空格忽略", "  en ", "en"},
		// 下面这些是历史 bug:旧实现用 strings.Contains 在白名单字符串里
		// 做子串匹配,单字母和拼接值都能蒙混过关。
		{"单字母 n 非法", "n", DefaultLang},
		{"单字母 d 非法", "d", DefaultLang},
		{"单字母 e 非法", "e", DefaultLang},
		{"逗号拼接非法", "ja,pt", DefaultLang},
		{"分号拼接非法", "zh;en", DefaultLang},
		{"子串非法", "zhh", DefaultLang},
		{"空值回退", "", DefaultLang},
		{"完全无关的语言", "klingon", DefaultLang},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParseLang(tt.in); got != tt.want {
				t.Errorf("ParseLang(%q) = %q, 期望 %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestParseLangAlwaysReturnsSupported(t *testing.T) {
	// 任何输入都必须落在白名单里,否则会把非法标签写进电子书元数据。
	for _, in := range []string{"", " ", "ZH", "zh_CN", "zh-CN", "!!!"} {
		got := ParseLang(in)
		if _, ok := supportedLangs[got]; !ok {
			t.Errorf("ParseLang(%q) = %q, 不在支持列表内", in, got)
		}
	}
}
