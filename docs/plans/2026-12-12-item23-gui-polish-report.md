# item23 GUI 五项打磨 · 收口报告

- 轮次:接手「上一个 worker 中途被关掉」的半成品,做查漏、补证据、收口。
- 工作区:`C:/Users/YYZX-LIUWL/orca/workspaces/kaf-cli/stickleback`,HEAD=`3aeab84`,**改动全部未提交**(按要求没有 commit/push/PR)。
- 截图目录:`C:/Users/YYZX-LIUWL/AppData/Local/Temp/kaf-item23-shots/`(命名 `before-*` / `after-*`)。
- 设计稿:`G:/Projects/kaf-cli/kaf_cli.html`(下称「稿子」,行号都是这个文件的)。
- 构建物:`gui/build/before/windows-amd64/kaf-cli.exe` 与 `gui/build/polish/windows-amd64/kaf-cli.exe` 是上一位留的对照物,**只读使用,没删没覆盖**;本轮另构建到 `C:\tmp\kaf-item23\build-item23\windows-amd64\kaf-cli.exe`(`mygo build -skip-installer -o …`)。

## 0. 审计结论(逐条「已做完 / 半成品 / 没做」)

| # | owner 的问题 | 接盘时的状态 | 这一轮做了什么 |
|---|---|---|---|
| 1 | 文字没居中 | **半成品**(代码已改,无测量证据) | 补测量:虚线区与右侧面板空态都落进 ±1px;写进报告 |
| 2 | pixel 没对齐 | **已做完**(代码已改) | 补测量:四个数 228/835 全等;顺带量到行内正文起点也从 237 挪到 244(=稿子 px-4) |
| 3 | 描边廉价 | **半成品**(代码已改,无测量证据) | 补测量:灰描边 #e2e8f0 与 mygo 默认蓝环(3640px)→ 无描边 + 浅蓝底(0px);`FocusRing(false)` 确认保留 |
| 4 | 日志按类型上色 | **半成品**(代码已改,前缀形状与稿子不同形) | **补了一个真缺陷**:时间戳没进方括号(`16:17:12 [INFO]` vs 稿子 `[16:17:12] [INFO]`);抽成纯函数 `logPrefix` + 单测 + 渲染层单测;补六档取色证据 |
| 5 | 标题栏图标 | **已做完**(代码已改,无证据) | 补证据:exe 7 帧、icon.png 单帧 1024、运行时 WM_SETICON 走 embed 的那张(用无 .rsrc 的 `go build` exe 反证);打包限制:未发现 |

**本轮唯一的产品代码改动**(item 4 的形状修正):

- `gui/loglevel.go`:新增纯函数 `logPrefix(ts string, lv logLevel) string`(在 `containsAny` 之前)。
- `gui/view_console.go:229`:`ui.Text(e.ts + " [" + lv.tag() + "] ")` → `ui.Text(logPrefix(e.ts, lv))`。
- `gui/loglevel_test.go`:新增 `TestLogPrefix`(六档形状逐条钉死)。
- `gui/console_render_test.go`(新文件):`TestConsolePanelRendersTaggedRows`,钉「一行一个 Text + 前缀成对 + 前缀与正文分开」这三件渲染层的事。

改前(截图 `after-log-all.png` 的旧版)渲染是 `16:17:12 [INFO] 加入 1 本。`,改后是 `[16:17:12] [INFO] 加入 1 本。`——与稿子 419 行 `div.textContent = '[' + ts + '] [' + (level || 'INFO') + '] ' + msg;` 同形。

## 取证纪律(怎么量的)

- **真窗截图**:`PrintWindow(hwnd, dc, PW_RENDERFULLCONTENT=2)`(`lib23.ps1` 的 `Save-Shot`),`GetWindowRect` 拿的是整窗矩形,所以标题栏与边框(非客户区)一起进图。全程没有一次 `CopyFromScreen`。
- **APPDATA 隔离**:启动前把 `$env:APPDATA` 指到 `C:\tmp\kaf-item23\appdata-<tag>`;owner 的 `%APPDATA%\kaf-cli\preferences.json` 只算 SHA256 前后对比,两轮都是 `OWNER_PREFS_UNTOUCHED=True`(`7CFF1C5D…98D86820`,与 item24 报告里记的值一致)。临时目录里只落了新实例自己的 `kaf-cli\preferences.json` 与 `kaf-cli\logs\crash.log`。
- **窗口位置**:`SetWindowPos(hwnd, …, -32000, -32000, …)`;截图坐标与 UIA 屏幕坐标的换算固定为 `+32000`(报告里所有 x/y 都是截图内像素)。
- **零键盘模拟**:没有 SendKeys / SendInput / keybd_event / 剪贴板。注入文字只用 `WM_SETTEXT` 并 `WM_GETTEXT` 回读断言(两轮都打了 `SETTEXT_READBACK … val=["…\测试书甲.txt"]`);点按钮用 UIA `InvokePattern`,勾格式用 `TogglePattern`,选行用 `SelectionItemPattern`;文件对话框的「打开」用 `BM_CLICK`。
- **防串台**:每次 UI 自动化前 `SetCursorPos(0,0)`(在后台 job 里也先归零),窗口枚举只认自己 pid;`Stop-Process` 只杀自己起的 PID(两轮各一次,`KILLED_OWN_PID=…`)。
- **Go**:`C:\Program Files\Go\bin` 前置 PATH,`GOPROXY=off`,scoop 版没碰。

## 1. 文字没居中

**改了什么**(上一位已改,本轮只量):

- `gui/view_queue.go:60-75`:虚线拖放区 `ui.Column().Style(s.Width(s.Fill), s.Height(88), s.Align(s.Center), s.Justify(s.Center), …)`。关键是 `Justify(Center)`:主轴是竖直,`Align(Center)` 只管水平;只写 Align 就是 owner 看到的「贴顶」。
- `gui/view_queue.go:163-167`:右侧面板空态 `ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center))` 包住那行说明。

**测量数据**(截图 `before-queue-empty.png` / `after-queue-empty.png`)

虚线拖放区(两版几何相同):盒 `(228,127)..(835,214)`,盒中心 y = 170.5。

| | 文字墨迹盒 | 上留白 | 下留白 | 文字中心 y | 与盒中心差 |
|---|---|---|---|---|---|
| before | y 131..155 | 4px | 59px | 143.0 | **−27.5px**(贴顶) |
| after | y 159..184 | 32px | 30px | 171.5 | **+1.0px** ✅(±1px 内) |

右侧面板空态(两版面板盒相同):`(852,51)..(1151,683)`,面板中心 y = 367.0。

| | 文字墨迹盒 | 中心 y | 与面板中心差 |
|---|---|---|---|
| before | y 66..77 | 71.5 | **−295.5px**(贴面板顶) |
| after | y 362..373 | 367.5 | **+0.5px** ✅ |

水平方向(after):UIA 里这行 Text 的布局盒 x=876 宽=252 → 中心 1002.0;面板内宽中心 1001.5 → **差 0.5px**。墨迹包围盒中心 998.0(差 3.5px)是 CJK 字形的左右侧衬,不是布局偏。

**来源**:

- 稿子明写:稿子 127 行的拖放区带 `text-center`(横排居中);稿子 500 行的队列表空态是 `p-8 text-center text-xs text-slate-400`(居中 + 最弱字色)。
- 我的推断:拖放区在 GUI 里是**固定高 88px** 的盒子(稿子的 dropzone 是内容自适应高,不存在这个居中问题),所以「竖直居中 + 上下留白均等」是按 owner 的原话推的,不是稿子里的字。
- 我的推断:右侧面板那行说明是 GUI 自加文案(稿子 155 行的右栏只有表单),摆位照稿子「空态居中 + slate-400」的语言来。

## 2. pixel 没对齐

**改了什么**(上一位已改):`gui/view_queue.go:97-99` 的 `RowStyle` 给行 `s.Width(s.Fill)` + `s.Radius(0)` + `s.Padding(10, 16)`,行自带 1px 下分隔线(`s.BorderWidth(s.Pad(0, 0, 1, 0))`),卡片描边与圆角全部去掉——稿子 506 行的行类 `q-row w-full px-4 py-2.5 …` 没有 border,行间靠 151 行的 `divide-y divide-slate-100`。

**测量数据**(截图 `after-queue-2-selected-unselected.png`,同一张图里量)

| 量什么 | 左 x | 右 x |
|---|---|---|
| 上方虚线拖放区 | **228** | **835** |
| 选中行的底色(`#f1f7ff`,33801px) | **228** | **835** |
| 行间分隔线(`#f1f5f9`,608px 宽 ×1px) | **228** | **835** |
| before 的卡片描边外缘 | 228 | 835 |

四个数逐像素相等,**差 0 / 0**。

补一个「看起来内缩」的来源:before 的行内容从 x=237 起(描边 1px + 旧内边距),after 从 **x=244** 起 = 228 + 16,正好是稿子 `px-4`。

**来源**:稿子明写(506 行行类 + 151 行 divide)。对齐本身在 HEAD 就已经成立(描边外缘同样 228/835),owner 看到的「不齐」是 1px 灰描边 + 阴影(`#dddde1`,3px)+ 圆角造成的视觉内缩;本轮把它拆掉,视觉与像素一致。

## 3. 描边廉价

**改了什么**(上一位已改):`gui/view_queue.go:96` `SelectionColor(shell.selRow)`、`97-99` `RowStyle`、`101` `FocusRing(false)`(链尾,返回 Element,后面不接列表专有方法);颜色在 `gui/theme.go:53`(`selRow = #f1f7ff` = bg-blue-50/90 叠白底的实色)与 `97`(`divide = #f1f5f9`)。

**测量数据**(截图 `before-queue-2-selected-unselected.png`、`*-queue-2-selection-moved.png`)

| 量什么 | before | after |
|---|---|---|
| 未选中卡片描边 | `#e2e8f0` rgb(226,232,240),x=228 处 1px,外加 `#dddde1` 阴影 3px | **无描边**:(228,250) = `#ffffff` |
| 选中行 | 行外 mygo 默认蓝环:视口内 `#2563eb±26` 命中 **3640px**,环色 `#87a9f4` rgb(135,169,244) 落在 x=838(行右缘外) | 整行底色 `#f1f7ff` rgb(241,247,255) 铺到 x=228 与 x=835 两端 |
| 列表视口内 blue-600 命中 | 3640px(选中后)/ 0px(未选中) | **0px**(两种图都是 0) |
| 悬停 | — | `shell.rail` = `#f8fafc`(稿子 `hover:bg-slate-50`) |

`FocusRing(false)` 在 `view_queue.go:101`,**没有加回来**。owner 说的「选中变蓝」在 HEAD 上就是 mygo 的默认选中/焦点蓝(3640px 那一坨),现在是 0。

> 上一位报的「4206px → 2px」是键盘焦点环(`FocusVisible`)的量法,那需要真的 Tab 焦点;这台机器上禁键盘模拟,我没有复现那个数,改用自己的量法:同一套 UIA 选中动作下,蓝环像素 3640 → 0。`FocusRing(false)` 的存在本身用源码 + 截图双重确认。

**来源**:稿子明写(506 行 `active ? 'bg-blue-50/90' : 'hover:bg-slate-50'`,行无 border;151 行 `divide-y divide-slate-100`;159/163 行 `focus:outline-none` 说明作者不要描边)。`#f1f7ff` 这个实色 = bg-blue-50 90% 叠白底的换算(我的推断,写进了 `theme.go:98-100` 的注释)。

## 4. 运行日志按类型上色

**改了什么**:

- 归类:`gui/loglevel.go` 的 `classifyLogLine`(纯函数,查关键词,顺序即优先级:警告 → 失败/错误 → 完成 → 汇总 → 耗时 → INFO)、`logLevel.tag()`、本轮新增的 `logPrefix`。
- 颜色:`gui/theme.go:44-51` 登记七个字段,`:89-96` 给值;`gui/view_console.go:248` 的 `logLineColor` 翻成 (字色, 字重)。
- 渲染:`gui/view_console.go:220-232`,每行两个 `Text`:前缀(暗一档)+ 正文(按档位),行距 `GapY(4)` = 稿子 `space-y-1`。
- 单测:`gui/loglevel_test.go`(`TestClassifyLogLine` 22 例含优先级陷阱、`TestLogLevelTag`、本轮新增 `TestLogPrefix`)、`gui/console_render_test.go`(渲染层)。

**测量数据**(截图 `after-log-all.png`,窗口 1180×1100;before 对照 `before-log-all.png`)

面板底:after `#020617` rgb(2,6,23)(命中 100701px)= 稿子 `bg-slate-950`;before `#0b1220`(旧自定义近黑,非稿子色)。

| 行(after y 范围) | 档位 | 实测字色 | 命中 | 来源 |
|---|---|---|---|---|
| y 250「加入 1 本。」 | logSummary | `#f1f5f9` rgb(241,245,249) + Medium 字重 | 26px | **扩展** |
| y 269「正在读取txt文件…」 | logInfo | `#cbd5e1` rgb(203,213,225) | 86px | **稿子明写** `text-slate-300`(333 行) |
| y 287「读取文件耗时: 2.6561ms」 | logMetric | `#94a3b8` rgb(148,163,184) | 73px | **扩展** |
| y 436/473「kindlegen 转换完成,但存在警告」 | logWarn | `#fbbf24` rgb(251,191,36) | 156px | **扩展** |
| y 510「转换完成! 总耗时: 95.2802ms」 | logOK | `#34d399` rgb(52,211,153) | 101px | **稿子明写** `text-emerald-400`(420 行,示例 754 行) |
| y 676「错误: kindlegen 拒绝这本书…」 | logError | `#f87171` rgb(248,113,113) | 270px | **扩展** |
| 前缀 `[HH:MM:SS] [LEVEL] `(y 250,x 254..366) | logTsFg | `#64748b` rgb(100,116,139) | 51px | **扩展**(稿子把前缀与正文同色) |

before 对照:整块日志只有一个 Text、一种字色 `#d1d5db`,emerald / amber / red / slate-100 命中 **0px**;没有时间戳、没有级别名。

**WARN / ERR 两档是怎么来的(如实写)**:GUI 自己不打警告/错误行。取证时用了一个替身 `kindlegen.exe`(`C:\tmp\kaf-item23\fake\`,只挂进这个子进程的 PATH):

- 第一轮退出码 1 → 真代码 `internal/converter/mobi_utils.go:37` 打「kindlegen 转换完成,但存在警告」→ 命中 `classifyLogLine` 的「警告」优先级 → amber。
- 第二轮退出码 3(≥ `kindlegenFatalExitCode=2`)→ 替身往 stderr 写「错误: kindlegen 拒绝这本书…」,`internal/utils/exec.go` 的 `Run` 把子进程 stdout/stderr 都接进 `Printer`,于是这行像真 kindlegen 的报错一样进日志 → 红。
- 也就是说 WARN 行是产品代码自己打的,ERR 行走的是「子进程输出进日志」的真实通路;替身只负责把退出码凑成这两个值。

**本轮修的缺陷**:旧渲染 `e.ts + " [" + tag + "] "` 把时间戳的方括号吞了(截图里是 `16:17:12 [INFO]`),稿子 419 行是 `'[' + ts + '] [' + level + '] '`。已抽 `logPrefix` 纯函数 + 单测 + 渲染单测,现在的截图是 `[16:17:12] [INFO] 加入 1 本。`。

## 5. 标题栏图标

**改了什么**(上一位已改):

- `gui/icons.go:24-25`:`//go:embed resources/icon.png` → `appIconPNG`。
- `gui/main.go:36-42`:`w := mygo.NewWindow(...)` 之后 `w.SetIcon(appIconPNG)`,失败只记日志不拦启动。
- `gui/resources/icon.png`:87043 → 50625 字节,内容换成设计稿品牌位(稿子 85-87 行 `w-5 h-5 rounded-md bg-blue-600 text-white` + lucide `book-open`),和侧栏左上角徽标同一枚。

**证据**

1. **exe 的图标帧**(`peicon.exe` 解析 `.rsrc`,三层资源树 RT_GROUP_ICON → RT_ICON):
   - `mygo v1.0.0-beta.6` 生成的尺寸表 = `windowsIconSizes = 16, 24, 32, 48, 64, 128, 256`(`cmd/mygo/icon.go:49`),每帧负载是**裸 PNG**(`winres.go` 直接把 `iconImages()` 的 PNG 塞进 RT_ICON,Vista 起的 PNG-in-ICO,不套 ICO 容器)。
   - 实测 before / polish / 本轮 build 三个 exe:都是 `RT_ICON 帧数=7, RT_GROUP_ICON 组数=1`,7 帧尺寸 16/24/32/48/64/128/256,lang=0x409。
   - 帧负载字节数:before `473/751/964/1548/2196/5758/14864`,after `352/559/650/1110/1298/2978/7681` → 换图确实重新生成了 ico。
2. **icon.png 的帧**:单帧 1024×1024 PNG(不是多帧 ICO)。「多尺寸」不在 png 里,在构建期:mygo 把这张 1024 渲成上面 7 帧。`gui/appicon_test.go` 用像素钉死了它:1024 方图、底板 `#2563eb`、中心白色书脊、四角全透明(圆角)。
3. **运行时 WM_SETICON 走哪张**:`mygo` 的 `internal/windows/taskbar.go:141` `SetIcon(png)` → `iconFromPNG(png, iconSize(smCxSmIcon,16,dpi))` 与 `iconFromPNG(png, iconSize(smCxIcon,32,dpi))` → 连发两次 `SendMessageW(hwnd, WM_SETICON, …)`。也就是**用 embed 进来的那张 1024 PNG 现场缩放到 16/32**,与 exe 里的 RT_ICON 帧是两条路,两条都读同一个 `resources/icon.png`。
   - 反证:裸 `go build`(没有 `.syso`、没有资源段)出来的 exe,`peicon` 报「没有 .rsrc 段」,标题栏照样是 `#2563eb` + 白笔画(`titlebar-gobuild.png`)→ 那张只可能来自 `main.go` 的 `SetIcon`。
4. **标题栏像素**:x=22 竖切——before `#5975f6 / #676ff6 / #8774f7`(上游紫环 logo,16px 下就是一个紫蓝色方块);after `#2563eb` 与 `#ffffff` 交替(蓝牌 + 白书)。侧栏徽标 `(26,68)` 两版都是 `#2563eb`,现在标题栏与它同源。放大图:`titlebar-before.png` / `titlebar-after.png` / `titlebar-gobuild.png`(各 ×4)。

**打包限制**:mygo v1.0.0-beta.6 **没有发现限制**——`mygo.json` 不写 `icon` 时默认取 `resources/icon.png`(`cmd/mygo/config.go:727-728`),`mygo build` 生成 7 帧并嵌进 exe,NSIS 安装包带同一张;`-skip-installer` 只影响安装器,不影响 exe 资源。唯一的「限制」是开发模式:裸 `go run` / `go build` 没有 `.syso`,exe 里没有 RT_ICON,靠 `main.go` 的运行时 `SetIcon` 兜住(上面第 3 条已验证)。替代方案因此只存在于开发态,不需要为打包改任何东西。

## 最终验收

```
cd gui:   gofmt -l . → 空      go vet ./... → 过
          go test -race -count=1 ./... → 61 passed(收盘前 59,本轮 +TestLogPrefix +TestConsolePanelRendersTaggedRows)
根模块:  gofmt -l . → 空      go vet ./... → 过
          go test -race -count=1 ./... → 269 passed in 12 packages
```

## 截图清单(`C:/Users/YYZX-LIUWL/AppData/Local/Temp/kaf-item23-shots/`)

| 覆盖点 | before | after |
|---|---|---|
| 空态(队列 + 右侧面板) | `before-queue-empty.png` | `after-queue-empty.png` |
| 1 本(入队即自动选中) | `before-queue-1-selected.png` | `after-queue-1-selected.png` |
| 2 本:一行选中 + 一行未选中 | `before-queue-2-selected-unselected.png` | `after-queue-2-selected-unselected.png` |
| 选中换到第二行(第一行变未选中) | `before-queue-2-selection-moved.png` | `after-queue-2-selection-moved.png` |
| 勾上 mobi | `before-queue-1-mobi.png` | `after-queue-1-mobi.png` |
| 日志面板(六档同屏) | `before-log-all.png` | `after-log-all.png` |
| 日志清空后 | `before-log-cleared.png` | `after-log-cleared.png` |
| 标题栏(含非客户区,整窗) | `before-window-full.png` | `after-window-full.png` |
| 标题栏放大 ×4 | `titlebar-before.png` | `titlebar-after.png` / `titlebar-gobuild.png` |
| 注入用的对话框 | `before-dialog-book1.png` | `after-dialog-book1.png` |

**「1 本未选中」这张严格意义上到不了**:入队即自动选中(`gui/state.go:253-254`),UIA 的 `RemoveFromSelection` 在 mygo 里是 `uiaInvalidOperation`(`internal/windows/surface_access.go:1124`),禁键盘模拟也没有 Esc 可发。所以「未选中的那一行」的证据取自 2 本队列里的另一行,并额外用 `SelectionItem.Select` 把选中挪到第二行(`*-queue-2-selection-moved.png`),让同一张图里两种状态直接对读——比单独一张更能说明「描边/底色换了一套」。

## 顺带发现(没改,超出本轮五项)

1. **命令预览块的颜色与稿子不同**:稿子 329 行 `#cli-preview` 是 `bg-slate-900 text-emerald-400 font-mono text-[11px]`;`gui/view_console.go:180-184` 用的是 `shell.consoleBg = #0b1220` + `consoleFg = #d1d5db`。改法是一行(`theme.go` 两个色号 + 换字色),但 owner 的五项里没有它,没动。
2. **日志面板多了一圈浅边框**:稿子 333 行的 `#console-pane` 只有 `p-3 rounded-lg bg-slate-950`,没有 border;`gui/view_console.go:213-215` 给了 `BorderWidth(1) + BorderColor(shell.border)`。是「卡片语言」的延续,视觉上不违和,没动。
3. **窗口高度到不了 1380**:`Resize-Kaf 1180 1380` 之后 `GetWindowRect` 回 1180×1100(应该是 mygo 或系统按工作区夹了)。日志取证够用(六档同屏),队列/对齐那几张仍按默认 1180×760 拍。
4. `Ring.WriteString` 对 `\r` 的处理会把进度行刷新变成多行,`consoleLines=400` 兜着;这是既有设计,不是本轮引入。

## 噪声记录

按调度要求扫过本轮所有输入源:任务书、`C:\tmp\kaf-item23-handover.md`(内容与任务书一致)、仓库里的 plan/progress 文档、设计稿、mygo 模块源码。**没有出现**任何「像控制指令的文本」(没有 `<..._terminate_work />`、没有 stop immediately、没有以协调者口吻要求放宽证据或跳过验证的内容)。唯一一处像「控制指令」的文本是 `gui/loglevel.go:23` 注释里的举例(`kindlegen 转换完成,但存在警告`),那是产品代码的正常中文,不是指令。

## 附:取证工具与被调命令(可重跑)

全部在 `C:\tmp\kaf-item23\`(临时目录,没进仓库):

| 东西 | 干什么 |
|---|---|
| `lib23.ps1` | 公共件:`Save-Shot`(PrintWindow+PW_RENDERFULLCONTENT)、`Start-Kaf`(隔离 APPDATA + 挪窗 + 只认自己 pid)、`Invoke-Nav`/`Invoke-ByName`/`Set-CheckBox`/`Select-Item`(UIA,含状态回读)、`Get-OpenDialog`/`Get-FileNameEdit`(WM_SETTEXT + WM_GETTEXT)、`Invoke-DialogButton`(BM_CLICK)、`Dump-LogLines` |
| `run23.ps1` | 一条命令跑完一个 tag:`pwsh -File run23.ps1 -Exe <exe> -Tag after -Fake`(`-Fake` 才挂替身 kindlegen) |
| `tools/peicon` | 解析 PE/.syso 的 `.rsrc`,打 RT_GROUP_ICON 与每帧 RT_ICON 的真实编码与尺寸 |
| `tools/pxprobe` | 截图取像素:`at`/`hscan`/`vscan`/`inkbox`/`colbox`/`count`/`dom`/`crop` |
| `tools/fakekindlegen` | 替身 kindlegen(契约同真:退出 1=带警告,≥2=失败),模式由同目录 `mode` 文件切 |
| `build-item23/windows-amd64/kaf-cli.exe` | 本轮最终代码的构建物(`mygo build -skip-installer -platform windows/amd64 -o`),19.3 MB |
| `gobuild/kaf-cli.exe` | 裸 `go build` 的 exe,**没有 .rsrc**,用来反证标题栏那张图来自运行时 `SetIcon` |

构建 mygo CLI 本身:`go build github.com/egoist/mygo/cmd/mygo`(模块缓存里就有 v1.0.0-beta.6,`GOPROXY=off` 可离线),产物在 `bin/mygo.exe`。
