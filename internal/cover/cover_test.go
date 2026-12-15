package cover

import (
	"strings"
	"testing"

	"github.com/ystyle/kaf-cli/internal/utils"
)

// 回归测试:旧实现直接取 colors[i],`-cover-orly-color 99` 会 panic
// (runtime error: index out of range [99] with length 17)。
func TestPickColorNeverPanics(t *testing.T) {
	inputs := []string{"", " ", "99", "-1", "0", "abc", "999999999999999999999", "1e5", "#fff"}
	for _, in := range inputs {
		t.Run(in, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("pickColor(%q) panic: %v", in, r)
				}
			}()
			if got := pickColor(in); got == "" {
				t.Errorf("pickColor(%q) 返回了空颜色", in)
			}
		})
	}
}

func TestPickColor(t *testing.T) {
	if got := pickColor("#ff8800"); got != "#ff8800" {
		t.Errorf("hex 颜色应原样透传, got %q", got)
	}
	if got := pickColor("1"); got != colors[1] {
		t.Errorf("序号 1 = %q, 期望 %q", got, colors[1])
	}
	if got := pickColor("16"); got != colors[16] {
		t.Errorf("序号 16 = %q, 期望 %q", got, colors[16])
	}
}

// 非法序号必须回落到合法颜色,而不是越界或空值。
func TestPickColorInvalidFallsBackToPalette(t *testing.T) {
	inList := func(v string) bool {
		for _, c := range colors {
			if c == v {
				return true
			}
		}
		return false
	}
	for _, in := range []string{"", "99", "-3", "0", "文字"} {
		got := pickColor(in)
		if !inList(got) {
			t.Errorf("pickColor(%q) = %q, 不在调色板内", in, got)
		}
	}
}

func TestParseInt(t *testing.T) {
	tests := []struct {
		in   string
		want int
	}{
		{"12", 12},
		{"-3", -3},
		{"1,000", 1000},
		{" 7 ", 0}, // 不去空格,解析失败返回 0
		{"", 0},
		{"abc", 0},
		{"99999999999999999999", 0}, // 超范围按 0 处理,交给上层回落逻辑
	}
	for _, tt := range tests {
		if got := parseInt(tt.in); got != tt.want {
			t.Errorf("parseInt(%q) = %d, 期望 %d", tt.in, got, tt.want)
		}
	}
}

func TestSanitizeCoverFileName(t *testing.T) {
	// 书名里的路径分隔符不能带进临时目录的文件名。
	got := utils.SanitizeFileName(`/../evil`, "cover")
	if strings.ContainsAny(got, `/\`) {
		t.Errorf("封面文件名仍含路径分隔符: %q", got)
	}
}
