# 架构说明

kaf-cli 把 txt 小说转成 epub / azw3 / mobi。本文描述代码分层、依赖规则和常见改动的落点，
维护时请保持文中规则不被悄悄破坏（`just arch-check` 会在 CI 里拦掉最容易被破坏的一条）。

## 分层与职责

```
        cmd/cli          cmd/mcp          lib/(cgo 动态库)        gui/(独立 Go module)
          │                 │                  │                     │
          ▼                 ▼                  ▼                     │ 只许 import
      ┌─────────────────────────────────────────────┐                │ 根包 github.com/
      │        根包门面 kafcli(kaf.go)              │◀───────────────┘ ystyle/kaf-cli
      │  对外 API:Convert/Check/Parse/NewBookFlags  │
      └─────────────────────────────────────────────┘
          │              │                 │
          ▼              ▼                 ▼
   internal/core    internal/converter   internal/mcp
   (流程编排)        (格式写出)          (stdio MCP 服务)
          │              │                 │
          ▼              ▼                 ▼
   internal/model ◀── 依赖底座,谁都可以 import 它,它谁都不 import
          │
          ├── internal/style     (CSS 组装,无内部依赖)
          ├── internal/progress  (进度输出,无内部依赖)
          ├── internal/utils     (无业务语义的通用小工具,无内部依赖)
          ├── internal/analytics (GA4 埋点上报,无内部依赖)
          ├── internal/cover     (orly 在线封面生成,只依赖 utils)
          └── internal/kindlegen (kindlegen 查找与执行,只依赖 utils)
```

箭头方向 = import 方向；任何一条边都不允许反向。

| 位置 | 职责 |
| --- | --- |
| `kaf.go`（根包 `kafcli`） | 对外门面：`Convert` / `Check` / `Parse` / `DetectBookMeta` / `NewPrinter` / `NewBookFlags` / `SetDefault`，把 `internal/*` 的类型与函数转出去给模块外调用方（gui、以及想直接 import 根库的人）。`internal/` 下的包外部无法 import，所以对外暴露的东西必须从这里过一道。 |
| `internal/model` | 依赖底座：`Book` / `Section` 数据结构、默认值（`SetDefault`）、进度输出接口 `Printer`。只依赖标准库，**不 import 任何 internal 包**。 |
| `internal/core` | 流程编排：`Check`（校验、识别书名作者、封面、编译正则）→ `Parse`（读文件、识别编码、切章节）。 |
| `internal/converter` | 格式写出：epub（go-epub fork）、azw3 / mobi（第三方库）、kindlegen 转换、多格式调度与失败聚合（`Dispatcher`）。CSS 组装在这里（`styleOptions`）。 |
| `internal/style` | 电子书 CSS 模板与拼装（`Options`、`Finalize`）。 |
| `internal/progress` | 人类可读进度输出（`Printer`：Printf / Println / Raw）。库代码不直接写 stdout，输出一律由调用方注入。 |
| `internal/utils` | 只放无业务语义的通用小工具:路径存在性 `IsExists`、文件名清理 `SanitizeFileName`、环境变量 `GetEnv`。 |
| `internal/cover` | orly 在线封面生成(`GenCover`):请求、下载、落盘到专用临时目录;颜色解析私有。 |
| `internal/kindlegen` | mobi 转换的外部工具链:查找 kindlegen(`LookKindlegen`)与执行外部命令(`Run`)。 |
| `internal/analytics` | 可选的 GA4 Measurement Protocol 使用统计。尽力而为，失败不影响转换；`KAF_CLI_TELEMETRY=off` / `KAF_CLI_NO_TELEMETRY=1` 关闭。 |
| `internal/mcp` | stdio 型 MCP 服务实现（工具定义、参数映射、单实例锁）。 |
| `cmd/cli` | 命令行入口:参数解析、拖拽/交互模式、退出码。参数定义来自 `kafcli.NewBookFlags`,转换走根包门面 `Check`/`Parse`/`Build`(分步走,因为 Check 之后要埋点与打印书籍信息);仓库内 import 只有根包与 `internal/analytics`。 |
| `cmd/mcp` | MCP 服务入口（`kaf-mcp`），薄壳，逻辑在 `internal/mcp`。 |
| `lib/` | cgo 导出(`KafConvert` / `KafPreview`),编成动态库给其他宿主。与 cmd/cli 同样走根包门面(Check/Parse/Build,进度输出丢弃)。可测逻辑刻意下沉到普通 Go 函数(cgo 不能写 `_test.go`)。 |
| `gui/` | 桌面 GUI，**独立 Go module**（`package main`，界面引擎 MyGo）。转换在本进程内调根包 `kafcli`，参数、日志、进度与 CLI 同一份代码。 |
| `tools/archcheck` | 依赖边界检查程序，`just arch-check` 与 CI 都跑它（见下）。 |
| `skills/kaf-cli/` | Agent Skill：`SKILL.md` + `references/cli-reference.md` 等，面向 AI 助手的使用说明。 |
| `.github/workflows/ci.yml` | CI 门禁，三个 job（见「构建与验证」）。 |
| `justfile` | 本机任务入口（fmt / vet / lint / test / gate / gui-* / arch-check）。 |

## 依赖规则

1. **internal 包不互相循环。** `internal/model`、`internal/style`、`internal/progress`、
   `internal/utils`、`internal/analytics` 是底座(只依赖标准库),可以 import 它们;
   `internal/cover`、`internal/kindlegen` 在 utils 之上(只依赖 utils 与标准库);
   `core` / `converter` / `mcp` 是编排层,可以 import 封面、kindlegen 与底座;
   根包门面在它们之上。反向 import 一律不允许。
2. **gui 只能 import 根包 `github.com/ystyle/kaf-cli`，禁止
   `github.com/ystyle/kaf-cli/internal/...`。** gui 是独立 module，物理上就摸不到
   internal 的导出面之外的东西；需要 Printer 之类的类型用 `kafcli.NewPrinter` 的返回值
   （gui 里连 `*progress.Printer` 这个类型名都写不出来，只能 `:=` 推导）。
   `just arch-check` / CI 的 arch-check 步骤拦这条。
3. **gui 的等价命令行预览必须从 `kafcli.NewBookFlags` 派生**（`gui/cli_preview.go`），
   不许手抄参数表——否则命令行加参数后界面会悄悄漂移。
4. **`gui/go.mod` 必须保留三条声明**：
   - `replace github.com/ystyle/kaf-cli => ../`（源码直连，GUI 与 CLI 用同一份库）；
   - go-epub 的 `replace`（与根 go.mod 一致，固定到 ystyle 的 fork）；
   - `tool github.com/egoist/mygo/cmd/mygo`（`go tool mygo dev/build`）。
   注意 `go mod tidy` 会丢第一条 replace，tidy 后要检查补回。

## 常见改动配方

**加一个 CLI 参数**（例：`-foo`）：

1. `internal/model/book.go`：`Book` 加字段；需要默认值就在 `SetDefault` 里加。
2. `kaf.go`：`NewBookFlags` 里 `fs.StringVar(&book.Foo, "foo", ...)` 绑定字段
   （参数名、默认值、环境变量默认值只在这一处维护）。
3. 有默认值/环境变量逻辑的，看同类参数的先例放在 `internal/core/convert.go` 的
   `setDefaultValues`（Check 阶段兜底）还是 model 的 `SetDefault`。
4. 消费该参数：`internal/core` 或 `internal/converter`。
5. GUI 设置页（如需暴露给用户）：`gui/view_defaults.go`（表单）+ `gui/prefs.go`
   （持久化）+ `gui/convert.go`（设置 → Book 字段的映射）。
6. 「等价命令行」预览（`gui/cli_preview.go`）不用改，它从 `NewBookFlags` 派生，自动跟上。
7. 文档：`skills/kaf-cli/references/cli-reference.md`（对外使用说明）；README 视情况。

**改进度输出的方法签名**：`internal/progress.Printer` 与 `internal/model.Printer`
接口是同一组方法的两侧，改签名时 model 包会编译报错，跟着改调用方即可。
进度输出未注入（nil）时必须静默：取进度输出一律用 `book.Progress()`，不要裸用
`book.Printer` 判 nil。

## 构建与验证

根模块（`go 1.23.1`）：

```sh
gofmt -l .                # 必须空
go vet ./...
go test -race -count=1 ./...
golangci-lint run ./...   # 配置在 .golangci.yml
just arch-check           # 依赖边界检查
```

gui 模块（`go 1.27.4`，版本按 `gui/go.mod`）：

```sh
cd gui
gofmt -l .                # 必须空
go vet ./...
go test -race -count=1 ./...
```

打包 GUI：`just gui-build`（产物在 `gui/build/`）。

CI（`.github/workflows/ci.yml`）三个 job：

| job | 名称 | 内容 |
| --- | --- | --- |
| `test` | Build and test | ubuntu + 根模块 go.mod 的 Go 版本：gofmt、tidy、vet、build、test -race、覆盖率 |
| `lint` | golangci-lint | 钉 v2.15.0，与本机 `just lint` 同版本（换版本要一起改，见文件内注释） |
| `gui` | GUI (gui module, Windows) | windows + gui/go.mod 的 Go 版本：gcc 自检、gofmt、tidy、vet、build、test -race、arch-check |

## 本机环境注意

- `go` 必须用官方 `C:\Program Files\Go\bin\go.exe`（PATH 上 scoop 装的 go 会崩）：
  命令前可 `export PATH="/c/Program Files/Go/bin:$PATH"`。
- 离线时加 `GOPROXY=off`（模块缓存已全）。
- 关文件不要写 `_ = f.Close()`：`.golangci.yml` 开了 errcheck `check-blank: true`，
  按 `internal/core/parser.go` 的 `closeFile(f, err)` 口径处理关闭错误。
- `docs/plans/` 是历史任务报告，只增不改，别当活文档维护。
