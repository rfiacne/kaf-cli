package main

import (
	"strconv"
	"strings"
	"testing"
)

// TestRingKeepsWholeLines 盯的是实测踩到的坑:kaf-cli 每次写的都是带行尾换行的
// 整行,旧实现只看切分后的最后一段,遇到换行就当成「还没写完」直接丢掉,
// 日志面板因此永远是空的。
func TestRingKeepsWholeLines(t *testing.T) {
	r := NewRing()
	r.WriteString("加入 2 本。\n")
	if got := r.Value(); got != "加入 2 本。" {
		t.Fatalf("整行输出没进日志,Value() = %q", got)
	}

	r.WriteString("第一行\n第二行\n")
	if got := r.Value(); got != "加入 2 本。\n第一行\n第二行" {
		t.Errorf("多行输出 = %q", got)
	}

	// 进度行用 \r 原地刷新,每刷新一次留一行,这是有意的。
	r.WriteString("进度 50%")
	r.WriteString("\r进度 60%")
	if got := r.Value(); got != "加入 2 本。\n第一行\n第二行\n进度 50%\n进度 60%" {
		t.Errorf("进度行 = %q", got)
	}

	r.Clear()
	if got := r.Value(); got != "" {
		t.Errorf("清空后 = %q,想要空字串", got)
	}
}

// TestRingKeepsOnlyTheNewestLines 确认条数上限生效,旧行不会一直堆着。
func TestRingKeepsOnlyTheNewestLines(t *testing.T) {
	r := NewRing()
	for i := range consoleLines + 5 {
		r.WriteString(strconv.Itoa(i) + "\n")
	}
	if got := len(strings.Split(r.Value(), "\n")); got != consoleLines {
		t.Errorf("日志行数 = %d,想要 %d", got, consoleLines)
	}
	if !strings.HasSuffix(r.Value(), strconv.Itoa(consoleLines+4)) {
		t.Errorf("留下的不是最新的行,末尾 = %q", lastLine(r.Value()))
	}
	if first := strings.Split(r.Value(), "\n")[0]; first != "5" {
		t.Errorf("环形缓冲搬移后最旧一行 = %q, 期望 \"5\"", first)
	}
}
