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

## 18:10 更新（owner 四问拍板：build 选 B / CI 加 gui job / `.gitattributes` 补行 / 清产物）

### `justfile:build` 修好了（选 B）

- `justfile:36-39`：`go build -trimpath -o dist/kaf-cli ./cmd/cli`（原来指向不存在的 `cmd/ohmygo`）。
- `justfile:41-44` 与 `justfile:60-62` 两处注释跟着改准：gui 四个目标不进 `gate` 的真正理由是模块与 Go 版本不同；
  `gate` 上面那句「Read-only」改成「除最后一步 `build` 会往 `dist/` 写二进制」。`gate` 的依赖表一个字没动。
- `.gitignore` 补 `/dist/`（带前导斜杠，理由同上面那几行）。证据：`git check-ignore -v dist/kaf-cli` →
  `.gitignore:20:/dist/	dist/kaf-cli`；`just build` 出 `dist/kaf-cli`（15.2 MB，PE32+，`--help` 打出真实 usage）；
  跑完 `git status --porcelain` 不出现 `dist/`。
- `just gate` 首次**整条全绿**：`GATE_EXIT=0`，12 个包 `ok`（最慢 `internal/utils` 81.4s、`lib` 74.5s）、
  govulncheck「Your code is affected by 0 vulnerabilities」、`go mod tidy -diff` 无 diff、`build` 成功。

### CI 加了 gui job（`.github/workflows/ci.yml:73-127`）

- 写法照抄现有两个 job（`actions/checkout@v4` + `actions/setup-go@v5` + gofmt / tidy -diff / vet / build / test 分步），
  只把 `go-version-file` 换成 `gui/go.mod`（1.27.4）；现有两个 job 一行没改。
- `runs-on: windows-latest`，理由写在 yml 注释里：这个产品只出 Windows 包；测试只在 Windows 上实跑过，
  ubuntu 上 mygo 走另一套后端（`gpu_linux.go`），没人跑过不能说它能过。
  本地旁证：`gui` 下 `GOOS=linux go build ./...` 与 `GOOS=linux go vet ./...` 都 exit 0，
  所以 linux 至少**能编译**，但「能编译」不等于测试能跑绿，没据此选 ubuntu。
- 多一个 `gcc for -race` 预检步骤，理由实测过：`CGO_ENABLED=0 go test -race` 直接报
  `go: -race requires cgo; enable cgo by setting CGO_ENABLED=1`——Windows 上 `-race` 需要 C 编译器。
  GitHub 的 windows-2025 / windows-2022 镜像 readme 的 Tools 列表里有 gcc 15.2.0 / 14.2.0
  （<https://raw.githubusercontent.com/actions/runner-images/main/images/windows/Windows2025-Readme.md>），
  但同一页又写「MSYS2 ... not added to PATH」，这两句之间的缝隙只能靠第一次 CI 跑出来。
- **本地实跑验证过**（都在 `cd gui` 下）：`gofmt -l .` 空、`go vet ./...` 干净、`go build -trimpath ./...` exit 0、
  `go test -race -count=1 ./...` 39 passed、`golangci-lint run ./...` No issues found、`go mod tidy -diff` 无 diff。
  另外 `gui/` 里从来没有 `mygo_windows_*.syso`（`ls *.syso` 无命中），所以本地这些命令的输入与 CI checkout 一致。
- **没有被 CI 验证过**：这个 job 从没在 Actions 上跑过；windows runner 的会话能否满足 mygo 的 headless tester
  （`tester.go` 写着 "runs a view without a window"，不需要真窗口，但 runner 上没验证）、字体与文本测量的平台差异、
  runner 上 `gcc` 是否真在 PATH。第一次跑绿之前，别把它当成可用门禁。

### `.gitattributes` 补一行（`40-42`）

`justfile  text eol=lf`。证据：`git check-attr text eol -- justfile` → `text: set` / `eol: lf`；
`grep -qU $'\r' justfile` 仍然无 CR；`git diff --stat` 只有 4 行新增，没有整文件重写。

### 顺手清的产物

- 删 `gui/gui.exe`（27.9 MB，就是「owner 反复跑到旧构建」那个坑的同款）。临时构建一律 `-o build/` 或 `-o dist/`。
- 删 `gui/gui`：我自己跑 `GOOS=linux go build ./...` 时留在模块根目录的 linux 可执行文件。
- **没动**：仓库根的 `converter.test.exe`（15.6 MB）不是我这次产生的，来历不明，等 owner 定。
  两者都被 `*.exe` 忽略，不会误提交。

### `lint` 偶发失败一次，没能复现

第一次 `just gate` 在 `lint` 这步挂：
`level=error msg="Running error: context loading failed: no go files to analyze: running `go mod tidy` may solve the problem"`，
exit 5。紧接着 `golangci-lint run ./...`、`just lint` ×2、以及照 just 的写法
`bash -euo pipefail -c 'test -z "$(gofmt -l .)"; go vet ./...; golangci-lint run ./...'` 全是 0 issues，
随后整条 `just gate` 全绿。原因没定位，先记着；CI 若也偶发，再查 golangci-lint 与 go build cache 的竞争。

### `flags_test.go` 是什么（要回 owner 的话）

不是 owner 的草稿，是这次核心库改动本该带的测试：它测 `kafcli.NewBookFlags`——这个函数是 `689520e` 才导出的
（把 CLI 的 flag 定义收成一处，GUI 的命令预览据此拼命令行）。证据三条：
`git log --diff-filter=A -- flags_test.go` → `689520e`；文件里的期望参数名列表（24 个，`align` … `title-size`）
与 `kaf.go` 的 `NewBookFlags` 一一对应；测试注释写明了它守的是「参数名是 GUI 与 CLI 的契约，改名要三处同步」。
所以不需要撤。之前被点名为「来历不明草稿」的是 `gui/convert_test.go` 那 2296 字节版本，跟这个文件无关。

### 数据竞争修复：UI 线程规则（要派独立审查就看这节）

改前两处竞争，都是「转换跑在后台 goroutine，却直接碰信号」：

- `runQueue` 在后台调 `queueItem.bookOf()`（`gui/convert.go:163`），`bookOf` 要 `.Get()` 十几个信号
  （`a.typ`、`a.match`、`a.lang`、`a.encoding` …）。`Signal.Get` 会动 MyGo 的反应式全局量
  （`internal/reactive/owner.go:327` 写、`reactive.go:253` 与 `:277` 读写），与界面线程每帧的
  `reactive.(*Owner).Run` 撞上，`-race` 报在 `gui/convert.go:163`。
- 同一 goroutine 里 `Ring.appendLine`（`gui/view_console.go:54`）直接 `text.Set(...)` 写日志信号。
- 另有字段竞争：`a.post` 由界面线程在 `view()` 里赋值，后台线程透过闭包读。

改后跨线程只有一个入口 `app.onUI`：

- 开工前在界面线程 `snapshotJobs()`（`gui/convert.go:313`）把整队抓成普通 `[]job`（`gui/convert.go:306`），
  后台只读这些值，**连读信号都不许**。
- 要回写界面一律 `onUI(func(){...})` → `ctx.Post`；`Ring` 多带 `onUI` 字段，拼字符串在锁内、
  `text.Set` 交回主线程（`gui/view_console.go:29` 的 `push`）。
- `a.post` 用 `postMu sync.RWMutex` 护住（`gui/state.go:96`），写只走 `setPost`。
- 证据：`cd gui && go test -race -count=3 ./...` → 117 passed、0 race；`-count=1` → 39 passed；
  `just gui-test`（`-race -shuffle=on`）ok 46.9s。
  规则一句话：**后台线程对信号既不能写也不能读，要读就在界面线程先取好。**

### `plan.md:72` 那条验收没做，是刻意的

`plan.md:72` 写「`convert_test.go` 覆盖『日志行 → 阶段推进』的纯函数」。`gui/convert.go` 里没有这种函数
（`stageFor|parseLine|stageFrom|advanceStage` 全仓无命中），也不该有：kaf-cli 的 `internal/progress.Printer`
只有 `New/Nop/Printf/Println/Raw`，不输出百分比；GUI 的进度是拿 `done/total` 自己算的，
`ui.ProgressBar` 吃 `*Signal[float64]`（`a.percent`）。为了凑验收去解析 kaf-cli 的日志措辞，等于把进度条
绑在人家随时会改的文案上。进度条的正确性由 `convert_test.go` 里对 `a.percent.Get()` 的断言覆盖。

### 这批新踩的坑

- Python 的 **bytes 字面量不解析 `\uXXXX`**：`b"# \u65e0..."` 会把字面反斜杠写进文件（只给一句 SyntaxWarning），
  差点污染 `.gitattributes`。写中文一律用 str + `.encode("utf-8")`。
- Git Bash 控制台是 GBK，python 打印中文全是乱码，那是**控制台**的问题；要确认文件本体用 `read` 工具。
- `GOOS=linux go build ./...` 会在模块根目录留下与模块同名的可执行文件（这次是 `gui/gui`）。
  跨平台编译也要显式 `-o` 到临时目录。
- `.gitignore` 与 `.gitattributes` 自己也是 CRLF（无扩展名，不在 `eol=lf` 名单里），改它们得按现有 CRLF 写；
  `edit` 工具拿 LF 的 oldText 匹配不上。`* text=auto` 会把它规范化回索引里的 LF，所以 diff 只显示新增行。

### 12-08 18:45 更新：审查者指出的「试解析」数据竞争，已修 + 红→绿证据

独立审查（dispatch:ctx_6bda70cc44a4）判「修完 1 项阻塞再 push」。阻塞项与两条顺手修都做完了。

**改前谁在后台线程碰信号**：`gui/view_chapters.go` 的点击回调写成 `go a.tryParse(it)`，
于是整个 `tryParse`（`gui/chapters.go`）跑在后台 goroutine 里，里面：

- 读 `it.parsing.Get()` 当重入守卫；
- 写 `it.parsing.Set(true)`、`it.parseList.Set("")`；
- 经 `it.bookOf()` 读十几个信号（正则、`-max`、`-lang`、`-encoding`、字体、`coverFile`、`cssFile`…）；
- 收尾写 `it.parseResult.Set` / `it.parseList.Set` / `defer it.parsing.Set(false)`。

转换队列那条路早就收口了（`convert.go` 先快照成 `job`，改动一律经 `onUI` 回投），
试解析是同一类违规里唯一漏网的一处。

**后果不止是竞争**：后台攥着 `&a.items[i]`，而 `removeAt` 是
`append(a.items[:i], a.items[i+1:]...)` 原地挪——被删那一行的指针接着就指向被挪进来的
下一本书（`clear` 清空、`reorder` 移动同理）。结果会串行到别的行，下面第二条用例改前就炸在这里。

**改后**（`gui/chapters.go:11-77`，按线程切三段）：

- `startParse(it *queueItem)`：只在界面线程跑。`bookOf()` 快照成普通值、抓 `onUI`、发 token、
  置 `parsing`，这些全在 `go` 之前做完；
- `parseOutcome(ok bool, book kafcli.Book) (result, list string)`：纯函数，后台只跑它，
  不碰信号也不碰 `app`；
- `finishParse(path string, token int, result, list string)`：由 `onUI` 投回界面线程，
  `a.find(path)` 定位不到就丢，`it.parseToken != token` 也丢。

点击处改成 `a.startParse(it)`（不再 `go`）。跨线程的唯一入口仍是 `app.onUI` →
`ui.Context.Post`（`gui/state.go`），没引入第二套机制。

顺手修①：`a.ctx`（弹提示用的界面上下文）纳进 `postMu`——写它的是 `setPost`
（`gui/view.go:22`），读它的可能是后台投递回来的闭包，取值一律走 `a.toastCtx()`
（`gui/state.go:409`，用在 `gui/finish.go:67`、`gui/view_console.go:122`）。
`gui/state.go` 原来那句「和 post 一起抓」的注释现在是真话了。
顺手修②：`gui/chapters.go:11-13` 那句「同步执行……点击处自己起协程」正是这次越界的根源，已重写。
顺手修③：`.gitignore` 注释错字「斜杣」→「斜杠」（规则本身没动）。

**为什么选「后台不持 `*queueItem`」而不是给 remove/clear/reorder 加 running 守卫**：

- 加守卫会咬用户：试解析只是一行的局部信息，却要为它锁住整条队列的删除/清空/拖动；
- 快照 + 回投跟转换队列已有的写法同构（`convert.go` 的 `job` / `snapshotJobs`），不新增概念；
- `queueItem` 没有专门的稳定 ID，但 `path` 本来就是它的自然键（`sel`、列表 key、`find` 都用它）。
  同一路径「删掉又加回来」的歧义用 `parseToken`（`gui/state.go:53`，发票号 `parseSeq` `gui/state.go:80`）
  消掉：新行拿到新 token，旧结果回来对不上就丢。

**红→绿证据（顺序就是先红后绿）**：

- 红（改前）`go test -race -count=1 -run 'TestTryParseStaysOnUIThread|TestRemoveRowWhileParsingDoesNotLeakResult' ./...`
  → exit 1，`WARNING: DATA RACE` 出现 157 次。头一处原文：
  `Read ... reactive.track() internal/reactive/reactive.go:277 ← (*Signal[bool]).Get() internal/reactive/signal.go:28 ← gui.(*app).tryParse() gui/chapters.go:15`
  vs `Previous write ... reactive.Untrack() internal/reactive/reactive.go:691 ← ui.Untrack() ui/reactive.go:204 ← ui.checkboxLook.func1.2() ui/widgets.go:119 ← ui.(*Painter).paintSelf() ui/paint.go:738`。
  串结果的断言同时炸：`view_chapters_test.go:199: 第 0 行(排在第二.txt)的解析结果 = "4 章",想要空:解析中途删掉的行,结果不该落到别的书上`。
- 绿（改后）`go test -race -count=3 ./...` → `ok github.com/ystyle/kaf-cli/gui 45.170s`，`WARNING: DATA RACE` 0 次；
  `-count=1 -v` 数到 41 个用例、0 失败，也就是 41×3 = 123 通过。
  `gofmt -l .` 空、`go vet ./...` 干净、根 `just gate` `GATE_EXIT=0`（12 个包 + govulncheck 0 漏洞 + tidy 干净 + build 出 `dist/kaf-cli`）。

**为什么原来的 `-race -count=3` 抓不到**：

1. 老用例（`TestTryParseCountsChaptersWithoutWriting` 那三条）用 `newApp()` 直接调 `a.tryParse(it)`：
   没有窗口、没有 tester、一帧都不推，竞争的另一方（画帧里的 `Untrack` / `paint`）压根不存在，
   `-race` 只看见一个线程在动。
2. 带窗口的用例（`convert_test.go` 那批）推帧时跑的是转换，没有真解析。
   `-race` 要的是「后台写信号」和「界面画帧」在时间上真的重叠，旧测试里这两件事从没同时发生。

所以补的两条必须带 `ui.NewTester` 且在解析在飞时持续 `tt.Advance`，否则等于没测。

**新踩的坑**：

- 点击闭包里那个「解析中」布尔量不能当断言：文件不存在这类解析快过一帧，`tt.Click` 自带的那一帧
  就能把 `onUI` 投的闭包跑完，`parsing` 点完回来就已经灭了。`parseOnce` 因此不断言它亮着，
  改由各用例断言自己的结果字符串（结果字符串只有真跑过才会出现，不会假通过）。
- `removeAt` 是原地挪元素 ⇒ 任何长期持有的 `*queueItem` 都会串号。要么按 path 重定位，要么别持有。

**又一个野 exe 的来源（这次是我自己踩的）**：在 `gui/` 里跑 `go build ./...`——只有一个主包时
go 会把可执行文件写在模块根，也就是 `gui/gui.exe`。它被 `.gitignore` 的 `*.exe` 挡住，
`git status` 完全看不见，却正是「源码目录里的野 exe 被当成真产物」的那个老坑的复发路径。
只要编译就用 `go vet ./...` 或 `go test`；确实要 build 就 `-o` 指到 `gui/build/` 外面。
