package main

import (
	"embed"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// lucideFS 嵌入设计稿同款的 lucide 图标原件:0.460.0 版,取自
// lucide-icons/lucide 仓库 tag 0.460.0 的 icons/ 目录,ISC 许可,
// 许可原文与来源记录在 assets/lucide/LICENSE。
//
//go:embed assets/lucide/*.svg assets/lucide/LICENSE
var lucideFS embed.FS

// appIconPNG 是窗口图标原件(resources/icon.png,1024×1024)。设计稿的徽标
// 就是「bg-blue-600 圆角方牌 + 白色 lucide book-open」(kaf_cli.html:85-87),
// 侧栏画的也是它;标题栏/任务栏的图标必须用同一枚,不能再挂旧的上游环状 logo。
// mygo build 打包时会从同一个文件生成 16..256 多帧 ico 嵌进 exe;
// 运行时再显式 SetIcon 一次(见 main.go),让开发模式(裸 go run,exe 没嵌资源)
// 的标题栏也是同一枚。
//
//go:embed resources/icon.png
var appIconPNG []byte

// iconCache 缓存解析结果。图标只在主线程取(建树或反应式计算),
// 所以这把普通 map 就够,不用锁。
var iconCache = map[string]*ui.SVG{}

// lucideIcon 解析一个嵌入图标。取不到就 panic:文件在包里,失败是编程错误,
// 藏起来只会让界面悄悄缺一块。
func lucideIcon(name string) *ui.SVG {
	if svg, ok := iconCache[name]; ok {
		return svg
	}
	data, err := lucideFS.ReadFile("assets/lucide/" + name + ".svg")
	if err != nil {
		panic("缺图标: " + name)
	}
	svg, err := ui.ParseSVG(data)
	if err != nil {
		panic("图标解析不了: " + name + " — " + err.Error())
	}
	iconCache[name] = svg
	return svg
}

// icon 摆一个指定大小的图标。Icon 的颜色跟着文字色走,所以父级给
// TextColor 就够了,这里只管尺寸。
func icon(name string, size int) ui.Element {
	return ui.Icon(lucideIcon(name)).Style(s.Width(size), s.Height(size))
}
