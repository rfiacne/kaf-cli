// Package utils 存放转换流程用到的通用小工具:文件、环境变量、外部命令、
// kindlegen 查找、编码与封面生成。
package utils

// Number 是默认值泛型函数接受的数值类型。
type Number interface {
	~int | ~uint
}

// DefaultString 返回 src;src 为空字符串时返回默认值 dst。
func DefaultString(src, dst string) string {
	if src == "" {
		return dst
	}
	return src
}

// DefalutInt 返回 src;src 为 0 时返回默认值 dst。
//
// 名字里的拼写错误已经对外使用,保留以兼容既有调用方。
func DefalutInt[T Number](src, dst T) T {
	if src == 0 {
		return dst
	}
	return src
}
