// Command mcp 启动 kaf-cli 的 mcp 服务(stdio)。
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/mark3labs/mcp-go/server"

	kafcli "github.com/ystyle/kaf-cli"
	"github.com/ystyle/kaf-cli/internal/mcp"
)

const (
	// 转换可能调用 kindlegen 并占用较多内存,并发上限先保守放在 4。
	stdioWorkerPoolSize = 4
	stdioQueueSize      = 64
)

func stdioOptions() []server.StdioOption {
	return []server.StdioOption{
		server.WithWorkerPoolSize(stdioWorkerPoolSize),
		server.WithQueueSize(stdioQueueSize),
	}
}

// main 只负责把 run 的错误变成进程退出。
// 装配和启动分开,这两步才测得到(真实 stdio 循环测不了也不必测)。
func main() {
	if err := run(serveStdio); err != nil {
		log.Fatalf("%v", err)
	}
}

func serveStdio(srv *server.MCPServer) error {
	return server.ServeStdio(srv, stdioOptions()...)
}

// newServer 装配服务:带出版本号、注册工具。
func newServer() *server.MCPServer {
	srv := server.NewMCPServer(
		"KAF Converter",
		kafcli.Version,
		server.WithLogging(),
	)

	converter := &mcp.ConverterService{}
	converter.RegisterTools(srv, kafcli.Version)
	return srv
}

// prepareWorkDir 处理 KAF_DIR,空值表示不切换。
// 切换失败必须当错误处理:后面的输入文件、输出目录用的都是相对路径,
// 静默留在原目录会让书写到客户端没在看的地方。
func prepareWorkDir(dir string) error {
	if dir == "" {
		return nil
	}
	if err := os.Chdir(dir); err != nil {
		return fmt.Errorf("切换工作目录失败(%s): %w", dir, err)
	}
	return nil
}

// run 装配并启动服务。serve 是注入点:真实 ServeStdio 会占住标准输入输出并
// 一直阻塞,测试没法等它返回。
func run(serve func(*server.MCPServer) error) error {
	// 日志不可用只影响排障,不阻止服务启动。
	if err := mcp.InitLogger(); err != nil {
		fmt.Fprintln(os.Stderr, "kaf-mcp:", err)
	}

	if err := prepareWorkDir(os.Getenv("KAF_DIR")); err != nil {
		return err
	}

	if err := serve(newServer()); err != nil {
		return fmt.Errorf("服务异常退出: %w", err)
	}
	return nil
}
