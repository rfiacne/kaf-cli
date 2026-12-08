# kaf-cli 桌面 GUI 实施计划

设计见 `docs/plans/2026-12-08-kaf-cli-gui-design.md`。每阶段末尾的验收命令必须实际跑过再进下一阶段。

约定：根目录的门禁是 `just gate`（`fmt-check vet lint test vuln tidy-check build`）；
`gui/` 是嵌套 module，根目录的 `go vet ./...`、`golangci-lint run ./...`、`go mod tidy -diff` 都覆盖不到它，
必须单独跑（`gofmt -l .` 例外，它按文件走，会覆盖 `gui/`）。

## P0 环境（有安装动作，先征得同意）

1. `go install github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.6`（装到 `GOBIN`，用户级，不碰系统）
2. `mygo doctor` / `go version` 记录环境

验收：`mygo version` 输出版本；无 CGO/MSVC 依赖告警。
不做这步也能写代码（`go build` 就够），但 `mygo dev` 热重载和 `mygo build` 打包需要它。

## P1 核心库改动（先测试后实现）

按设计第 6 节六处改动。顺序：

1. `internal/converter/dispatcher.go`：`formatsToBuild` 表驱动测试先写
   （`epub` / `mobi` / `azw3` / `epub,azw3` / `epub,mobi` / `all` / 空串 / 未知值 `epubb`）
   → 实现逗号列表解析 → 改 `:80` kindlegen 特判为「要产 mobi」
2. `internal/model/book.go` + `internal/core/parser.go:57`：`Encoding` 字段
   → 测试：GBK 字节流在 `Encoding="utf8"` 下不再走探测、`Encoding=""` 行为不变、BOM 仍被剥掉
3. `kaf.go`：`NewBookFlags`（从 `cmd/cli/main.go:45-74` 搬）+ `NewPrinter`
   → 测试：flag 名单快照（含 `-encoding`、废弃别名 `-unknow-title`）；解析结果落进 `Book` 字段
4. `cmd/cli/main.go` 改用 `kafcli.NewBookFlags`，删本地副本
5. 文案同步：`cmd/cli` usage、`internal/mcp/service.go:77` format 描述、README、CHANGELOG

验收：`just gate` 全绿；`go run ./cmd/cli -h` 出现 `-encoding` 且 `-format` 说明含逗号列表；
`gofmt -l .` 空输出；`git diff --stat` 行数与改动范围相符（防止行尾被改导致全文件重写）。

## P2 GUI 骨架

`gui/`：`go.mod`（replace `../`）、`mygo.json`（名称 / 标识 / `assets/kaf.ico`）、
`main.go`、`theme.go`、`view.go`、四页空壳。

第一件事不是画界面，是**渲染中文**：窗口里放一句中文 + 一段正文，`go run .` 目视确认字体正常；
不行就 `ui.RegisterFont` 打包一个中文字体（决定要不要往 `gui/assets/` 放字体文件，体积 +数 MB）。

验收：`cd gui && go build ./...` 通过；窗口能开、中文不缺字；四页可切换。

## P3 状态与队列（页 1）

`state.go`：`AppState`（队列 `[]*kafcli.Book`、选中项 signal、日志 signal、阶段 signal）。
`view_queue.go`：`OnFileDrop` + `Dialog.Open` 收 `.txt` → 每本调 `kafcli.Check` 探编码与书名
→ `ui.List` + `ui.MoveItems`；逐本元数据表单（书名 / 作者 / 语言 / 编码）。

验收：拖入 3 个 txt 出 3 条队列项、书名各自正确；重复拖入不产生重复项；
非 `.txt` 被忽略并在日志里说明。

## P4 章节与正则（页 2）

四个正则字段即时 `regexp.Compile` 校验；「试解析」→ `kafcli.Preview(ctx, book)` → `ui.Table` + 计数。
`Preview` 可能耗时，放 goroutine + 可取消。测试已写好（`gui/view_chapters_test.go`，当前红灯：缺 `queueItem` 字段与 `tryParse`），缺口清单见 `docs/plans/2026-12-08-kaf-cli-gui-progress.md`。

验收：对一个已知结构的 GBK txt 点试解析，章节数与 CLI `kaf-cli -filename x.txt` 输出的「匹配章节: N」一致。

## P5 封面与排版（页 3）

排版表单 + 封面来源（本地图片 / none / orly）+ 作者色 + 色板序号 + 本地封面卡片绘制。
`f-lh` / `f-bottom` / `f-title-size` 用 `ui.TextInput`（带单位串），`f-indent` / `f-orly-idx` 用 `ui.NumberInput`。

验收：改作者色 / 书名 / 作者时卡片即时更新；选 none 时 `Book.Cover == "none"`。

## P6 转换执行与进度（页 4 上半）

`convert.go`：串行队列、`context` 取消、`kafcli.NewPrinter(pipe)` 桥接到日志 signal、
阶段关键词表（解析 / epub / azw3 / mobi / 完成）、mobi 段不确定动画。

验收：`convert_test.go` 覆盖「日志行 → 阶段推进」的纯函数；
实跑一本只勾 epub+azw3 的书，产物落在预期目录、日志出现「转换完成! 总耗时:」、
中途点取消能停在解析或 epub 段且不崩。

## P7 命令预览（页 4 下半）

`cli.go`：`Book` → `kafcli.NewBookFlags` 的 flag 名单 → 命令行字符串（只列与默认值不同的项）。
复制按钮 → 剪贴板 → Toast。

验收：`cli_test.go` 表驱动（默认配置只出 `-filename`；勾 epub+azw3 出 `-format epub,azw3`；
指定编码出 `-encoding`）；预览复制后可在记事本粘贴验证。

## P8 完成后动作与偏好

Toast「打开所在文件夹」；`plugins/preferences` 持久化排版参数 / 语言 / 编码 / 上次输出目录 / 窗口尺寸位置。

验收：改参数、关窗、重开，参数与窗口位置保留。

## P9 打包与文档

1. `gui/go.mod` tidy：`cd gui && go mod tidy -diff`
2. `cd gui && golangci-lint run ./...`（沿用根 `.golangci.yml`）
3. `cd gui && go build -trimpath -o dist/kaf-gui.exe .`
4. `mygo build` 产物形态按 `docs-zh/distribution.md` 验证（安装包 / 裸 exe）
5. `justfile` 加 `gui-dev` / `gui-build` / `gui-test` / `gui-lint`，不动现有目标
6. README 增「桌面 GUI」小节（截图 + 构建方式）；`.github/workflows/ci.yml` 是否加 gui job 单独决定

验收：`just gate` 仍全绿（根模块不受影响）；`just gui-test`、`just gui-build` 可用。

## 交付时如实报告

- 中文渲染与整体观感需用户 `just gui-dev` 目视确认（本环境无显示，跑不了 GUI e2e）。
- MyGo 为 `v1.0.0-beta.6`（不存在 `v1.0.0` 标签）。
- mobi 需要外部 kindlegen，缺失时报错来自库本身。
