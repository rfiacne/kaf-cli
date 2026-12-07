package analytics

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// 上报是尽力而为的旁路逻辑,但它会发真实网络请求,
// 因此请求内容、错误处理和取消行为都要在离线状态下验证。

// useTestEndpoint 把上报端点指向 httptest 服务,结束时恢复全局变量。
// 因为改的是包级变量,这些用例不能并行跑。
func useTestEndpoint(t *testing.T, handler http.Handler) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(handler)
	oldURL, oldClient := collectURL, httpClient
	collectURL = srv.URL + "/mp/collect"
	httpClient = srv.Client()
	t.Cleanup(func() {
		collectURL, httpClient = oldURL, oldClient
		srv.Close()
	})
	t.Setenv("KAF_CLI_TELEMETRY", "on")
	t.Setenv("KAF_CLI_NO_TELEMETRY", "")
	return srv
}

func TestAnalyticsSendsPayload(t *testing.T) {
	var (
		path  string
		query url.Values
		body  []byte
	)
	useTestEndpoint(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		query = r.URL.Query()
		body, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}))

	if err := Analytics(context.Background(), "v-test", "secret-1", "measure-1", "epub"); err != nil {
		t.Fatalf("上报失败: %v", err)
	}
	if path != "/mp/collect" {
		t.Errorf("请求路径 = %q", path)
	}
	if got := query.Get("api_secret"); got != "secret-1" {
		t.Errorf("api_secret = %q, 期望 secret-1", got)
	}
	if got := query.Get("measurement_id"); got != "measure-1" {
		t.Errorf("measurement_id = %q, 期望 measure-1", got)
	}

	var p payload
	if err := json.Unmarshal(body, &p); err != nil {
		t.Fatalf("请求体不是合法 JSON: %v (%s)", err, body)
	}
	if len(p.Events) != 1 {
		t.Fatalf("事件数 = %d, 期望 1", len(p.Events))
	}
	if p.Events[0].Name != eventName {
		t.Errorf("事件名 = %q, 期望 %q", p.Events[0].Name, eventName)
	}
	if got := p.Events[0].Params["format"]; got != "epub" {
		t.Errorf("params.format = %v, 期望 epub", got)
	}
	if got := p.Events[0].Params["version"]; got != "v-test" {
		t.Errorf("params.version = %v, 期望 v-test", got)
	}
	if p.ClientID == "" {
		t.Error("client_id 不能为空,GA4 会直接丢弃这条数据")
	}
}

func TestAnalyticsErrorStatusReturnsError(t *testing.T) {
	useTestEndpoint(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))

	err := Analytics(context.Background(), "v", "secret", "measure", "epub")
	if err == nil {
		t.Fatal("服务端返回 5xx 时必须报错,方便排查配置错误")
	}
	if !strings.Contains(err.Error(), "异常状态") {
		t.Errorf("错误信息 = %v, 期望指明状态码", err)
	}
}

func TestAnalyticsTransportErrorReturnsError(t *testing.T) {
	srv := useTestEndpoint(t, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	srv.Close() // 端点指向一个已关闭的端口

	err := Analytics(context.Background(), "v", "secret", "measure", "epub")
	if err == nil {
		t.Fatal("网络不可达时必须报错")
	}
	if !strings.Contains(err.Error(), "上报失败") {
		t.Errorf("错误信息 = %v, 期望包装成上报失败", err)
	}
}

// 取消的 context 必须让上报立即失败,而不是等满内部超时。
func TestAnalyticsCancelledContextReturnsError(t *testing.T) {
	var hits int
	useTestEndpoint(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits++
		w.WriteHeader(http.StatusOK)
	}))

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := Analytics(ctx, "v", "secret", "measure", "epub"); err == nil {
		t.Fatal("context 已取消时应返回错误")
	}
	if hits != 0 {
		t.Errorf("已取消的请求不应发出网络调用, 实际命中 %d 次", hits)
	}
}
