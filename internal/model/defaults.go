package model

import "os"

// SetDefault 用的默认值/环境变量小助手。model 是依赖底层,不反向依赖
// internal/utils(它服务于 core/converter 层),所以把这三件事实现在本包。
// 根包 kaf.go 的 flag 默认值仍走 utils.GetEnv:两处环境变量名
// (KAF_CLI_ALIGN / KAF_CLI_LANG / KAF_CLI_FORMAT)与兜底值必须保持一致。

// defaultString 返回 src;src 为空字符串时返回默认值 dst。
func defaultString(src, dst string) string {
	if src == "" {
		return dst
	}
	return src
}

// defaultInt 返回 src;src 为 0 时返回默认值 dst。
func defaultInt[T ~int | ~uint](src, dst T) T {
	if src == 0 {
		return dst
	}
	return src
}

// getEnv 读取环境变量,未设置或为空时返回默认值。
func getEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}
