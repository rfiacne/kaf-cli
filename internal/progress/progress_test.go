package progress

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestPrinterWritesToInjectedWriter(t *testing.T) {
	var buf bytes.Buffer
	p := New(&buf)
	p.Printf("章节 %d", 3)
	p.Println("完成")

	got := buf.String()
	if !strings.Contains(got, "章节 3\n") || !strings.Contains(got, "完成\n") {
		t.Errorf("输出不符合预期: %q", got)
	}
}

// 回归测试:stdio 型 mcp 服务的 stdout 承载 JSON-RPC 帧,
// Nop 必须一个字都不写。
func TestNopDiscards(_ *testing.T) {
	p := Nop()
	p.Printf("%s", "不该出现")
	p.Println("也不该出现")
}

func TestNilPrinterIsSafe(t *testing.T) {
	var p *Printer
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("nil Printer 不应 panic: %v", r)
		}
	}()
	p.Printf("x")
	p.Println("y")
	if p.Raw() == nil {
		t.Error("nil Printer 的 Raw 应返回可用的 writer")
	}
}

// Raw 给外部命令用:必须是一个可写的 io.Writer。
func TestRawIsWritable(t *testing.T) {
	var buf bytes.Buffer
	p := New(&buf)
	w := p.Raw()
	if _, err := w.Write([]byte("kindlegen 输出")); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "kindlegen 输出") {
		t.Errorf("Raw 的输出没有进入注入的 writer: %q", buf.String())
	}

	var nilPrinter *Printer
	if _, err := nilPrinter.Raw().Write([]byte("x")); err != nil {
		t.Errorf("nil Printer 的 Raw 应可写(io.Discard): %v", err)
	}
}

// failingWriter 模拟输出管道被关闭的情况。
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("broken pipe") }

func TestPrinterSurvivesWriteErrors(t *testing.T) {
	p := New(failingWriter{})
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("输出目标出错时不应 panic: %v", r)
		}
	}()
	p.Printf("x")
	p.Println("y")
}
