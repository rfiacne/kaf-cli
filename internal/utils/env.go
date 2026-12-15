// Package utils 只放无业务语义的通用小工具:路径是否存在、文件名清理、
// 环境变量读取。有独立职责的都归了位:封面生成在 internal/cover,
// kindlegen 查找与执行在 internal/kindlegen,章节 HTML 与语言校验在 internal/core。
package utils

import "os"

// GetEnv 读取环境变量,未设置或为空时返回默认值。
func GetEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}
