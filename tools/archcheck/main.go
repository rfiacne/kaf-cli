// Command archcheck 检查依赖边界(规则见 docs/ARCHITECTURE.md):
//
//  1. gui 模块的源码直接 import(含测试文件)不得出现
//     github.com/ystyle/kaf-cli/internal/...,只允许根包 github.com/ystyle/kaf-cli 本身;
//  2. 根模块 ./cmd/... ./lib/... . 的包集合能被 go list 完整列举
//     (循环依赖、坏文件会在这里当场报出来)。
//
// 为什么不用 go list -deps 做第 1 条:-deps 是传递闭包,根包门面 kaf.go
// 本来就要 import internal 各包,闭包里必然出现 internal,那是正常现象不是违规;
// 要拦的是 gui 自己的源码 import,所以看的是每个包的直接 import。
//
// 从仓库根目录运行:go run ./tools/archcheck(justfile 的 arch-check 与 CI 跑的都是它)。
package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// internalPrefix 是 gui 禁止直接 import 的路径前缀。
const internalPrefix = "github.com/ystyle/kaf-cli/internal/"

// importsTmpl 每个包输出一行:<包路径>\t<全部直接 import 空格分隔>。
// 三个字段合起来覆盖源码、内部测试和外测包的 import(-f 只能访问公开字段,
// 没有现成的并集字段可用)。
const importsTmpl = "{{.ImportPath}}\t{{range .Imports}}{{.}} {{end}}{{range .TestImports}}{{.}} {{end}}{{range .XTestImports}}{{.}} {{end}}\n"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "arch-check 失败:", err)
		os.Exit(1)
	}
	fmt.Println("arch-check ok: gui 没有直接 import internal,根模块包集合可列举")
}

func run() error {
	// goListTimeout 给子 go 命令一个宽裕的上限:正常秒级完成,
	// 卡住(比如模块代理不通)时不至于挂死 CI。
	const goListTimeout = 5 * time.Minute
	ctx, cancel := context.WithTimeout(context.Background(), goListTimeout)
	defer cancel()

	if err := checkGUIImports(ctx); err != nil {
		return err
	}
	return checkRootListable(ctx)
}

// checkGUIImports 在 gui/ 模块里列出全部包的直接 import,找违规引用。
func checkGUIImports(ctx context.Context) error {
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "go", "list", "-f", importsTmpl, "./...")
	cmd.Dir = "gui"
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("在 gui/ 里 go list 失败: %w\n%s", err, stderr.String())
	}
	var bad []string
	for _, line := range strings.Split(string(out), "\n") {
		pkg, imports, ok := strings.Cut(line, "\t")
		if !ok {
			continue
		}
		for _, imp := range strings.Fields(imports) {
			if strings.HasPrefix(imp, internalPrefix) {
				bad = append(bad, fmt.Sprintf("%s -> %s", pkg, imp))
			}
		}
	}
	if len(bad) > 0 {
		return fmt.Errorf("gui 禁止直接 import internal 包(只能依赖根包 github.com/ystyle/kaf-cli):\n%s",
			strings.Join(bad, "\n"))
	}
	return nil
}

// checkRootListable 冒烟根模块:go list -deps 跑不通说明包集合坏了。
func checkRootListable(ctx context.Context) error {
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "go", "list", "-deps", "./cmd/...", "./lib/...", ".")
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("根模块 go list -deps ./cmd/... ./lib/... . 失败: %w\n%s",
			err, stderr.String())
	}
	return nil
}
