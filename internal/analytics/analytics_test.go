package analytics

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestEnabled(t *testing.T) {
	tests := []struct {
		name        string
		telemetry   string
		noTelemetry string
		want        bool
	}{
		{"默认开启", "", "", true},
		{"TELEMETRY=off 关闭", "off", "", false},
		{"TELEMETRY=0 关闭", "0", "", false},
		{"TELEMETRY=false 关闭", "false", "", false},
		{"TELEMETRY=on 开启", "on", "", true},
		{"NO_TELEMETRY=1 关闭", "", "1", false},
		{"NO_TELEMETRY=true 关闭", "", "true", false},
		{"NO_TELEMETRY=0 视为未设置", "", "0", true},
		{"两个都设置时以关闭优先", "on", "1", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("KAF_CLI_TELEMETRY", tt.telemetry)
			t.Setenv("KAF_CLI_NO_TELEMETRY", tt.noTelemetry)
			if got := Enabled(); got != tt.want {
				t.Errorf("Enabled() = %v, 期望 %v", got, tt.want)
			}
		})
	}
}

// 没有 secret/measurement 时不得发起任何网络请求。
func TestAnalyticsNoopWithoutCredentials(t *testing.T) {
	for _, tt := range []struct{ secret, measurement string }{
		{"", ""},
		{"secret", ""},
		{"", "measurement"},
	} {
		if err := Analytics(context.Background(), "v1", tt.secret, tt.measurement, "epub"); err != nil {
			t.Errorf("secret=%q measurement=%q 应静默返回 nil, got %v", tt.secret, tt.measurement, err)
		}
	}
}

// 用户关闭上报后,即使凭据齐全也不能发请求。
// 这条用例若真走网络会因地址不可达而变慢或报错,返回 nil 才算通过。
func TestAnalyticsNoopWhenDisabled(t *testing.T) {
	t.Setenv("KAF_CLI_TELEMETRY", "off")
	if err := Analytics(context.Background(), "v1", "secret", "measurement", "epub"); err != nil {
		t.Errorf("关闭上报后不应产生错误: %v", err)
	}
}

func TestFalsy(t *testing.T) {
	for _, v := range []string{"0", "false", "FALSE", " off ", "no"} {
		if !falsy(v) {
			t.Errorf("falsy(%q) = false", v)
		}
	}
	for _, v := range []string{"", "1", "true", "on", "yes"} {
		if falsy(v) {
			t.Errorf("falsy(%q) = true", v)
		}
	}
}

// clientID 必须稳定,且目录不可写时也能退化成一次性随机值。
func TestClientIDStable(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	first := clientID()
	if first == "" {
		t.Fatal("clientID 不应为空")
	}
	if second := clientID(); second != first {
		t.Errorf("clientID 应稳定: %q != %q", first, second)
	}
}

// 并发首次调用必须只读写一次配置文件,且所有调用拿到同一个 ID。
func TestClientIDConcurrentStable(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)

	const count = 32
	ids := make([]string, count)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			ids[i] = clientID()
		}(i)
	}
	close(start)
	wg.Wait()

	for i := 1; i < count; i++ {
		if ids[i] != ids[0] {
			t.Fatalf("并发 clientID 不一致: %q != %q", ids[i], ids[0])
		}
	}
}

// Async 必须立即返回,不等待网络;Wait 超时不阻塞,任务结束后能拿到结果。
func TestAsyncOverlapsAndWaitIsBounded(t *testing.T) {
	t.Setenv("KAF_CLI_TELEMETRY", "")
	t.Setenv("KAF_CLI_NO_TELEMETRY", "")
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)

	arrived := make(chan struct{}, 1)
	release := make(chan struct{})
	var releaseOnce sync.Once
	releaseServer := func() { releaseOnce.Do(func() { close(release) }) }
	defer releaseServer()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		select {
		case arrived <- struct{}{}:
		default:
		}
		<-release
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	oldURL := collectURL
	collectURL = srv.URL
	defer func() { collectURL = oldURL }()

	start := time.Now()
	done := Async(context.Background(), "v1", "secret", "measurement", "epub")
	if elapsed := time.Since(start); elapsed > 200*time.Millisecond {
		t.Fatalf("Async 阻塞了调用方: %v", elapsed)
	}

	select {
	case <-arrived:
	case <-time.After(2 * time.Second):
		t.Fatal("后台任务没有发出上报请求")
	}
	if err := Wait(done, 20*time.Millisecond); err != nil {
		t.Fatalf("等待超时应返回 nil, 实际: %v", err)
	}

	releaseServer()
	if err := Wait(done, 3*time.Second); err != nil {
		t.Fatalf("上报失败: %v", err)
	}
}

// 并发名额耗尽时必须直接丢弃,不能反压主流程。
func TestAsyncDropsWhenSaturated(t *testing.T) {
	t.Setenv("KAF_CLI_TELEMETRY", "")
	t.Setenv("KAF_CLI_NO_TELEMETRY", "")

	for i := 0; i < asyncConcurrency; i++ {
		asyncSlots <- struct{}{}
	}
	defer func() {
		for i := 0; i < asyncConcurrency; i++ {
			<-asyncSlots
		}
	}()

	done := Async(context.Background(), "v1", "secret", "measurement", "epub")
	select {
	case err, ok := <-done:
		if !ok || err != nil {
			t.Fatalf("满额丢弃应返回已关闭且无错误的 channel, 实际 ok=%v err=%v", ok, err)
		}
	case <-time.After(time.Second):
		t.Fatal("并发名额已满时 Async 阻塞了")
	}
}

func TestWaitNilAndTimeout(t *testing.T) {
	if err := Wait(nil, time.Second); err != nil {
		t.Fatalf("nil channel 应返回 nil: %v", err)
	}
	pending := make(chan error, 1)
	start := time.Now()
	if err := Wait(pending, 20*time.Millisecond); err != nil {
		t.Fatalf("超时应返回 nil: %v", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("Wait 超时后仍在阻塞: %v", elapsed)
	}
}
