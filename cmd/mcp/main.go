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

func main() {
	// 日志不可用只影响排障,不阻止服务启动。
	if err := mcp.InitLogger(); err != nil {
		fmt.Fprintln(os.Stderr, "kaf-mcp:", err)
	}

	if dir := os.Getenv("KAF_DIR"); dir != "" {
		if err := os.Chdir(dir); err != nil {
			log.Fatalf("切换工作目录失败(%s): %v", dir, err)
		}
	}

	srv := server.NewMCPServer(
		"KAF Converter",
		kafcli.Version,
		server.WithLogging(),
	)

	// 注册工具
	converter := &mcp.ConverterService{}
	converter.RegisterTools(srv, kafcli.Version)

	// 启动服务
	if err := server.ServeStdio(srv); err != nil {
		log.Fatalf("服务异常退出: %v", err)
	}
}
