package utils

import "os"

// GetEnv 读取环境变量,未设置或为空时返回默认值。
func GetEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}
