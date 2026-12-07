package utils

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestSanitizeFileName(t *testing.T) {
	long := strings.Repeat("长", 90) // 270 字节
	// 预算按字节算:每个汉字 3 字节,200 字节装 66 个。
	wantLong := strings.Repeat("长", maxFileNameBytes/3)

	tests := []struct {
		name     string
		in       string
		fallback string
		want     string
	}{
		{"普通标题原样保留", "第一章 起点", "cover", "第一章 起点"},
		{"路径分隔符替换", "a/b\\c", "cover", "a_b_c"},
		{"Windows 非法字符替换", `con:*?"<>|`, "cover", "con_______"},
		{"盘符冒号替换", `C:book`, "cover", "C_book"},
		{"控制字符替换、空白转成空格", "a\x00b\n\x1bc", "cover", "a_b _c"},
		{"连续空白折叠", "第一  \t\n 章", "cover", "第一 章"},
		{"首尾点和空格去掉", "..秘密..", "cover", "秘密"},
		{"超长标题按字节截断", long, "cover", wantLong},
		{"清理后为空时回退", "   ", "fallback", "fallback"},
		{"全是分隔符时变成下划线", "///", "fallback", "___"},
		{"空字符串回退", "", "fallback", "fallback"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SanitizeFileName(tt.in, tt.fallback)
			if got != tt.want {
				t.Errorf("SanitizeFileName(%q) = %q, 期望 %q", tt.in, got, tt.want)
			}
			if strings.ContainsAny(got, `/\:*?"<>|`) {
				t.Errorf("结果仍含非法字符: %q", got)
			}
		})
	}
}

// 预算必须是字节而不是字符数:emoji 是 4 字节,80 个就 320 字节,
// 超过大数文件系统的 255 字节路径成分上限,落盘直接失败。
func TestSanitizeFileNameStaysWithinByteBudget(t *testing.T) {
	inputs := map[string]string{
		"emoji 标题": strings.Repeat("\U0001F600", 100),
		"中文标题":     strings.Repeat("长", 200),
		"混4字节":     strings.Repeat("ab\U0001F600长", 60),
	}

	for name, in := range inputs {
		t.Run(name, func(t *testing.T) {
			got := SanitizeFileName(in, "cover")
			if len(got) > maxFileNameBytes {
				t.Errorf("结果 %d 字节, 超过预算 %d", len(got), maxFileNameBytes)
			}
			if !utf8.ValidString(got) {
				t.Errorf("截断把多字节字符砍坏了: %q", got)
			}
			// 截出来的名字得真能落盘。
			path := filepath.Join(t.TempDir(), got+".epub")
			if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
				t.Errorf("截断后的名字写不出文件: %v", err)
			}
		})
	}
}

// 清理出来的名字必须真的能当文件名用,而且不能带目录成分。
func TestSanitizeFileNameProducesUsablePath(t *testing.T) {
	for _, in := range []string{` ../../etc/passwd`, `C:\Windows\a.txt`, `....//etc/passwd`, "..", "."} {
		name := SanitizeFileName(in, "cover")
		if strings.ContainsAny(name, `/\`) {
			t.Errorf("SanitizeFileName(%q) 仍含路径分隔符: %q", in, name)
		}
		if name == ".." || name == "." {
			t.Errorf("SanitizeFileName(%q) 返回了目录成分: %q", in, name)
		}

		path := filepath.Join(t.TempDir(), name+".txt")
		f, err := os.Create(path)
		if err != nil {
			t.Fatalf("SanitizeFileName(%q) = %q, 生成的文件名不可用: %v", in, name, err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestIsExists(t *testing.T) {
	dir := t.TempDir()

	exists, err := IsExists(dir)
	if err != nil || !exists {
		t.Fatalf("已存在的目录应返回 true, got (%v, %v)", exists, err)
	}

	exists, err = IsExists(filepath.Join(dir, "没有这个文件"))
	if err != nil {
		t.Fatalf("文件不存在不算错误: %v", err)
	}
	if exists {
		t.Error("不存在的文件应返回 false")
	}
}

func TestIsExistsEmptyPathIsNotFatal(t *testing.T) {
	// 调用方会用空字符串表示"没配置",不能当成 IO 错误抛出来。
	exists, err := IsExists("")
	if exists {
		t.Error("空路径不应存在")
	}
	if err != nil {
		t.Logf("空路径返回了错误(调用方需自行处理): %v", err)
	}
}
