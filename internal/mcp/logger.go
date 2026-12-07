package mcp

import (
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"
	"path/filepath"
)

// logger 在 InitLogger 之前也可用(输出丢弃),避免空指针。
var logger = slog.New(slog.NewJSONHandler(io.Discard, nil))

// InitLogger 初始化日志。返回的错误只表示"日志降级到了 stderr",
// 服务本身仍可继续运行,调用方打印出来即可。
//
// 默认写 stderr —— 这是 stdio 型 mcp 服务约定的日志通道;
// stdout 承载 JSON-RPC 帧,写进去会破坏协议。
// 设置 LOGGER=true 时改写 ~/kaf-mcp.log。
func InitLogger() error {
	logger = slog.New(slog.NewTextHandler(os.Stderr, nil))
	if os.Getenv("LOGGER") != "true" {
		return nil
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("读取用户目录失败,日志保持写到标准错误: %w", err)
	}
	logPath := filepath.Join(homeDir, "kaf-mcp.log")

	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return fmt.Errorf("创建日志文件 %s 失败,日志保持写到标准错误: %w", logPath, err)
	}

	logger = slog.New(slog.NewJSONHandler(logFile, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	// go-epub 等第三方库通过标准库 log 输出内部细节,一并收进同一个文件,
	// 免得它们往 stderr 刷屏。
	log.SetOutput(logFile)
	return nil
}
