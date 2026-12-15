package analytics

import (
	"context"
	"testing"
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
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	first := clientID()
	if first == "" {
		t.Fatal("clientID 不应为空")
	}
	if second := clientID(); second != first {
		t.Errorf("clientID 应稳定: %q != %q", first, second)
	}
}
