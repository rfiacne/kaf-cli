# kaf-cli 桌面 GUI 设计

- 日期：2026-12-08
- 状态：待用户确认
- 视觉稿：`kaf_cli.html`（仓库根，794 行）——仅作布局与配色参考，不进产品
- 前端引擎：MyGo（`github.com/egoist/mygo`），原生 UI 模式（`package ui`）

## 1. 目标

给 kaf-cli 一个 Windows 桌面外壳：拖入 TXT、调参数、看日志、出 epub/azw3/mobi。
GUI 不重新实现任何转换逻辑，转换一律走库调用。

顺带补三个只有 GUI 才值得做的能力（用户已确认）：

1. 强制指定文本编码（现在只能自动探测）。
2. 格式多选（现在 `Format` 是单值枚举，组合表达不全）。
3. 参数与窗口偏好的持久化。

## 2. 非目标

- 不做在线封面（orly）的真实预览。要真图就转换完去看文件。
- 不做视觉稿里的窗口外观切换（`os-style-btn`）、壁纸切换（`bg-style-btn`）：
  原生窗口由系统绘制，这两组控件是网页 mock 的道具。
- 不引入 Tailwind / lucide / jszip / Google Fonts 等 CDN 依赖。原生渲染用不到。
- 不做系统通知（`Application.IsActive()` 那套留到后面）。
- 不改转换产物的任何行为：同一个 `Book` 配置，GUI 与 CLI 产出字节一致。

## 3. 技术选型与已验证事实

| 事实 | 依据 |
| --- | --- |
| MyGo 没有 `v1.0.0` 标签，v1.0.0 线最新发布为 `v1.0.0-beta.6` | `go list -m -versions github.com/egoist/mygo`（91 个版本，v1.x 只有 beta.1–beta.6） |
| Windows 桌面**不需要 CGO** | 全仓唯一的 `#cgo` 指令在 `internal/mobile`（`-landroid -llog`） |
| 也不需要 WebView2 / Node / Bun（那是 web 前端模式的要求） | README：WebView2 一句出现在 web frontend 语境 |
| 系统级文件拖拽可用（含 Windows） | `ui.Box().OnFileDrop(func(files []string))`；`internal/e2e/hooks_windows_test.go` 走 `win.TestDropFiles` |
| 原生文件选择框 | `mygo.Dialog.Open(OpenDialogOptions{...})`（`dialog.go`，阻塞式，任意 goroutine 可调），`FileFilter{Extensions: []string{"txt"}}` |
| Toast / 带按钮的 Toast | `ui/toast.go`：`(*ui.Context).Toast` / `ToastAction` / `AddToast` |
| 剪贴板是一等 API | 根包 `clipboard.go` + `examples/clipboard`（具体调用点在实现时定） |
| 进度输出是纯文本行 | `internal/progress/progress.go`：`Printer` 只有 `Printf`/`Println`/`Raw()`，无 ANSI、无 `\r`，写错静默忽略 |
| `internal/progress.Printer` 外部 module 构造不出来 | 包路径 `github.com/ystyle/kaf-cli/internal/progress`，跨 module 禁止 import `internal/` |
| 现成应用图标 | `assets/kaf.ico` |

MyGo 开发/发布入口：`go tool mygo dev`（热重载）、`go tool mygo build`、`go tool mygo doctor`。
原生脚手架极简：`cmd/mygo/template/native/{main.go,main_test.go,mygo.json,gitignore}`。

## 4. 模块拓扑

`gui/` 是独立 Go module：`module github.com/ystyle/kaf-cli/gui`，
`require github.com/ystyle/kaf-cli v0.0.0` + `replace github.com/ystyle/kaf-cli => ../`。

理由：MyGo 会带入 x/net v0.59.0、x/text v0.43.0 及渲染层一整套依赖，不该出现在
一个被别人 import 的库的 `go.mod` 里。副作用（好的）：嵌套 module 不被根目录的
`go build ./...` / `go vet ./...` / `go test ./...` 覆盖，现有 CI 与 `just gate` 行为不变。

```mermaid
flowchart LR
  F["拖拽 / Dialog.Open"] --> S["AppState: []*Book + 选中项"]
  F --> E["kafcli.Check：编码与书名探测"]
  E --> S
  T["四页表单"] <--> S
  S --> C["kafcli.Convert(ctx, book)"]
  C --> R["kafcli.NewPrinter(pipe)"]
  R --> L["日志 signal + 阶段进度"]
  S --> CMD["kafcli.NewBookFlags → 命令预览"]
```

单一状态源：命令预览、试解析、实际转换都读同一个 `*Book`，不存在两套参数表达。

## 5. 文件布局

```
gui/
  go.mod            module + replace ../
  mygo.json         应用元数据（名称 / 标识 / 图标 assets/kaf.ico）
  main.go           Application.Run + NewWindow + 主题装配
  theme.go          覆盖 ui.DarkTheme 的 palette token
  state.go          AppState：队列 store、选中项、日志与进度 signal、转换 goroutine + cancel
  convert.go        调 kafcli.Convert / Preview；Printer → io.Writer 桥接   ← 零 ui import
  cli.go            Book → kafcli.NewBookFlags → 命令行字符串                ← 零 ui import
  view.go           窗口骨架：Toolbar + Tabs + TabPanels + 底部状态条
  view_queue.go     页 1 转换队列
  view_chapters.go  页 2 章节与正则
  view_design.go    页 3 封面与排版
  view_console.go   页 4 CLI 与日志
  cli_test.go  state_test.go  convert_test.go
```

边界规则（决定可测性）：`convert.go` / `cli.go` 不 import `ui`，纯函数 + `io.Writer`，
`go test` 不开窗口；`view_*.go` 只读写 `state.go`，互相不 import；
`state.go` 是唯一同时碰 UI 信号与转换逻辑的地方。

## 6. 核心库改动（6 处，全部向后兼容）

| 位置 | 改动 |
| --- | --- |
| `kaf.go` | `func NewBookFlags(book *Book) *flag.FlagSet`：把 `cmd/cli/main.go:45-74` 原样搬进根包，作为参数定义的唯一来源（24 个 flag + 废弃别名 `-unknow-title`），并新增 `-encoding` |
| `kaf.go` | `func NewPrinter(w io.Writer) *progress.Printer`：外部 module 注入进度的唯一入口 |
| `internal/model/book.go` | 新增 `Encoding string`（空 = 自动探测），`SetDefault` 不做特殊处理 |
| `internal/core/parser.go:57` | `charset.DetermineEncoding(head, "text/plain")` 外包一层：`Encoding` 指定时跳过探测，直接选对应解码器 |
| `internal/converter/dispatcher.go:125` | `formatsToBuild` 支持逗号列表（`"epub,azw3"`）；单值与未知取值行为不变（未知仍 = 全部） |
| `internal/converter/dispatcher.go:80` | kindlegen 特判从「`Format == "mobi"`」改为「要产 mobi」 |

同步文案（这个仓库的规矩：改一处行为要说四处）：`cmd/cli` 的 usage、`internal/mcp/service.go:77`
的 format 描述、README、CHANGELOG。

`cmd/cli/main.go` 改为使用 `kafcli.NewBookFlags`，删掉本地那份。

## 7. 界面

`ui.Tabs` + `ui.TabPanels` 四页，对应视觉稿的四个 view。

| 视觉稿 | 组件 |
| --- | --- |
| `dropzone` | `ui.Box().OnFileDrop(func(files []string))`，只收 `.txt` |
| `file-picker` | `mygo.Dialog.Open`（放 goroutine，避免卡 UI 线程） |
| `queue-list` | `ui.List` + `ui.MoveItems`（虚拟化 + 拖拽排序） |
| `f-bookname` / `f-author` | `ui.Form` + `ui.Field` + `ui.TextInput` |
| `f-lang` / `f-encoding` / `f-align` | `ui.Select` |
| `fmt-epub` / `fmt-azw3` / `fmt-mobi` | 三个 `ui.Checkbox` → `Book.Format` 逗号列表 |
| `f-match` / `f-vol-match` / `f-exclude` / `f-unknown` | `ui.TextInput`；正则即时 `regexp.Compile`，失败标红不弹窗 |
| `regex-match-count` / `regex-chapter-list` | 「试解析」→ `kafcli.Preview(ctx, book)` → `ui.Table` + 计数（不产文件，可反复点） |
| `f-orly-color` / `f-orly-idx` | `ui.ColorWell` + `ui.NumberInput`（0–41，`-1` 随机） |
| 封面卡片 | `ui.Column` + 背景色 + `ui.Text`（书名/作者），选本地图片时换 `ui.Image`；开 orly 时卡片注明「示意：动物图案由在线服务决定」 |
| `f-indent` | `ui.NumberInput` |
| `f-lh` / `f-bottom` / `f-title-size` | `ui.TextInput`（值是 `1.8rem`、`1em` 这类带单位串） |
| `f-css` | `ui.TextArea`，等宽字体 |
| `cli-preview` + 复制 | 只读 `ui.TextArea` + 复制按钮 → 剪贴板 → `c.Toast("已复制")` |
| `console-pane` | `ui.List` + `ui.NewScrollState` 自动置底，上限 2000 行，超出丢头部 |
| `total-progress` / `progress-pct` | `ui.ProgressBar` + 阶段文案 + `ui.Spinner` |

### 队列语义

队列是 `[]*kafcli.Book`，右侧表单绑定选中项——否则多本书会全叫同一个名字。
排版参数共用，书名 / 作者 / 编码 / 输出名逐本独立。
转换在单个 goroutine 里逐本串行（并发会抢 kindlegen 和 CPU）；
取消 = `context.CancelFunc`，当前本中断、后续本标记跳过。
`-out` 不在 GUI 暴露：多本书共用一个输出名会互相覆盖，留空走库的默认（txt 同名）。

## 8. 进度

核心库不报百分比，28 个输出点全是阶段行（`正在读取txt文件...` / `匹配章节: N` /
`正在生成epub` / `正在生成电子书...` / `正在生成mobi...` / `转换完成! 总耗时:`）。

采用**阶段进度**：GUI 定义阶段序列（解析 → epub → azw3 → mobi → 完成），
用日志关键词推进，进度 = 已完成阶段 / 总阶段。mobi 阶段（kindlegen 黑盒，
`mobi_utils.go:27` 自陈「大约耗时1-10分钟」）显示不确定动画，不假装在爬。
关键词表与文案表复用同一份定义。

不引入 `OnProgress` 回调：为一个给不全的百分比付核心 API 的代价不值，
且界面上会混两种进度语义。

## 9. 完成后与偏好

- 完成后：日志 + `ui.ToastAction`，动作是「打开所在文件夹」。
- 持久化：用 `plugins/preferences` 记住排版参数、语言、编码、上次输出目录、窗口尺寸位置。

## 10. 风险与未验证项

| 风险 | 处理 |
| --- | --- |
| MyGo 是 `v1.0.0-beta.6`，API 可能在小版本间漂移 | `gui/go.mod` 钉死 beta.6，不用 `latest`；升级单独提一次改动 |
| 中文默认字体渲染未验证 | 骨架阶段第一件事就是渲染中文；不行就 `ui.RegisterFont` 打包一个字体 |
| `ui.List` 等泛型签名与实际用法待确认 | 写第一版列表时以 `examples/gallery` 为准 |
| 剪贴板与 preferences 的确切调用名待确认 | 实现时读 `clipboard.go` / `plugins/preferences`，不猜 |
| `go tool mygo build` 在 Windows 的产物形态（安装包 vs 裸 exe）未验证 | 先保证 `go build` 出可执行文件，打包按 `docs-zh/distribution.md` 再做 |
| kindlegen 缺失时 mobi 直接失败 | GUI 不预装、不下载，只在日志里给出库的原始报错 |
| 本环境无法跑 GUI 的 e2e（无显示环境） | 交付前由用户执行 `just gui-dev` 目视验收；纯逻辑部分用 `go test` 覆盖 |

## 11. 决策记录

| 决策 | 理由 | 否决的替代 |
| --- | --- | --- |
| 原生 UI（`package ui`）而非 web 前端 | 单二进制、无 WebView2/Node 依赖、无 CDN 离线问题 | web 模式复用 HTML 视觉稿（要带浏览器内核，体积与依赖都涨） |
| `gui/` 独立 module + `replace` | 不把 MyGo 依赖塞进库的 `go.mod`；根 CI 不受影响 | 同 module（污染库依赖树） |
| 库调用而非 spawn `kaf_cli.exe` | 结构化取消与进度已在库里；spawn 要解析 stdout、还会弹控制台 | spawn CLI（预览绝对不漂但进度倒退） |
| 参数表搬进根包 `NewBookFlags` | CLI 与 GUI 共用一份定义，预览不可能说谎 | GUI 手写映射（人肉契约）；删掉预览（无价值） |
| `NewPrinter(io.Writer)` | `internal/progress` 跨 module 不可 import，没有它 GUI 注入不了进度 | 在 `Book` 上再加 `io.Writer` 字段（两个真源） |
| 新增 `Book.Encoding` + `-encoding` | 探测错误时用户要有逃生口，GUI 里比 CLI 里更值钱；约 10 行 | 删掉该控件；只显示探测结果 |
| `Format` 支持逗号列表 | 「epub + azw3 但不要 mobi」是真实需求，mobi 依赖外部转换器且慢 | GUI 改单选；复选框降级映射（UI 撒谎） |
| 封面卡片本地绘制 | 改色/改书名即时响应，不把第三方服务放进核心交互路径 | 调在线 orly 真预览（慢、依赖外网） |
| 阶段进度条 | 与真实可知信息一致，不动核心库 | 无百分比；`OnProgress` 核心回调 |
