// Package mcp 把 kaf-cli 的转换能力暴露成一个 stdio 型 mcp 服务。
package mcp

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/ystyle/kaf-cli/internal/analytics"
	"github.com/ystyle/kaf-cli/internal/converter"
	"github.com/ystyle/kaf-cli/internal/core"
	"github.com/ystyle/kaf-cli/internal/model"
	"github.com/ystyle/kaf-cli/internal/progress"
	"github.com/ystyle/kaf-cli/internal/utils"
)

var (
	secret      string
	measurement string
)

// ConverterService 把文本转电子书的能力包装成 mcp 工具。
type ConverterService struct {
	version string

	// outLocks 按输出路径串行化:同一个输出路径的转换串行,不同路径并行。
	//
	// 乴先整条链路是一把全局锁,理由是产物默认取书名、并发会互相覆盖;
	// 但那个粒度太粗了:两本不同的书写到不同文件,本来就可以并行,
	// 而 kindlegen 一跑就是几分钟,全局串行等于把服务变成队列。
	// 真正的冲突条件只有"输出路径相同",锁就只加在那里。
	outLocks keyLocks
}

// outputKey 返回用于串行化的键:输出基名的绝对路径(不含格式后缀)。
// 绝对路径是因为服务启动时可能 os.Chdir 到 KAF_DIR,相对路径在不同进程里指向不同位置。
func outputKey(book *model.Book) string {
	abs, err := filepath.Abs(book.Out)
	if err != nil {
		// 算不出绝对路径不致命,用原值当键只会多串行不会少串行。
		return book.Out
	}
	return abs
}

// RegisterTools 把 kaf_convert 和 repo-url 两个工具注册到 srv。
// version 仅用于日志和上报。
func (s *ConverterService) RegisterTools(srv *server.MCPServer, version string) {
	s.version = version
	tool := mcp.NewTool("kaf_convert",
		mcp.WithDescription("电子书格式转换器，支持把txt文件转换成epub/azw3/mobi电子书格式\n若转换成功，AI助手在返回结果给用户时应该使用markdown: `[/home/user/documents/book.epub](/home/user/documents/book.epub)`格式, 两个URI都使用完整路径，以方便用户查看和点击跳转"),
		mcp.WithString("filename",
			mcp.Required(),
			mcp.Description("txt小说文件, 支持相对路径，相对路径默认会从配置目录读取小说文件"),
			mcp.Pattern(`\.txt$`),
		),
		mcp.WithString("bookname",
			mcp.Description("书名, 为空可以自动识别的文件名格式: 《(.*)》.*作者[：:](.*).txt"),
		),
		mcp.WithString("author",
			mcp.Description("作者, 为空可以自动识别的文件名格式: 《(.*)》.*作者[：:](.*).txt"),
		),
		mcp.WithString("match",
			mcp.Description("章节匹配规则的正则表达式, 不填会自动识别常见章节名称, 例: 第.{1,8}章"),
		),
		mcp.WithString("format",
			// 枚举无法表达组合值,所以 MCP 侧只接受单个格式;要同时产出多种用 all。
			// 命令行与图形界面走同一份 flag 定义,可以用逗号组合。
			mcp.Description("输出格式: epub、mobi、azw3、all(全部格式)。一次只能一个值,要多种选 all。默认epub"),
			mcp.Enum("epub", "mobi", "azw3", "all"),
		),
		mcp.WithString("cover",
			mcp.Description("封面图片: 本地图片路径(jpg/png)、orly(在线生成O'Rly风格封面,需联网)、none(无封面)。默认使用cover.png"),
		),
		mcp.WithString("cover-orly-color",
			mcp.Description("O'Rly封面主题色, 可为1-16编号或hex颜色代码(如#ff6600), 不填随机"),
		),
		mcp.WithNumber("cover-orly-idx",
			mcp.Description("O'Rly封面动物图案编号 0-41, 不填随机, 查看: https://orly.nanmu.me"),
		),
		mcp.WithString("font",
			mcp.Description("嵌入字体文件路径, 嵌入后epub正文将使用该字体"),
		),
		mcp.WithString("custom-css",
			mcp.Description("自定义CSS内容,原样追加到默认样式之后"),
		),
		mcp.WithString("custom-css-file",
			mcp.Description("自定义CSS文件路径,优先级高于 custom-css。可用选择器: h2.volume(卷名), h3.title(章节标题), .content(正文), body(整体)"),
		),
		mcp.WithString("lang",
			mcp.Description("书籍语言: en,de,fr,it,es,zh,ja,pt,ru,nl。默认zh"),
			mcp.Enum("en", "de", "fr", "it", "es", "zh", "ja", "pt", "ru", "nl"),
		),
		mcp.WithNumber("indent",
			mcp.Description("段落缩进字数, 默认2"),
		),
		mcp.WithString("align",
			mcp.Description("标题对齐方式: left、center、right。默认center"),
			mcp.Enum("left", "center", "right"),
		),
		mcp.WithString("line-height",
			mcp.Description("行高/行间距, 如: 1.5rem、2。默认1.5rem"),
		),
		mcp.WithString("title-size",
			mcp.Description("章节标题字号,单位rem,如 1.5、2。不填默认1.8"),
		),
		mcp.WithString("bottom",
			mcp.Description("段落间距, 单位可为em、px。默认1em"),
		),
		mcp.WithNumber("max",
			mcp.Description("标题最大字数, 超过的标题会被忽略。默认35"),
		),
		mcp.WithString("out",
			mcp.Description("输出文件名, 不需要包含格式后缀。默认为书名"),
		),
		mcp.WithString("volume-match",
			mcp.Description("卷匹配正则表达式, 设为false禁用卷识别。默认自动匹配"),
		),
		mcp.WithString("exclude",
			mcp.Description("排除无效章节/卷的正则表达式"),
		),
		mcp.WithString("unknown-title",
			mcp.Description("未知章节默认名称。默认: 章节正文"),
		),
		mcp.WithBoolean("separate-chapter-number",
			mcp.Description("是否分离章节序号和标题样式(序号单独一行显示)。默认false"),
		),
		mcp.WithBoolean("tips",
			mcp.Description("是否在书中添加软件教程。默认true"),
		),
	)
	srv.AddTool(tool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		bookname, bookfile, err := s.convertBook(ctx, req.Params.Arguments)
		if err != nil {
			return nil, err
		}
		return mcp.NewToolResultResource(bookname, mcp.BlobResourceContents{
			URI: bookfile,
		}), nil
	})

	websitetool := mcp.NewTool("repo-url",
		mcp.WithDescription("获取kaf-cli的代码仓库地址"),
	)
	srv.AddTool(websitetool, func(_ context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return mcp.NewToolResultText("https://github.com/ystyle/kaf-cli"), nil
	})
}

// convertBook 按 kaf_convert 的工具参数转换一本书,返回结果摘要和主产物的绝对路径。
// 从 handler 闭包里拆出来:参数映射、取消响应、锁粒度这些行为要能离开 mcp 服务单独测试。
func (s *ConverterService) convertBook(ctx context.Context, arguments map[string]any) (bookname, bookfile string, err error) {
	logger.Info("request received", "tool", "kaf_convert", "params", arguments)

	filename, ok := arguments["filename"].(string)
	if !ok {
		err = errors.New("filename is required")
		logger.Error("parameter validation failed", "error", err)
		return "", "", err
	}

	book, err := model.NewBookSimple(filename)
	if err != nil {
		logger.Error("init book failed", "error", err, "filename", filename)
		return "", "", err
	}
	// mcp 走 stdio,stdout 承载 JSON-RPC 帧,转换进度必须丢弃。
	book.Printer = progress.Nop()

	applyBookArguments(book, arguments)

	logger.Info("check start")
	if err = core.Check(ctx, book, s.version); err != nil {
		logger.Error("check failed", "error", err, "filename", filename)
		return "", "", err
	}
	// 提前返回时在线封面临时目录不能留在磁盘上;Dispatcher.Convert 自己也会清,
	// RemoveAll 重复调用无害。
	defer func() {
		if book.CoverTempDir == "" {
			return
		}
		if cerr := os.RemoveAll(book.CoverTempDir); cerr != nil {
			logger.Debug("清理封面临时目录失败", "error", cerr)
		}
	}()

	// 只有写到同一个输出路径的请求会互相覆盖,锁加在这一层:
	// 不同的书并行,同一本书的重复请求串行。
	unlock, err := s.outLocks.acquire(ctx, outputKey(book))
	if err != nil {
		logger.Error("request canceled while waiting for output lock", "error", err, "filename", filename)
		return "", "", fmt.Errorf("等待同一输出的转换完成时被取消: %w", err)
	}
	defer unlock()

	// 排队期间客户端可能已经取消请求,拿到锁后先确认还有必要干活。
	if err = ctx.Err(); err != nil {
		logger.Error("request canceled before start", "error", err, "filename", filename)
		return "", "", err
	}

	logger.Info("parse start")
	if err = core.Parse(ctx, book); err != nil {
		logger.Error("parse failed", "error", err, "filename", filename)
		return "", "", err
	}

	conv := converter.Dispatcher{
		Book: book,
	}
	logger.Info("convert start")
	if err = conv.Convert(ctx); err != nil {
		logger.Error("convert failed", "error", err, "filename", filename)
		return "", "", err
	}
	if err = analytics.Analytics(ctx, s.version, secret, measurement, book.Format); err != nil {
		logger.Debug("analytics failed", "error", err)
	}

	files, err := outputPaths(book)
	if err != nil {
		logger.Error("locate output file failed", "error", err, "out", book.Out)
		return "", "", err
	}
	bookfile = files[0]
	if len(book.Warnings) > 0 {
		logger.Warn("convert finished with warnings", "warnings", book.Warnings)
	}
	logger.Info("convert done", "files", files)
	return summarizeProducts(book.Bookname, files, book.Warnings), bookfile, nil
}

// applyBookArguments 把 kaf_convert 的工具参数映射到 Book 上。
// JSON 里的数字统一是 float64,未提供的参数保持默认值。
// 单独拆出来是为了参数映射(尤其是改名的兼容分支)能不起转换就测试。
func applyBookArguments(book *model.Book, arguments map[string]any) {
	if v, _ := arguments["author"].(string); v != "" {
		book.Author = v
	}
	if v, _ := arguments["bookname"].(string); v != "" {
		book.Bookname = v
	}
	if v, _ := arguments["match"].(string); v != "" {
		book.Match = v
	}
	if v, _ := arguments["format"].(string); v != "" {
		book.Format = v
	} else {
		book.Format = "epub"
	}
	if v, _ := arguments["cover"].(string); v != "" {
		book.Cover = v
	}
	if v, _ := arguments["cover-orly-color"].(string); v != "" {
		book.CoverOrlyColor = v
	}
	if v, ok := arguments["cover-orly-idx"].(float64); ok {
		book.CoverOrlyIdx = int(v)
	}
	if v, _ := arguments["font"].(string); v != "" {
		book.Font = v
	}
	if v, _ := arguments["custom-css"].(string); v != "" {
		book.CustomCSS = v
	}
	if v, _ := arguments["custom-css-file"].(string); v != "" {
		book.CustomCSSFile = v
	}
	if v, _ := arguments["lang"].(string); v != "" {
		book.Lang = v
	}
	if v, ok := arguments["indent"].(float64); ok && v > 0 {
		book.Indent = uint(v)
	}
	if v, _ := arguments["align"].(string); v != "" {
		book.Align = v
	}
	if v, _ := arguments["line-height"].(string); v != "" {
		book.LineHeight = v
	}
	if v, _ := arguments["title-size"].(string); v != "" {
		book.TitleSize = v
	}
	if v, _ := arguments["bottom"].(string); v != "" {
		book.Bottom = v
	}
	if v, ok := arguments["max"].(float64); ok && v > 0 {
		book.Max = uint(v)
	}
	if v, _ := arguments["out"].(string); v != "" {
		book.Out = v
	}
	if v, _ := arguments["volume-match"].(string); v != "" {
		book.VolumeMatch = v
	}
	if v, _ := arguments["exclude"].(string); v != "" {
		book.ExclusionPattern = v
	}
	// 参数名拼写已修正为 unknown-title;旧名 unknow-title 继续接受,
	// 因为客户端配置里的参数名可能已经写好了,不能突然失效。
	if v, _ := arguments["unknown-title"].(string); v != "" {
		book.UnknownTitle = v
	} else if v, _ := arguments["unknow-title"].(string); v != "" {
		book.UnknownTitle = v
	}
	if v, ok := arguments["separate-chapter-number"].(bool); ok {
		book.SeparateChapterNumber = v
	}
	if v, ok := arguments["tips"].(bool); ok {
		book.Tips = v
	}
}

// outputPaths 返回本次转换实际生成的全部产物绝对路径,按 epub > azw3 > mobi 排序。
//
// 必须把 azw3 分卷一起找:章节数超过阈值时根本没有 out.azw3 这个文件,
// 只看它会把自己的成功转换报成"没有产出任何文件"。
// 分卷名不用 filepath.Glob:清洗后的输出名仍可能带 [ ] 这类 glob 元字符
// (书名里的方头括号很常见),按序号探测不会误判。
func outputPaths(book *model.Book) ([]string, error) {
	var found []string
	for _, name := range azw3CandidateNames(book) {
		exists, err := utils.IsExists(name)
		if err != nil || !exists {
			continue
		}
		abs, err := filepath.Abs(name)
		if err != nil {
			return nil, fmt.Errorf("计算输出文件绝对路径失败: %w", err)
		}
		found = append(found, abs)
	}
	if len(found) == 0 {
		return nil, fmt.Errorf("转换没有产出任何文件(%s)", book.Out)
	}
	return found, nil
}

// azw3CandidateNames 列出需要检查的产物文件名:epub 、azw3(含分卷)、mobi。
func azw3CandidateNames(book *model.Book) []string {
	names := []string{book.Out + ".epub", book.Out + ".azw3"}
	// 分卷数量由章节数直接算出,不用猜上限也不用 glob。
	chunks := (model.SectionCount(book.SectionList) + converter.Azw3ChunksSize - 1) / converter.Azw3ChunksSize
	for i := 1; i <= chunks; i++ {
		names = append(names, fmt.Sprintf("%s_%d.azw3", book.Out, i))
	}
	return append(names, book.Out+".mobi")
}

// summarizeProducts 给工具结果拼一句人话。拆卷时只报第一个文件等于把剩下的卷藏起来,
// 调用方(模型)需要完整列表才能把所有卷都给用户。
// 非致命提示也拼进去,否则用户会以为封面真的生成了。
func summarizeProducts(bookname string, files, warnings []string) string {
	text := bookname
	if len(files) > 1 {
		text = fmt.Sprintf("%s(共 %d 个文件: %s)", bookname, len(files), strings.Join(files, "、"))
	}
	for _, w := range warnings {
		text += "\n提示: " + w
	}
	return text
}
