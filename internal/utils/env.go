// Package utils 存放转换流程用到的通用小工具:文件、环境变量、外部命令、
// kindlegen 查找、编码与封面生成。
package utils

import "os"

// GetEnv 读取环境变量,未设置或为空时返回默认值。
func GetEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}
