package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	kafcli "github.com/ystyle/kaf-cli"
)

// 装配出来的服务必须真的对外提供工具。只测 internal/mcp 不够:
// 这里防的是"进程起来了但一个工具都没注册"、"版本号没接到服务上"这类装配遗漏。
// 用 mcp-go 的进程内客户端走真实协议,不需要管道。
func TestNewServerServesTools(t *testing.T) {
	ctx := context.Background()
	c, err := client.NewInProcessClient(newServer())
	if err != nil {
		t.Fatal(err)
	}
	if serr := c.Start(ctx); serr != nil {
		t.Fatal(serr)
	}
	defer func() {
		if cerr := c.Close(); cerr != nil {
			t.Error(cerr)
		}
	}()

	initReq := mcp.InitializeRequest{}
	initReq.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	initReq.Params.ClientInfo = mcp.Implementation{Name: "kaf-cli-test", Version: "0"}
	got, err := c.Initialize(ctx, initReq)
	if err != nil {
		t.Fatalf("initialize 失败: %v", err)
	}
	if got.ServerInfo.Version != kafcli.Version {
		t.Errorf("版本号没接到服务上: %q, 期望 %q", got.ServerInfo.Version, kafcli.Version)
	}

	listed, err := c.ListTools(ctx, mcp.ListToolsRequest{})
	if err != nil {
		t.Fatalf("tools/list 失败: %v", err)
	}
	tools := make(map[string]mcp.Tool, len(listed.Tools))
	names := make([]string, 0, len(listed.Tools))
	for i := range listed.Tools {
		tools[listed.Tools[i].Name] = listed.Tools[i]
		names = append(names, listed.Tools[i].Name)
	}
	for _, want := range []string{"kaf_convert", "repo-url"} {
		if _, ok := tools[want]; !ok {
			t.Errorf("工具 %s 没注册, 实际: %v", want, names)
		}
	}

	// 拼写改名后 schema 必须是新参数名:客户端按 unknown-title 发过来
	// 如果 schema 里没有,参数会被当未知字段丢掉,转换照跑但配置无效。
	props := tools["kaf_convert"].InputSchema.Properties
	for _, want := range []string{"filename", "unknown-title"} {
		if _, ok := props[want]; !ok {
			t.Errorf("kaf_convert 的参数里没有 %s: %v", want, props)
		}
	}
}

func TestPrepareWorkDir(t *testing.T) {
	// 临时目录先建、切回原目录的清理后注册:清理按 LIFO 执行,
	// 顺序反了就会在进程还把当前目录设在其内时去删临时目录(Windows 上报占用失败)。
	dir := t.TempDir()

	original, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if cerr := os.Chdir(original); cerr != nil {
			t.Error(cerr)
		}
	})

	if perr := prepareWorkDir(""); perr != nil {
		t.Errorf("空值表示不切换, 不该报错: %v", perr)
	}
	if wd, gerr := os.Getwd(); gerr != nil || !samePath(t, wd, original) {
		t.Errorf("空值时切换了目录: %v", wd)
	}

	if perr := prepareWorkDir(dir); perr != nil {
		t.Fatalf("切到 %s 失败: %v", dir, perr)
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if !samePath(t, wd, dir) {
		t.Errorf("当前目录是 %s, 期望切到 %s", wd, dir)
	}
	missing := filepath.Join(dir, "没有这个目录")
	err = prepareWorkDir(missing)
	if err == nil {
		t.Fatal("目录不存在时必须报错, 不能静默留在原目录")
	}
	if !strings.Contains(err.Error(), "切换工作目录失败") {
		t.Errorf("错误信息应说明是切换目录失败: %v", err)
	}
	if after, err := os.Getwd(); err != nil || !samePath(t, after, wd) {
		t.Errorf("切换失败后不该已经换了目录: %v", after)
	}
}

// run 要把装配好的服务交给 serve,并且把它的错误原样包上去:
// 退出时打印的那句话是用户唯一能看到的线索。
func TestRunWiresServerAndPropagatesServeError(t *testing.T) {
	t.Setenv("KAF_DIR", "")

	var served *server.MCPServer
	if err := run(func(srv *server.MCPServer) error {
		served = srv
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if served == nil {
		t.Fatal("run 没有把装配好的服务交给 serve")
	}

	boom := errors.New("stdio 断了")
	err := run(func(*server.MCPServer) error { return boom })
	if !errors.Is(err, boom) {
		t.Errorf("serve 的错误要能 errors.Is 追到原始原因: %v", err)
	}
	if !strings.Contains(err.Error(), "服务异常退出") {
		t.Errorf("错误信息应说明服务异常退出: %v", err)
	}
}

// 工作目录切不过去时必须停在启动之前:后面的相对路径全是错的。
func TestRunFailsFastOnBadWorkDir(t *testing.T) {
	t.Setenv("KAF_DIR", filepath.Join(t.TempDir(), "没有这个目录"))

	served := false
	err := run(func(*server.MCPServer) error {
		served = true
		return nil
	})
	if err == nil {
		t.Fatal("工作目录无效时应直接失败")
	}
	if !strings.Contains(err.Error(), "切换工作目录失败") {
		t.Errorf("错误信息应说明是工作目录问题: %v", err)
	}
	if served {
		t.Error("工作目录切换失败时不该继续启动服务")
	}
}

// samePath 比较两个路径是否指向同一个目录。
// 不直接比字符串:临时目录在 Windows 上可能是短路径,大小写也不固定。
func samePath(t *testing.T, a, b string) bool {
	t.Helper()
	sa, err := os.Stat(a)
	if err != nil {
		t.Error(err)
		return false
	}
	sb, err := os.Stat(b)
	if err != nil {
		t.Error(err)
		return false
	}
	return os.SameFile(sa, sb)
}
