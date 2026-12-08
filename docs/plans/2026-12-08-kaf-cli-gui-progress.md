# kaf-cli 图形界面 · 进度交接（2026-12-08 12:24）

设计：`docs/plans/2026-12-08-kaf-cli-gui-design.md`　计划：`docs/plans/2026-12-08-kaf-cli-gui-plan.md`（P0–P9，用户已批准）
引擎：MyGo `github.com/egoist/mygo` **v1.0.0-beta.6**（没有 v1.0.0 标签）。GUI 是**独立 Go module**：`gui/`，靠 `replace github.com/ystyle/kaf-cli => ../` 用本仓库。

## 一句话现状

核心库改造（P1）与队列页（P2/P3）已验证完成；转换运行器（P6）与命令行预览（P7）代码已写完并全绿；**P4「章节与正则」页正处于红灯：测试刚写好，实现还没有**，所以此刻 `cd gui && go test ./...` 连编译都过不了（`go build ./...` 本身是过的，测试文件不参与 build）。P5、P8、P9 未开始。全部工作未提交。

## 立即下一步（新会话从这里开始）

```bash
cd gui && go test ./... -count=1        # 现在是编译失败（缺字段与方法）,不是断言失败
```

红灯来自 `gui/view_chapters_test.go`（4 个测试，尚未运行过一次）。要让它们变绿需要：

1. `gui/state.go` 的 `queueItem` 增字段（全部 `ui.NewSignal`）：
   `match / exclude / unknown *ui.Signal[string]`、`separate *ui.Signal[bool]`、
   `parsing *ui.Signal[bool]`、`parseResult *ui.Signal[string]`、`parseList *ui.Signal[string]`。
   `newItem()` 里初始化；`match/exclude/unknown` 用 `kafcli.SetDefault` 后的值当初始值（与命令行默认一致）。
2. `gui/convert.go` 的 `(*queueItem).bookOf()` 里把这些值写进 `kafcli.Book`：`Match`、`ExclusionPattern`、`UnknownTitle`、`SeparateChapterNumber`（`VolumeMatch` 同理）。空串表示沿用默认，不要覆盖成空。
3. `(*app).tryParse(it *queueItem)`：同步方法即可（测试直接调用它）。
   - `it.parsing.Get()` 为真时**立刻返回**，什么都不改（见 `TestTryParseIgnoresWhileRunning`）。
   - 用 `it.bookOf()` 拿书 → `sections, err := kafcli.Preview(ctx, book)`（它走完 Check → Parse 并返回章节列表，**不生成任何文件**，就是为试解析准备的）→ 成功时 `parseResult` 写「命中 N 章」（测试断言含 `2 章`）、`parseList` 写前 20 章标题（须含 `第一章 开端`）；
   - 失败（文件被删、`ErrNothingParsed`）时 `parseResult` 写失败原因、`parseList` 清空（`""`）。
   - 试解析不得生成任何文件（`Preview` 本身不写；不要顺手调 `Build`）。
4. `gui/view_chapters.go` 现在只是占位文案，替换成表单；**必须保留子串「章节标题正则」**（`view_test.go` 的 `TestTabs` 靠它）；试解析按钮 `OnClick` 里起 goroutine 调 `a.tryParse(it)`（按钮文案 `试解析`），解析中禁用按钮并显示「解析中…」。

## 之后还剩

- **P5 封面与排版页**：`gui/view_design.go` 仍是占位；保留子串「封面可选本地图片」。需要 `-cover`（本地图片选择器 / `orly` 色卡 / 不加）、`-cover-orly-color`、`-cover-orly-idx`、`-align`、`-indent`、`-line-height`、`-title-size`、`-font`、`-custom-css`，并接进 `bookOf`。封面卡片靠本地图片 + 当前书名/作者/作者色自己画（`Preview` 只返回章节列表,与封面无关）。
- **P8 转换完成提示与偏好持久化**：完成后 toast + 用 `plugins/preferences` 记住窗口大小/上次输出目录/常用参数。系统通知 v1 不做（用户已确认）。
- **P9 打包与文档**：`just gui-build` 出带图标的 exe（MyGo 用 `//go:embed` + 自带打包流程，需查证 `go tool mygo` 的 build/打包参数）；README 增「图形界面」章节；`gui/README.md`。
- **复制按钮**：`ui.Clipboard` 有 `SetData(transfer.Data)`，但取实例的方式与 `transfer` 纯文本构造还没查证（CLI 预览页和日志面板都需要复制按钮）。

## 已验证完成的部分

- **P1 核心库（6 项向后兼容改动）**：`kafcli.NewBookFlags(book *Book) *flag.FlagSet`（从 `cmd/cli/main.go` 搬出来，CLI 与 GUI 共用）、`kafcli.NewPrinter(w io.Writer) *progress.Printer`、`model.Book.Encoding string` + `internal/core/parser.go` 里用 `charset.Lookup` 走强制编码、`Convert` 入口 `validateEncoding`、`internal/converter/dispatcher.go` 支持 `-format epub,mobi` 逗号列表（kindlegen 门控改为「会产出 mobi」而非 `Format=="mobi"`）、文档同步（CLI usage / `internal/mcp/service.go` / README / 3 个 skill 文档）。
  MCP 的 `Format` 枚举**故意保持单值**，只在描述里提逗号列表。
  验证：gofmt / vet / build / `go mod tidy -diff` 干净，golangci-lint 0 issues，`go test -race -shuffle=on ./...` 268 passed。
- **P2/P3 队列页**：添加/拖入（`-filename` 是唯一入口）、每本一份的表单控件、删除/清空、`ui.List` 拖拽排序、状态列。验证：`gui` 测试全绿。
- **P6 转换运行器** `gui/convert.go` + `gui/convert_test.go`（7 个测试，跑真实 `kafcli.Convert`，无假对象）：串行、单 `context.CancelFunc`、失败继续跑完并汇总、取消记「已取消」、`cleanError` 压平空白截断 120 rune。
- **P7 命令行预览** `gui/cli_preview.go` + `gui/cli_preview_test.go`（3 个测试）。
- 最后一次全量：`gui/` 16 tests passed（P4 测试写进去之前的状态）。

## 必须知道的坑（都踩过）

- **`kafcli.NewBookFlags` 注册参数时会把绑定字段刷成默认值**（`StringVar` 的语义）。`renderCommand` 的做法：在 `view := book` 副本上注册，注册完 `view = book` 还原；参数的 Value 指针指着这些字段，还原后 `VisitAll` 读到的才是真实设置。
- **`internal/progress.Printer` 没有任何进度数字 API**（只有 `New/Nop/Printf/Println/Raw`），kaf-cli 全程只打印人话（`正在读取txt文件...`、`匹配章节: N`、`转换完成! 总耗时: …`）。进度条只能由 GUI 自己算 `done/total`；`gui/state.go` 因此**不再 import kafcli**。
- **`ui.ProgressBar` 的值域是 0..1**，且 `*Signal[int]` 不满足它的 `FloatValue` 约束 → `percent` 必须是 `*ui.Signal[float64]`。
- MyGo 布局写法：`ui.Row()/ui.Column()` **不接受参数**，要 `.Style(...).Children(func(){...})`；样式里没有 `s.Flex`（用 `s.Grow(n)`）、没有 `Padding`（只有 `PaddingX/PaddingY`）；颜色 `style.RGB` / `style.Hex`；没有 `ui.Box` / `ui.Separator`（用 `ui.Divider`）。
- 测试里读信号用 `.Get()`，`Click()` 里改状态用 `sig.Update(func(T) T)`，否则 `tester.Untracked()` 会报错。
- `gui/go.mod` 需要**同时**镜像根 `go.mod` 的两个 replace：`replace github.com/go-shiori/go-epub v1.2.1 => github.com/ystyle/go-epub v0.0.0-20250425133851-dba4e6a949ec` 和 `replace github.com/ystyle/kaf-cli => ../`；后者在 `go mod tidy` 后会被丢弃，手动补回。
- 行尾符：仓库有 `.gitattributes`（`* text=auto eol=lf`）但本地 `core.autocrlf=true`，`gofmt` 会把 CRLF 文件整个列出。写完文件用 `gofmt -l .` 确认干净。
- `just gate` 会跑到一个 ohmygo 脚手架遗留目标：`justfile:build` 的 recipe 是 `go build -trimpath -o dist/ohmygo ./cmd/ohmygo`，而仓库里没有 `cmd/ohmygo` → 必失败。与本次工作无关，**用户尚未决定是否顺手修**。我新增的 `gui-dev / gui-build / gui-test / gui-lint` 目标不受影响。

## 未提交内容（`git status`，分支 `master`）

- 已改：`README.md`、`cmd/cli/main.go`+`main_test.go`、`internal/{converter,core,mcp,model}` 6 个文件、`kaf.go`、`justfile`、3 个 skill 文档（15 files, +270/−83）。
- 新增未跟踪：`gui/`、`docs/`、`flags_test.go`、`.pi/`、`kaf_cli.html`。
  - `flags_test.go` 是 P1 加的 `-encoding` / 逗号格式测试。
  - `gui/convert_test.go`（2296 字节）**不是我写的**——它在我开始本阶段前就存在于工作区，内容与 P6 测试意图一致但我重写过一版；新会话请打开确认是不是用户的草稿，再决定保留哪版。
  - `.pi/`、`kaf_cli.html`（用户的原型 HTML）要不要入库，需要用户决定。
- 建议分两次提交：①核心库改动 + 其测试与文档；②`gui/` + `justfile` + `docs/`。**尚未获得提交许可，不要自行 commit。**

## 等用户回应的三件事

1. 运行 `cd gui && go tool mygo dev` 看实际窗口效果（P0 之后一直没做过可视化验收）。
2. `justfile:build` 这个坏目标是修掉还是删掉。
3. 是否按上面两段提交。

## 12-08 16:00 更新（P0–P7 完成，用户报的空白页已定位）

- P0–P7 已完成。四个页面（转换队列 / 章节与正则 / 封面与排版 / CLI 与日志）都能渲染并操作。
- 用户报「选好了，但是没办法开始队列」+「后面的页面也没东西」→ **根因是旧构建**（他跑的是 13:02 那次 `mygo dev`）：
  - 截图里的副标题文案在当前源码里已不存在（现文案见 `gui/view_chapters.go:17`）；
  - `readyToStart()` = `!running && count > 0`（`gui/state.go:403`），按钮发灰即队列为空，截图底部正是「等待入队」；
  - 当时 `pickFiles`/`dropFiles` 丢掉了 `addPaths` 的返回值，加入失败是静默的；现在统一走 `enqueue` → `noticeLog`，日志页会写「加入 1 本。」/「文件已在队列中:…」/「没收到文件:…」。
  - 旧 dev 会话日志 `gui/dev-run.err.log` 无 panic，说明不是崩溃，是那版页面在没选中书时确实什么都不画。
- 新增回归测试：`gui/view_empty_test.go`（空队列时每页必须给出默认值说明）、`gui/view_select_test.go`（手点/重复点列表行不丢选中）。诊断用的临时测试与截图已删。
- 删掉了两个过期二进制 `gui/gui.exe`、`gui/kaf_cli_gui.exe` —— 它们就是让用户反复跑到旧版本的原因。**别再往 `gui/` 里手放 exe**，产物只认 `gui/build/`。
- 验证（都是实跑输出）：`cd gui && gofmt -l .` 空、`go vet ./...` 干净、`go test -race -count=1 ./...` → 28 passed。
- `just gui-build` 可用：`gui/build/windows-amd64/kaf-cli.exe`（18.6 MB）+ `kaf-cli-setup-0.1.0-amd64.exe`（5.9 MB），耗时 1m13s，**安装包那一步需要 >60s 超时**。用 EnumWindows 验证过窗口：title `kaf-cli`、1180x760、visible=True。
- 上面「等用户回应」的第 1 件事已部分完成（用户跑过 dev，我这边也有真窗口截图）；第 2、3 件仍等回应。剩余阶段：P8、P9。

## 12-08 17:30 更新（P8 完成，P9 只剩截图与两个待决）

### P8 完成后动作与偏好——做完了

- 新增 `gui/prefs.go`：持久化「下一本新书默认用什么」（输出目录、语言、编码、格式勾选、
  章节正则四项、`-separate`/`-tips`、封面模式、orly 颜色与序号、对齐/缩进/行高/标题字号）。
  书名、作者、txt 路径、封面图、CSS 文件故意不存：它们是某一本书与别人机器上的东西。
  存取走 `plugins/preferences`，接口是本地 `prefStore`（`gui/prefs.go:48`），单元测试传 nil 就不落盘。
- 新增 `gui/finish.go`：转换收尾弹 toast（成功本数 / 失败本数 + 输出目录），带
  「打开所在文件夹」按钮。产物按 `out.epub` → `out.azw3` → `out.mobi` 找，点开就是它所在目录；
  一个产物都没留下（整队失败）就不放按钮，只把失败写进日志页。
- `gui/main.go:19` 接上真 store；`gui/main.go:22` 在 `App.OnBeforeQuit` 里存一次（窗口关、
  `App.Exit`、系统注销都会走到）；存盘时机共三处：入队、开工、退出。没有 debounce。
- 窗口尺寸与位置不用写代码：`WindowOptions.StateKey: "main"`（`gui/main.go:31`）已经让 MyGo
  把尺寸位置存进 `%APPDATA%\kaf-cli\window-state.json`。
- 测试：`gui/prefs_test.go`（含「关窗重开参数还在」的验收）、`gui/finish_test.go`（真转换跑完
  弹的 toast 能在无头窗口里点到按钮）。

### P9 打包与文档——只剩两项

- `cd gui && go mod tidy -diff` → 无 diff，两个 replace（`gui/go.mod:35`、`gui/go.mod:39`）都在。
  **这次没重现「tidy 会丢 replace」**，补补依然无害。
- `golangci-lint run ./...`（沿根 `.golangci.yml`）→ No issues found。
- README 加了「桌面 GUI」小节（`README.md:47`），带真实截图 `docs/images/gui-queue.png`（1180x752、25 KB）。
- `just gate` 本身跑到最后一句才挂，挂在 `build` 这个坏目标（`stat cmd/ohmygo: directory not found`），
  前面的 fmt/vet/lint/test/vuln/tidy-check 全绿，根模块 13 个包全 ok。
- 还缺：`justfile:build` 修还是删（已问，问题号 msg_56156b2c2b57）；CI 要不要加 gui job。

### 这次新踩的坑

- **后台线程一个信号都不能碰，`Get` 也不行**。原来 `runQueue` 在后台调 `bookOf()`，
  而 `bookOf` 读十几个信号；`Signal.Get` 会动 MyGo 里的反应式全局量，跟界面线程的
  `reactive.Owner.Run` 对上了，`-race` 报在 `gui/convert.go:163`。现在开工前在界面线程
  把整队抓成 `[]job`（`gui/convert.go:306` 的 `job` / `snapshotJobs`），后台只拿普通数据。
- **`Ring` 写日志也一样**：`appendLine` 以前在后台 `text.Set`，跟界面线程的反应式计算
  撞（`-race` 报在 `gui/view_console.go:54`）。现在 `Ring` 多了 `onUI` 字段，改信号那一步
  先交回主线程（`gui/view_console.go:29`）。
- `a.post` 是普通字段：界面线程在 `view()` 里写，转换线程透过 `onUI` 读。现在用
  `postMu sync.RWMutex` 护住（`gui/state.go:96`），写走 `setPost`。
- `plugins/preferences` 的读写是**同步**的（`preferences.go:29` 直接 `os.ReadFile`），
  任务书里说的「Async 语义」不适用于这个插件，不用担心渲染闭包里等它。
- MyGo 的 `mygo.Shell.*` 在没有运行中的 App 时会 panic（走 `needsApp`），所以
  「打开所在文件夹」封成可换的 `var revealPath`（`gui/finish.go:27`），测试里换成假的。
- 注释里不要混全角逗号：这个仓库统一用半角 `,`，只有我刚写的 `convert.go` 用了全角，
  已洗回来。
- `justfile` 在工作区是全 CRLF（HEAD 里是 LF），已洗回 LF。它没进 `.gitattributes` 的
  `eol=lf` 名单（无扩展名），只靠 `* text=auto`，所以下次检出可能又变 CRLF。
- 截图四个坑，下次直接绕：
  - `Start-Process -PassThru` 拿到的 `MainWindowHandle` 是 0——MyGo 的窗口不算 .NET 眼里的“主窗口”，
    得用 `EnumWindows` + `GetWindowThreadProcessId` 按 pid 筛。
  - `Add-Type` 生成的 P/Invoke 默认 `CharSet.Ansi`，`GetWindowTextW` 只回一个首字母（“kaf-cli” 变 “k”），
    必须写 `[DllImport("user32.dll", CharSet = CharSet.Unicode)]`。
  - 屏幕锁着时 `CopyFromScreen` 拍到的是锁屏界面（差点把用户锁屏图提交进仓库），不是我们的窗口。
  - `PrintWindow(hwnd, hdc, 2)` 锁屏下也能把窗口内容画进 bitmap，但 alpha 通道全 0，
    要逐字节刷成 255 才不致于变黑；另外窗口矩形底部有 8px 阴影黑边，要裁掉。

### 验证（实跑输出）

- `cd gui && gofmt -l .` 空；`go vet ./...` 干净；`golangci-lint run ./...` No issues found；
  `go mod tidy -diff` 无 diff。
- `cd gui && go test -race -count=1 ./...` → 39 passed；`-count=3` → 117 passed，0 race。
- 截图不靠猜：拍的图用 `read` 看过内容（标题栏 kaf-cli、四个页签、空队列提示、底部进度条与按钮）才入库。
- `just gate`：13 个包全 ok，govulncheck 0 漏洞，tidy-check 过；挂在 `build`（坏目标）。

### 已 commit / push（用户 17:08 直接下的令）

- 两份提交已推到 `origin`（`https://github.com/rfiacne/kaf-cli.git`）的 `master`：
  - `689520e` feat: 转换流程开放成库 API，补 `-encoding` 与格式组合（核心库 + 测试 + README + skill 文档，15 个文件）。
  - `ff735dc` feat: 加桌面 GUI（`gui/` 子模块）（`gui/` 全部代码与测试 + `justfile` 四个 gui 目标 + `docs/plans/` 三份文档，33 个文件）。
  - `f2aa82e` docs: 进度文档记下两份提交与剩下的三个待决；其后还有一笔只改 README（插截图）
  + `docs/images/gui-queue.png` + 本页的收尾提交，都在 `master` 顶上。
  - push 只走 `git push origin master`（前一笔 `ff735dc..f2aa82e`，本次收尾再推一次）；`upstream`（`ystyle/kaf-cli`）没动。
- 故意没入库的两个东西，等 owner 定：`kaf_cli.html`（UI 原型，设计文档里引用了它）、
  `.pi/settings.json`（本地 agent 配置，建议加进 `.gitignore`）。
- P9 没干完的部分：`justfile:build` 这个坏目标（gate 就是挂在它上面）修还是删；CI 要不要加 gui job。
- 顺手洗了 `justfile` 的行尾符：它在工作区是全 CRLF（HEAD 里是 LF），已改回 LF；
  根因是 `.gitattributes` 的 `eol=lf` 名单靠扩展名，无扩展名的 `justfile` 只吃到
  `* text=auto`，下次检出还会变回 CRLF（要治就补一行 `justfile text eol=lf`，等 owner 点头）。
