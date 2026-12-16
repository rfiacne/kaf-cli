// Package analytics 提供可选的使用统计上报(GA4 Measurement Protocol)。
//
// 上报是尽力而为的:任何失败都不影响转换,调用方把返回的 error 当成
// 提示信息即可。上报请求带超时,不会拖慢转换。
//
// 关闭方式(任一即可,对命令行、mcp 和 cgo 调用方都生效):
//
//	KAF_CLI_TELEMETRY=off      显式关闭
//	KAF_CLI_NO_TELEMETRY=1     通用不追踪开关
package analytics

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

const (
	eventName = "kaf_cli"

	// requestTimeout 必须设小:埋点上报不能拖慢转换流程。
	requestTimeout = 3 * time.Second
	// maxResponseBytes 只用于排空响应体,不需要读完整。
	maxResponseBytes = 4 << 10
	// asyncConcurrency 限制同时在飞的旁路上报,避免上报服务变慢时堆积 goroutine。
	asyncConcurrency = 8

	envTelemetry   = "KAF_CLI_TELEMETRY"
	envNoTelemetry = "KAF_CLI_NO_TELEMETRY"
)

// collectURL 是 GA4 Measurement Protocol 的端点。
// 声明为变量只是为了测试能注入 httptest 服务,运行时不应当修改。
var collectURL = "https://www.google-analytics.com/mp/collect"

// httpClient 带超时,避免网络异常时长时间阻塞。
var httpClient = &http.Client{Timeout: requestTimeout}

// 异步上报占位。满了就直接丢弃本次统计:埋点永远不能反压主流程。
var asyncSlots = make(chan struct{}, asyncConcurrency)

var clientIDState = struct {
	sync.Mutex
	values map[string]string
}{values: make(map[string]string)}

// payload 是 GA4 Measurement Protocol 的请求体。
type payload struct {
	ClientID        string         `json:"client_id"`
	UserID          string         `json:"user_id,omitempty"`
	TimestampMicros int64          `json:"timestamp_micros,omitempty"`
	Events          []payloadEvent `json:"events"`
}

type payloadEvent struct {
	Name   string         `json:"name"`
	Params map[string]any `json:"params"`
}

// Enabled 报告当前是否允许上报。
func Enabled() bool {
	if falsy(os.Getenv(envTelemetry)) {
		return false
	}
	if v := os.Getenv(envNoTelemetry); v != "" && !falsy(v) {
		return false
	}
	return true
}

// falsy 报告取值是否表示"关闭"。空值不算显式设置。
func falsy(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "0", "false", "no", "off":
		return true
	default:
		return false
	}
}

// Analytics 发送一次使用统计。secret 或 measurement 为空表示未启用上报,
// 此时直接返回 nil,不产生任何网络请求。
// ctx 控制等待上限,内置超时作为兼底。
func Analytics(ctx context.Context, version, secret, measurement, format string) error {
	if secret == "" || measurement == "" || !Enabled() {
		return nil
	}

	now := time.Now()
	body, err := json.Marshal(payload{
		ClientID:        fmt.Sprintf("%d.%d", rand.Int31(), now.Unix()),
		UserID:          clientID(),
		TimestampMicros: now.UnixMicro(),
		Events: []payloadEvent{
			{
				Name: eventName,
				Params: map[string]any{
					"os":      runtime.GOOS,
					"arch":    runtime.GOARCH,
					"format":  format,
					"version": version,
				},
			},
		},
	})
	if err != nil {
		return fmt.Errorf("构造上报数据失败: %w", err)
	}

	query := url.Values{}
	query.Add("api_secret", secret)
	query.Add("measurement_id", measurement)

	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, collectURL+"?"+query.Encode(), bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("构造上报请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	res, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("上报失败: %w", err)
	}
	defer func() {
		// 已有错误时不另报关闭失败,避免掩盖真正的错误。
		if cerr := res.Body.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("关闭上报响应失败: %w", cerr)
		}
	}()

	if _, err := io.Copy(io.Discard, io.LimitReader(res.Body, maxResponseBytes)); err != nil {
		return fmt.Errorf("读取上报响应失败: %w", err)
	}
	if res.StatusCode >= http.StatusBadRequest {
		return fmt.Errorf("上报返回异常状态: %s", res.Status)
	}
	return nil
}

// Async 在后台执行一次上报。返回的 channel 在任务结束(或本次被丢弃)时关闭。
// 调用方不需要等待;进程即将退出的 CLI 可以短暂 Wait,其余长驻调用方直接忽略。
func Async(ctx context.Context, version, secret, measurement, format string) <-chan error {
	done := make(chan error, 1)
	if secret == "" || measurement == "" || !Enabled() {
		done <- nil
		close(done)
		return done
	}

	select {
	case asyncSlots <- struct{}{}:
	default:
		done <- nil
		close(done)
		return done
	}

	go func() {
		defer func() {
			<-asyncSlots
			close(done)
		}()
		done <- Analytics(context.WithoutCancel(ctx), version, secret, measurement, format)
	}()
	return done
}

// Wait 最多等待异步上报 timeout,超时不阻塞且返回 nil。
func Wait(done <-chan error, timeout time.Duration) error {
	if done == nil {
		return nil
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case err, ok := <-done:
		if !ok {
			return nil
		}
		return err
	case <-timer.C:
		return nil
	}
}

// clientID 返回稳定的匿名标识,保存在用户配置目录里;
// 读写失败时退化成一次性随机值。
func clientID() string {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return fmt.Sprintf("%d", rand.Uint32())
	}
	dir := filepath.Join(configDir, "kaf-cli")
	path := filepath.Join(dir, "config")

	clientIDState.Lock()
	defer clientIDState.Unlock()
	if id := clientIDState.values[path]; id != "" {
		return id
	}

	fallback := fmt.Sprintf("%d", rand.Uint32())
	bs, err := os.ReadFile(path)
	switch {
	case err == nil:
		if id := strings.TrimSpace(string(bs)); id != "" {
			clientIDState.values[path] = id
			return id
		}
	case !errors.Is(err, os.ErrNotExist):
		clientIDState.values[path] = fallback
		return fallback
	}

	if err := os.MkdirAll(dir, 0o700); err != nil {
		clientIDState.values[path] = fallback
		return fallback
	}
	if err := os.WriteFile(path, []byte(fallback), 0o600); err != nil {
		clientIDState.values[path] = fallback
		return fallback
	}
	clientIDState.values[path] = fallback
	return fallback
}
