// Package cover 调用 orly 在线服务生成 O'Reilly 风格封面:请求、下载、
// 落盘与颜色解析都在这一处。调用方用完返回的临时目录后要整体删除
// (见 Book.CoverTempDir)。
package cover

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/ystyle/kaf-cli/internal/utils"
)

// orly 服务提供 O'Reilly 风格的封面模板编号(0-41)。
const maxOrlyImageIdx = 41

// orlyEndpoint 是在线封面服务的地址。
// 声明为变量只是为了测试能注入 httptest 服务,运行时不应当修改。
var orlyEndpoint = "https://orly.nanmu.me/api/generate"

// maxCoverBytes 是封面响应的体积上限,防止异常响应占满内存。
const maxCoverBytes = 20 << 20 // 20 MiB

// coverClient 必须带超时:否则封面服务不可达时会一直卡住整个转换流程。
var coverClient = &http.Client{Timeout: 30 * time.Second}

var colors = []string{
	"#61005e",
	"#70706d",
	"#890029",
	"#c4000e",
	"#6d001d",
	"#6a00bd",
	"#f10000",
	"#0071b1",
	"#f9bc00",
	"#2c0077",
	"#ba009a",
	"#009047",
	"#009d9e",
	"#222e85",
	"#bd002e",
	"#009d1a",
	"#75a500",
}

// GenCover 调用 orly 在线服务生成封面图片。
//
// 返回的 dir 是本次专用临时目录,调用方用完后应整体删除(见 Book.CoverTempDir),
// 避免临时封面在系统临时目录里无限堆积。
// ctx 取消时请求立即中断。
func GenCover(ctx context.Context, title, author, color string, imgIdx int) (coverPath, dir string, err error) {
	query := url.Values{}
	query.Add("title", title)
	query.Add("author", author)
	query.Add("g_loc", "BR")
	query.Add("top_text", "kaf")
	query.Add("g_text", "")

	if imgIdx >= 0 && imgIdx <= maxOrlyImageIdx {
		query.Add("img_id", strconv.Itoa(imgIdx))
	} else {
		query.Add("img_id", strconv.Itoa(rand.Intn(maxOrlyImageIdx+1)))
	}
	query.Add("color", strings.TrimLeft(pickColor(color), "#"))

	uri := fmt.Sprintf("%s?%s", orlyEndpoint, query.Encode())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, uri, http.NoBody)
	if err != nil {
		return "", "", fmt.Errorf("构造封面请求失败: %w", err)
	}
	res, err := coverClient.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("请求封面服务失败: %w", err)
	}
	defer func() {
		// 仅在已经有错误时附加关闭失败信息,避免把成功的结果报成失败。
		if cerr := res.Body.Close(); cerr != nil && err != nil {
			err = errors.Join(err, fmt.Errorf("关闭封面响应失败: %w", cerr))
		}
	}()

	if res.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("封面服务返回异常状态: %s", res.Status)
	}
	bs, err := io.ReadAll(io.LimitReader(res.Body, maxCoverBytes+1))
	if err != nil {
		return "", "", fmt.Errorf("读取封面内容失败: %w", err)
	}
	// 多读一字节就是为了区分"刚好达到上限"和"超限被截断":
	// 截断下来的是半张图片,存下也是一张坏图,不如直接报错。
	if len(bs) > maxCoverBytes {
		return "", "", fmt.Errorf("封面响应超过 %d MiB 上限", maxCoverBytes>>20)
	}
	if len(bs) == 0 {
		return "", "", errors.New("封面服务返回空内容")
	}

	dir, err = os.MkdirTemp("", "kaf-cli-cover")
	if err != nil {
		return "", "", fmt.Errorf("创建封面临时目录失败: %w", err)
	}
	coverPath = filepath.Join(dir, utils.SanitizeFileName(title, "cover")+".jpg")
	if err := os.WriteFile(coverPath, bs, 0o600); err != nil {
		return "", dir, errors.Join(
			fmt.Errorf("保存封面失败: %w", err),
			// 保存失败后这个目录已经没有用处,清理失败也要一并报出来。
			fmt.Errorf("清理封面临时目录失败: %w", os.RemoveAll(dir)),
		)
	}
	return coverPath, dir, nil
}

// pickColor 把用户传入的颜色解析成 orly 需要的 hex 值(不带 #)。
// 支持 hex 颜色代码和 colors 的序号;空值、非法值一律随机,不抛 panic。
func pickColor(color string) string {
	if strings.HasPrefix(color, "#") {
		return color
	}
	i := parseInt(color)
	if i < 1 || i >= len(colors) {
		i = rand.Intn(len(colors))
	}
	return colors[i]
}

// parseInt 宽松地解析整数,无法解析时返回 0。
func parseInt(v string) int {
	v = strings.ReplaceAll(v, ",", "")
	i, err := strconv.ParseInt(v, 0, 32)
	if err != nil {
		return 0
	}
	return int(i)
}
