package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// stdioHarness 用 io.Pipe 驱动真实的 StdioServer,覆盖进程内客户端测不到的
// worker 池、并发写响应和在途请求取消。
type stdioHarness struct {
	t      *testing.T
	in     *io.PipeWriter
	out    *io.PipeReader
	lines  chan string
	done   chan error
	cancel context.CancelFunc
}

func startStdioHarness(t *testing.T, srv *server.MCPServer) *stdioHarness {
	t.Helper()
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()

	stdioSrv := server.NewStdioServer(srv)
	for _, opt := range stdioOptions() {
		opt(stdioSrv)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- stdioSrv.Listen(ctx, inR, outW)
	}()

	lines := make(chan string, 64)
	go func() {
		defer close(lines)
		reader := bufio.NewReader(outR)
		for {
			line, err := reader.ReadString('\n')
			if line != "" {
				lines <- strings.TrimSpace(line)
			}
			if err != nil {
				return
			}
		}
	}()

	h := &stdioHarness{
		t:      t,
		in:     inW,
		out:    outR,
		lines:  lines,
		done:   done,
		cancel: cancel,
	}
	t.Cleanup(h.close)
	return h
}

func (h *stdioHarness) close() {
	h.cancel()
	_ = h.in.Close()
	select {
	case err := <-h.done:
		if err != nil && !errors.Is(err, context.Canceled) {
			h.t.Errorf("stdio server exited with error: %v", err)
		}
	case <-time.After(5 * time.Second):
		h.t.Error("stdio server did not stop")
	}
	_ = h.out.Close()
}

func (h *stdioHarness) send(message any) {
	h.t.Helper()
	bs, err := json.Marshal(message)
	if err != nil {
		h.t.Fatal(err)
	}
	if _, err := h.in.Write(append(bs, '\n')); err != nil {
		h.t.Fatalf("write request failed: %v", err)
	}
}

// waitForID 逐行读取服务端输出:每行必须是完整 JSON,通知帧自动跳过。
func (h *stdioHarness) waitForID(id int, timeout time.Duration) map[string]any {
	h.t.Helper()
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	want := strconv.Itoa(id)
	for {
		select {
		case line, ok := <-h.lines:
			if !ok {
				h.t.Fatal("stdio output closed before response arrived")
			}
			var message map[string]any
			decoder := json.NewDecoder(strings.NewReader(line))
			decoder.UseNumber()
			if err := decoder.Decode(&message); err != nil {
				h.t.Fatalf("invalid JSON frame %q: %v", line, err)
			}
			rawID, ok := message["id"]
			if !ok || rawID == nil {
				continue
			}
			if number, ok := rawID.(json.Number); ok && number.String() == want {
				return message
			}
		case <-deadline.C:
			h.t.Fatalf("timed out waiting for response id %d", id)
		}
	}
}

func (h *stdioHarness) initialize() {
	h.t.Helper()
	h.send(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params": map[string]any{
			"protocolVersion": mcp.LATEST_PROTOCOL_VERSION,
			"capabilities":    map[string]any{},
			"clientInfo":      map[string]any{"name": "stdio-test", "version": "0"},
		},
	})
	resp := h.waitForID(1, 5*time.Second)
	if resp["error"] != nil {
		h.t.Fatalf("initialize failed: %v", resp["error"])
	}
	h.send(map[string]any{
		"jsonrpc": "2.0",
		"method":  "notifications/initialized",
	})
}

func (h *stdioHarness) callTool(id int, name string) {
	h.t.Helper()
	h.send(map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"method":  "tools/call",
		"params":  map[string]any{"name": name, "arguments": map[string]any{}},
	})
}

func waitSignal(t *testing.T, ch <-chan struct{}, what string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for %s", what)
	}
}

// 慢工具占住一个 worker 时,repo-url 必须仍能及时响应;
// 两条响应交错返回时都必须保持完整 JSON 且 ID 正确。
func TestStdioSlowToolDoesNotBlockOthers(t *testing.T) {
	srv := newServer()
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	var releaseOnce sync.Once
	releaseSlow := func() { releaseOnce.Do(func() { close(release) }) }
	t.Cleanup(releaseSlow)
	srv.AddTool(mcp.NewTool("slow"), func(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		started <- struct{}{}
		select {
		case <-release:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		return mcp.NewToolResultText("slow-done"), nil
	})

	h := startStdioHarness(t, srv)
	h.initialize()

	h.callTool(2, "slow")
	waitSignal(t, started, "slow tool to start")

	start := time.Now()
	h.callTool(3, "repo-url")
	fast := h.waitForID(3, 3*time.Second)
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("慢工具阻塞了 repo-url,耗时 %v", elapsed)
	}
	if fast["error"] != nil {
		t.Fatalf("repo-url failed: %v", fast["error"])
	}
	rawFast, _ := json.Marshal(fast)
	if !strings.Contains(string(rawFast), "github.com/ystyle/kaf-cli") {
		t.Errorf("repo-url response missing repository URL: %s", rawFast)
	}

	releaseSlow()
	slow := h.waitForID(2, 5*time.Second)
	if slow["error"] != nil {
		t.Fatalf("slow tool failed: %v", slow["error"])
	}
	rawSlow, _ := json.Marshal(slow)
	if !strings.Contains(string(rawSlow), "slow-done") {
		t.Errorf("slow tool result missing: %s", rawSlow)
	}
}

// 占满全部 worker 后发送 notifications/cancelled,在途 handler 必须收到取消,
// 并且 worker 被释放,新请求仍能响应。
//
//nolint:misspell // 下一行的 notifications/cancelled 是 MCP 协议方法名,原样保留
func TestStdioCancellationFreesWorkers(t *testing.T) {
	srv := newServer()
	started := make(chan struct{}, stdioWorkerPoolSize)
	canceled := make(chan struct{}, stdioWorkerPoolSize)
	srv.AddTool(mcp.NewTool("blocks"), func(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		started <- struct{}{}
		<-ctx.Done()
		canceled <- struct{}{}
		return nil, ctx.Err()
	})

	h := startStdioHarness(t, srv)
	h.initialize()

	for i := 0; i < stdioWorkerPoolSize; i++ {
		h.callTool(10+i, "blocks")
	}
	for i := 0; i < stdioWorkerPoolSize; i++ {
		waitSignal(t, started, fmt.Sprintf("worker %d to start", i))
	}

	for i := 0; i < stdioWorkerPoolSize; i++ {
		h.send(map[string]any{
			"jsonrpc": "2.0",
			//nolint:misspell // MCP 协议方法名,原样保留
			"method": "notifications/cancelled",
			"params": map[string]any{
				"requestId": 10 + i,
				"reason":    "test cancellation",
			},
		})
	}
	for i := 0; i < stdioWorkerPoolSize; i++ {
		waitSignal(t, canceled, fmt.Sprintf("worker %d cancellation", i))
	}

	h.callTool(100, "repo-url")
	if resp := h.waitForID(100, 3*time.Second); resp["error"] != nil {
		t.Fatalf("repo-url failed after cancellation: %v", resp["error"])
	}
}
