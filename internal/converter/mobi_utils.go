package converter

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/ystyle/kaf-cli/internal/kindlegen"
	"github.com/ystyle/kaf-cli/internal/model"
	"github.com/ystyle/kaf-cli/internal/utils"
)

// kindlegenFatalExitCode 是 kindlegen 的致命错误门槛:
// 退出码 0 表示完全成功,1 表示"带警告完成"(产物仍然有效),>=2 才是失败。
const kindlegenFatalExitCode = 2

// ConvertToMobi 调用 kindlegen 把已生成的 epub 转成 mobi。
// kindlegen 可以跑上几分钟,ctx 取消时会直接杀掉子进程。
func ConvertToMobi(ctx context.Context, epubPath, lang string, p model.Printer) error {
	command := kindlegen.LookKindlegen()
	if command == "" {
		return fmt.Errorf("未找到 kindlegen,无法生成 mobi 格式")
	}
	p.Printf("检测到Kindle格式转换器: %s，正在把书籍转换成Kindle格式...", command)
	p.Println("转换mobi比较花时间, 大约耗时1-10分钟, 请等待...")

	start := time.Now()
	err := kindlegen.Run(ctx, p.Raw(), command, "-dont_append_source", "-locale", lang, "-c1", epubPath)
	if err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) || exitErr.ExitCode() >= kindlegenFatalExitCode {
			return fmt.Errorf("转换为mobi格式失败: %w", err)
		}
		// 退出码 1 只代表有警告,产物有效,提示后继续。
		p.Println("kindlegen 转换完成,但存在警告")
	}

	mobiPath := mobiOutputPath(epubPath)
	exists, err := utils.IsExists(mobiPath)
	if err != nil {
		return fmt.Errorf("检查mobi产物失败: %w", err)
	}
	if !exists {
		return fmt.Errorf("kindlegen 没有生成 mobi 文件: %s", mobiPath)
	}

	p.Println("转换为mobi格式耗时:", time.Since(start))
	return nil
}

// mobiOutputPath 返回 kindlegen 生成的 mobi 路径:与输入同名,后缀换成 .mobi。
func mobiOutputPath(epubPath string) string {
	return strings.TrimSuffix(epubPath, ".epub") + ".mobi"
}
