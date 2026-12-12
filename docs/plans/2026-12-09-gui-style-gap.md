# GUI 与设计稿 (kaf_cli.html) 差距清单

审计基线:分支 `rfiacne/gui-gap-audit-vs` @ `41bb1d4`,MyGo v1.0.0-beta.6。
**现状:P0–P2 全部修完(049a188…5b1c98e + d0b4c05),17 张真实业务态截图入档
`docs/plans/shots/`(空态/排队/转换中/完成 × 4 页 + CLI 日志页),`just gui-build`
正式产物验证通过(gui/build/windows-amd64/kaf-cli.exe 19.2MB + setup 6.1MB)。**

## 提交对应表

| 提交 | 内容 |
| --- | --- |
| 049a188 | 骨架:左侧 `navRail` + 通栏 `bottomBar` + `kafTheme()`/`SetTheme` 修红色按钮 + 状态点 + 队列徽章 |
| 55ec6b0 | P0 地基:色号全接 `shell` token;队列行卡片化(书名/作者、状态 pill、行内进度条) |
| cac922d | P1 正则页:默认规则/正则规则/章节排版与附加三张卡 + 整页滚动 |
| 1e9d389 | P1 排版页:封面图 / 段落排版 / 自定义样式表卡片 |
| 0957110 | P1 CLI 页:命令预览卡 + 复制 CLI + 运行日志卡(深色 #0f172a 保留) |
| 1a98046 | P0 回归:`TestQueueStatusFlow`——入队→运行→完成,pill 文案与行内进度断言 |
| 51be27f | P2 图标:lucide 0.460.0 ISC SVG `go:embed`,导航/入队/底栏/品牌位 |
| 3eb8bae | P2 字体:Inter + JetBrains Mono 拉丁子集 `RegisterFont`(正文 13px/12.5px,等宽日志) |
| 5b1c98e | 字体 OFL 许可文本入库(根 `.gitignore` 的 `*.txt` 需要 `git add -f`) |
| d0b4c05 | 文件选择框真失败写运行日志,不再静默吞错 |

## 剩余差距

1. **原生标题栏**:设计稿是浅色自绘顶栏;现为系统标题栏。beta.6 无标题栏自绘
   API(grep TitleBarEffect 无命中),完全自绘需隐藏系统栏再画三键,工作量大收益
   小;决定接受系统标题栏。
2. ~~封面/CSS 的 Dialog.Open 失败仍静默~~:二轮 `ce5fb01` 已把三处(输出目录/封面/CSS)
   拆「取消」与「报错」并写入运行日志,见下方「复验发现」缺陷 4;本节实际只剩标题栏一条。

## 能力边界修正(逐条对 module cache 复核)

| 早期结论 | 实际(beta.6 已验证) |
| --- | --- |
| 渐变不支持 | 支持:`ui.GradientFill`/`ui.BorderGradient`(ui/styleattrs.go:548/554) |
| 阴影不支持 | 支持:`style.Shadow`(style/attrs.go:533,绘制层 ui/effect.go:692) |
| 字距/行高不支持 | 支持:`style.LetterSpacing`/`style.LineHeight`(attrs_gen.go:1689/1672) |
| `s.BorderRadius` / `s.FontFamily` | 符号名错:实为 `s.Radius`(style/attrs.go:429)、`style.Font`(attrs_gen.go:1572) |
| `ui.Box()` 不存在 | 存在:ui/engine.go:1970;另有 `ui.Overlay`(ui/overlay.go:19) |
| `ui.Icon` 不存在 | 存在:ui/image.go:561 + `ui.ParseSVG`(ui/image.go:139),lucide 直接 `go:embed` |
| 真限制 | 无内置图标集/字体文件;无标题栏自绘 API;UIA provider 条件查询恒空(见下) |

## UIA 自动化经验(截图/回归脚本复用)

- mygo 的 UIA provider **条件查询恒返回空**(FindFirst/条件 FindAll),只能
  `TreeScope.Descendants + TrueCondition` 全树拉取后客户端子串匹配(provider 在
  UI 线程上,轮询要 ≥900ms 节流,否则点击全被堵死)。
- rail 导航项的 UIA rect 偏移随页面状态变(实测偏 0/-36/+31 都出现过),点击要
  **状态感知**:先读当前页 → 按行距 36px 换算目标行坐标补跳(`Goto-Page` 模式)。
- 页面文本节点名带后缀(如「章节标题正则 -match」),marker 必须用两态(空队/
  选中书)都存在的**子串**。
- 队列行只在队列页渲染;入队后先回队列页再断言。
- 文件对话框自动化(**旧配方已作废,不得再用**):TOPMOST+ALT 抢焦点 → RawViewWalker
  找 `ComboBoxEdit` → SendInput unicode 逐字 20ms → **只点「打开(O)」按钮(ENTER 会让 GetResults
  拿空)**。脚本:`%TEMP%/kaf-cli-gui-style/shotimpl.ps1`。
- **硬规矩:任何模拟键盘一律禁止**(SendKeys / SendWait / SendInput / keybd_event /
  剪贴板粘贴)。owner 实际被污染过:脚本往「打开」对话框打字时焦点不在对话框上,
  那串路径落进了主窗口当时聚焦的输入框。可用的注入路径:
  (a) `SetWindowPos` 把 app 窗口挪到屏外(-32000,-32000,`PrintWindow` 照样出图),
  再用 EnumWindows 找 `#32770` → EnumChildWindows 拿 Edit → `WM_SETTEXT`(带引号多
  文件全路径)→ `WM_GETTEXT` 断言回读等于写入值 → `BM_CLICK`「打开(O)」;
  (b) 既有非键盘入口。启动 app 前必须把 `$env:APPDATA` 指到临时目录,不得写 owner 的
  `%APPDATA%\kaf-cli\`。
- 焦点在别的窗口时物理点击只激活不投递,主窗口点击前 `SetForegroundWindow`。
- (当晚补)锁屏下物理鼠标/键盘进不了应用,但 **UIA InvokePattern 仍有效**(provider
  直接走 UI 线程);模态对话框开着时 UIA 对主窗 FindAll 会超时(主线程阻塞),此时用
  纯 Win32:EnumWindows 找 `#32770` → EnumChildWindows 拿 Edit/「打开(&O)」→
  `WM_SETTEXT`(带引号多文件全路径) + `BM_CLICK`,对话框线程不受主线程阻塞影响。
- 截图别用 CopyFromScreen(锁屏直接废):`PrintWindow` + `PW_RENDERFULLCONTENT(2)`
  画客户区进 bitmap,锁屏/遮挡都能出图;窗口句柄用 EnumWindows+`GetWindowTextW`
  (P/Invoke 必加 `CharSet.Unicode`,否则标题按 ANSI 读只剩一个字符)。

## 构建备注

- gui 是独立模块:`cd gui && go build ./... && go vet ./... && go test ./...`
  (55 个全绿:二轮新增 TestQueueListShowsEveryBook,三轮新增 TestFontMetricsProveRendering)。
- 本工作树 `just gui-build` 正常;主检出 G:/Projects 的旧产物曾被外部进程僵尸句柄
  锁定,与本树无关。

## 复验发现(2026-12-09 晚,二轮)

协调方复验判定的四缺陷 + 字体证据,逐条状态:

- [x] 缺陷 1(阻断)列表只渲染一行:`view_queue.go` 引导卡与 `ui.List` 都挂 `Grow(1)`
  抢高度,行容器默认交叉居中使列表视口只剩 ~49px。修于 `6a8f809`:行容器
  `s.Align(s.Stretch)`、引导卡改定高 88px 纯拖放区不 Grow、非空时引导文案退场;测试
  `TestQueueListShowsEveryBook`(非空时引导卡文本必须消失 + 两书名都进 `Texts()`)。
  视觉验收:`impl2-queue-queued.png` 两行完整渲染;`impl2-queue-running.png` 10 本队列
  多状态混排。
- [x] 缺陷 2 行尾裁剪:行尾改 30×28 的 `x` 图标按钮(aria「移除这本」,新增
  `gui/assets/lucide/x.svg`),修于 `00b2edf`。视觉验收:两张图里每行尾部胶囊 + `x`
  按钮完整无裁。
- [x] 缺陷 3 顶部 ~200px 空白带:同根因(行容器默认交叉居中),随 `6a8f809` 消失;
  右列顶部新增「待处理文件列表」标题行 + 右侧清空。视觉验收:两张图按钮从 y≈110 起。
- [x] 缺陷 4 `Dialog.Open` 静默失败:三处(输出目录/封面/CSS)拆分「取消」与「报错」,
  真错误进日志卡片(`ce5fb01`)。
- [x] 字体证据(`ea725c3`):`registerFonts()`(`fonts.go:27` `ui.RegisterFont(data,"")`)
  → `ui.FontFamilies()` 含 "Inter"/"JetBrains Mono" → `theme.go:116 t.Font="Inter"` 经
  `view.go:30 SetTheme` 下发生效。口径:**已注册且可解析,未证明排版器实际用该字族渲染**
  (无像素级字形断言)。**三轮 `1e57730` 已升级为「生效已证明」,见「三轮:字体生效证据」。**

视觉证据:`docs/plans/shots/impl2-queue-queued.png`(排队态,对应缺陷 1/2/3)、
`docs/plans/shots/impl2-queue-running.png`(转换中,10 本队列 已完成/转换中/就绪 三态)。
均为 `PrintWindow`+`PW_RENDERFULLCONTENT` 客户区截图(1164×721,55/72 KB),产物为
`gui/build/windows-amd64/kaf-cli.exe`(19:48:49)。

## 三轮:字体生效证据(2026-12-10,提交 `1e57730`)

**结论:字体生效已证明**——`Inter` 与 `JetBrains Mono` 确实参与排版与字形渲染,
不是静默回退系统默认(字形级断言,取代上一轮「已注册可解析」口径)。

方法(`gui/fonts_metric_test.go`):在 `ui.NewTesterWith` 的真实文本后端上渲染
`Row(Text(...))`,`tt.Find` 取自然宽比较字族度量。两个坑:`ui.NewTester` 是假文本
后端(任何文本宽度恒等于 tester 宽度,量不出字体差异);裸 `Text` 在根容器会被
拉满整行,必须包 `ui.Row().Children(...)` 取自然宽。

实测(@16px 混排串 "Halo 0O1l 章节 123" / 等宽探针串对):

```
默认=136.96094  Inter=138.70312  Mono=166.40001
Mono  "0O1lIl10"=76.8 "OOOOOOOO"=76.8 | Inter "0O1lIl10"=57.484375 "OOOOOOOO"=97.875
```

三个字族两两有宽度差 → family 真进排版;Mono 下 8 字符两串严格相等(8×9.6 等宽
advance),Inter 下明显不等(比例字面)→ JetBrains Mono 以真实等宽字面在渲染。
CLI 命令预览(`view_console.go` `s.Font("JetBrains Mono")`)因此确认等宽,与设计稿
`#cli-preview` 的 `font-mono` 同款,无需再改。

## 样式 token 对照表(2026-12-10,提交 `0d2cf8c`)

`gui/theme.go` 的 `shell` 是唯一 token 表;出处 = 设计稿实际使用的 Tailwind 类与
grep 计数(设计稿走 Tailwind CDN 3.4.17,无 `tailwind.config` 覆盖,数值即官方
默认刻度)。等值收编 `view_*.go`/`shell.go` 字面量 32 处,零视觉变化。

| token | 值 | 设计稿出处 |
| --- | --- | --- |
| shell.accent | #2563eb | blue-600 ×20 |
| shell.activeBg | #eff6ff | blue-50 ×7 |
| shell.textMuted / waitFg | #64748b | slate-500 ×19 |
| shell.okFg | #059669 | emerald-600 ×1 |
| shell.okBg | #ecfdf5 | emerald-50 ×3 |
| shell.danger | #dc2626 | red-600 ×1 |
| shell.dangerBg | #fef2f2 | red-50 ×1 |
| shell.waitBg | #f1f5f9 | slate-100 ×3 |
| shell.cardR | 8 | rounded-lg ×10 |
| shell.radiusMd | 6 | rounded-md ×12 |
| shell.pillR | 999 | rounded-full ×8(Tailwind 9999px 等效) |
| shell.fontXs | 12 | text-xs ×35 |
| shell.gap2 | 8 | gap-2 ×18 |
| shell.gap3 | 12 | gap-3 ×5 |
| shell.gap15 | 6 | gap-1.5 ×8 |

与协调方 token 清单的出入(以设计稿原文为准,已在 `theme.go` 注释同步):

- `text-sm(14)` / `text-base(16)` 在设计稿 **0 次使用**,不设档位;桌面密度的
  13/15 字号无稿内刻度,相关字面量保留原位并注明。
- `p-4(16)` 设计稿 ×6,但 gui 现用卡片内边距为 14/18/20(二轮截图定的节奏),
  强行套 16 会造成视觉回归,不设该档。
- ~~CLI 命令预览设计稿是 `text-[11px]`,gui 现用 fontXs=12(差 1px,记录不改动)~~:五轮已改 `fontMicro`(日志正文同步)。
- 协调方 8 个十六进制值与设计稿 Tailwind 默认色板逐条一致,无誊写错误。

## 字号对齐复验（2026-12-10，五轮）

设计稿字号刻度只有四档（grep `G:/Projects/kaf-cli/kaf_cli.html`）：`text-xs(12)` ×35、
`text-[11px]` ×24、`text-[10px]` ×9、`text-[9px]` ×1；`text-sm(14)` / `text-base(16)` **0 次**。
token 表因此补齐四档：`fontXs=12` / `fontMicro=11` / `fontMini=10` / `fontNano=9`。

设档后 `gui/*.go` 已无字号字面量（`grep -n 'FontSize([0-9]' gui/*.go` 只剩下面标注过的两处）。

| 元素 | 文件:行 | 设计稿 | 改前 | 改后 |
| --- | --- | --- | --- | --- |
| 导航项文字（转换队列…） | `shell.go:89` | `text-xs` 12 | 13 | 12 `fontXs` |
| 导航队列徒章 | `shell.go:61` | `text-[10px]` 10 | 12 | 10 `fontMini` |
| 拖放主提示「添加 / 拖入 TXT」 | `shell.go:55` | `text-[11px]` 11 | 12 | 11 `fontMicro` |
| 拖放副提示「自动识别编码与书名」 | `shell.go:58` | `text-[10px]` 10 | 12 | 10 `fontMini` |
| 底栏快捷键提示 Ctrl+Enter | `shell.go:94` | `text-[10px]` 10 | 12 | 10 `fontMini` |
| 底栏计数 / 「停止」 | `shell.go:117,125` | 稿无此元素 | 12 | 11 `fontMicro`：二档辅助文字，故意不同 |
| 底栏「开始转换」 | `shell.go:131` | 主按钮稿内 `text-xs` | 12 | 12 不动 |
| 品牌字 `kaf-cli` | `view.go:11` | 稿无刻度 | 15 | 15 不动：桌面品牌位自定，故意不同 |
| 品牌副标题 `TXT → EPUB / …` | `shell.go:34` | 稿无此元素 | 9 字面量 | 9 `fontNano`：只收 token，不改视觉 |
| 页标题 / 卡片题头 | `view.go:12` `theme.go:119` | `text-xs font-semibold` 12 | 15 | 12 `cardTitleStyle` |
| 表单标签（书名/作者/语言/编码/格式/正则/CSS…） | `view_queue.go:17` `view_chapters.go:17` `view_design.go:17` | `text-[11px]` 11 | 12 | 11 `fontMicro` |
| 队列行书名 | `view_queue.go:100` | `text-xs` 12 | 13 | 12 `fontXs` |
| 队列行副行（文件名·章数·格式） | `view_queue.go:101` | `text-[10px]` 10 | 12 | 10 `fontMini` |
| 队列行状态 pill | `theme.go:107` | `text-[10px]` 10 | 10 | 10 不动（已对） |
| 队列顶「清空」「添加 TXT」「移除」 | `view_queue.go:40,48,50` | 稿内相邻弱文字 `text-[11px]` | 12 | 11 `fontMicro`：辅助按钮，故意取辅助档 |
| 队列拖放 hint 正文 | `view_queue.go:65` | 13 字面量无刻度 | 13 | 11 `fontMicro` |
| 队列 hint 副行 | `view_queue.go:71` | `text-[10px]` 10 | 12 | 10 `fontMini` |
| 详情空态提示 / 输出目录路径 | `view_queue.go:141,153` | 输入值 `text-xs` 12 | 13 | 12 `fontXs` |
| 详情状态行（含失败 notice） | `view_queue.go:175` | `text-[11px]` 11 | 12 | 11 `fontMicro` |
| 正则正文（默认规则值） | `view_chapters.go:9` | `text-[11px]` 11 | 12 | 11 `fontMicro` |
| 「试解析」结果行 | `view_chapters.go:74` | `text-[11px]` 11 | 13 | 11 `fontMicro` |
| 章节列表每行 | `view_chapters.go:86` | 11 + 卷前缀 10 | 12 | 10 `fontMini`：故意不同，见下 |
| 封面预览书名 / 作者 | `view_design.go:114,116` | `text-xs` 12 / `text-[10px]` 10 | 13 / 12 | 12 / 10 已对 |
| 封面预览卷信息行 | `view_design.go:119` | 稿无此元素 | 12 | 10 `fontMini`：归到作者那一档 |
| 自定义 CSS 当前文件名 | `view_design.go:100` | 输入值 `text-xs` 12 | 10 | 11 `fontMicro`：输入框外的一行辅助值 |
| CLI 命令预览 `#cli-preview` | `view_console.go:149` | `text-[11px]` 11 | 12 | 11 `fontMicro` |
| 运行日志正文 `#console-pane` | `view_console.go:184` | `text-[11px]` 11 | 12 | 11 `fontMicro` |

故意不同、不改的三处（理由同时写在代码注释里）：

1. 品牌字 `brandStyle=15`：设计稿品牌位只有图标 + 名字，没给独立字号；15 不在
   四档刻度内，桌面品牌位自定。
2. 章节列表整行取 `fontMini=10`：设计稿是一排小卡片，每行 = 11 章题 + 10 蓝字卷前缀。
   gui 把整列拼成一段多行文本，要拆成「卷前缀降一档」得按 `][` 碎拆字符串，代价大于
   1px 观感；行高/颜色已对。
3. 设计稿全文**唯一**的 9px 是封面右下角的「EPUB」角标，gui 没这个元素，所以 `fontNano`
   现在只挂在品牌副标题上（原生标题栏仍见「剩余差距」第 1 条）。

## 五轮：实机截图证据（2026-12-11）

产物：既有 `gui/build/windows-amd64/kaf-cli.exe`（文件 mtime 2026-12-10 10:13:49，
晚于 `5da3e8a` 提交时间 10:11:03，即已含字号对齐代码；见下方度量验证）。
截图方法：窗口 `SetWindowPos` 到屏外 (-32000,-32000)，`PrintWindow`+
`PW_RENDERFULLCONTENT=2` 只抓客户区（不走屏幕坐标，屏外不影响内容）；
交互全部走 UIA Invoke/SelectionItem + Win32 消息（对话框填路径用
`WM_SETTEXT`+`WM_GETTEXT` 断言，确认用 `BM_CLICK`），**零键盘模拟**；
`APPDATA` 重定向到 `%TEMP%\kaf-r5\appdata`，owner 的 `preferences.json`
全程未动（前后均 MISSING，该文件本机从未存在）；跑完 `kaf-cli` 进程数 0。

| 截图 | 证明什么 |
| --- | --- |
| `shots/impl4-queue-empty.png` | 空态：拖放提示两行已降档（度量见下），空态提示语在位 |
| `shots/impl4-queue-2.png` | 加书后：书名自动识别（`01-星海列车`）、就绪 pill、底栏「队列 2 本,就绪 2 本」 |
| `shots/impl4-chapters-regex.png` | 正则页四格规则（默认值 11 档）+ 试解析命中 11 章列表 |
| `shots/impl4-design-cover.png` | 封面页：对话框注入本地 cover.png 成功（已选路径 + 预览「封面:本地图片」） |
| `shots/impl4-queue-10-running.png` | 队列 10 本含 running：2 已完成/1 转换中/7 就绪三态同框，徒章 10 |
| `shots/impl4-cli-log.png` | 命令预览（mono）+ 运行日志 10/10（含 20001 章大书实测） |

**字号实机度量（取代本无法执行的字节比对）**：mygo 是原生渲染，无内嵌
HTML/CSS 可 diff（协调方建议的字节序列比对不适用）；UIA 的 FontSize/TextPattern
也不暴露字号。改用 UIA BoundingRectangle + 100% DPI 下全角汉字「advance =
字号」推算：导航「转换队列」4 字宽 48px → 12px；「待处理文件列表」7 字宽
84px → 12px；空态提示行宽 255px，按 post-`5da3e8a` 公式 10×14汉字+11×6半角
+空格 ≈ 256px 吻合，12 档应得 ~307px，排除；拖放提示行宽 193px，11 档
12汉字+6半角+空格 ≈ 193px 吻合，12 档应 ~210px，排除。→ 既有 exe 渲染的
就是 12/11/10/9 新刻度。

**新发现（非本轮引入，不计入字号验收）**：封面与排版页选中书后，页题
「封面与排版」+副题被裁在视口上方不可见（内部 ScrollView 未 constrain 导致
列溢出）；对比：同页空态（`impl-design-empty.png`）页题在位。一轮旧截图
`impl-design-done.png` 已如此，非 `5da3e8a` 回归，另单处理。→ 已定位并修复，
见文末「item17：封面与排版页题被盖」节。

## 环境阻断：scoop 版 go 并发 spawn 崩 → 改用官方安装包，默认并发全绿（2026-12-12，结论已更正）

**更正后的结论（2026-12-12 实测定案，以下方为准）**：崩的不是「本机所有
Go」，是 **scoop 版 go**（`C:\Users\YYZX-LIUWL\scoop\shims\go.exe`）：冷缓存
+ 默认并发 `go vet ./...` = `Exception 0xc0000005`，exit 2（协调方当日
实测）；**官方安装包的 go**（`C:\Program Files\Go\bin\go.exe`，同为
go1.27.5）冷缓存 + 默认并发 exit 0，`go test -race -count=1 ./...`
（默认并发、全新 GOCACHE）= 55 PASS / 0 FAIL / 0 SKIP。所以 `-p=1`
只是 scoop 版的绕法，不是必须；本机已把 `C:\Program Files\Go\bin`
前置到用户 PATH（首项），新会话里 `go` 解析到官方版；已开着的旧会话
（含本 agent 的 shell）PATH 缓存仍指向 scoop shim，脚本里宜写绝对路径。

**2026-12-12 更正实测矩阵（gui/ 下，GOCACHE 指到空目录，全部官方 go、默认并发、无 -p）**：

| 命令 | 退出码 | 结果 |
| --- | --- | --- |
| `C:\Program Files\Go\bin\gofmt.exe -l .` | 0 | 空输出 |
| `C:\Program Files\Go\bin\go.exe vet ./...`（全新 GOCACHE） | 0 | 通过，无输出 |
| `C:\Program Files\Go\bin\go.exe test -race -count=1 ./...`（全新 GOCACHE） | 0 | ok 5.172s，**55 PASS / 0 FAIL / 0 SKIP** |

scoop 版 go 的对照（同一冷缓存 + 默认并发崩 exit 2）当日由协调方实测；
本文作者复测时 scoop 的 go shim 已从本机移除（`scoop\shims` 与
`scoop\apps\go` 下均已无 go，会话开始时 10:59 还在），无法二次复现，
该行按「他测 + 下方历史记录」采信。

以下为问题发生时的原始记录（12-10 ~ 12-12）。注意：12-10 矩阵里当时
那套「官方 go1.27.4」也在崩，与今日官方 go1.27.5 的表现相反；安装包
版本/重装等变量当时未隔离，今日实测以官方 go1.27.5 为准。**结论已
更正，勿把旧口径当现状**。

### 12-10 故障记录（历史，结论已更正）

`go build` / `go vet` / `go test -race` / `go mod tidy` 全部失败于同一处：
Go 在 `syscall.StartProcess` spawn `compile.exe` 时 `Exception 0xc0000005`，
crash PC 反复落在 `msvcrt.dll`（PC=0x…5ab060 / 0x…5ab080，末两位不变、基址随
ASLR 漂移）。复现矩阵：scoop go1.27.5 / 官方 go1.27.4(amd64) / go1.27.4(386)
三套工具链，Orca 终端 / 计期任务 / 沙箱 shell 三种环境，均同故障；对照组：
直接跑 `compile.exe -V` 正常、`notepad.exe` 正常、C/PowerShell spawn 正常。

### 12-12 重启后复测：只恢复了串行，并发 spawn 仍崩（历史，结论已更正——崩的只是 scoop 版 go）

owner 重启后复测结论：**串行 spawn 已恢复，并发 spawn 仍触发同一
0xc0000005**（崩溃点与 12-10 完全同形：`syscall.CreateProcess` →
msvcrt PC 尾号 b060/b080）。判据（独立 Go 压测程序，只 spawn
`compile.exe -V`）：par=1×100 全过 exit 0；par=4 与 par=16 均当场崩 exit 2。
对照组：par=32×400 spawn `cmd.exe` 与 gcc 均全过——坑不在 spawn 总量，
在并发拉起工具链二进制。pi 沙箱 bash 与干净 Orca 管理员终端两处都能复现，
不是沙箱现象；清空缓存后干净终端跑 `just gui-build`（默认并发）exit 2，
设 `GOFLAGS=-p=1` 后 mygo 内部构建仍会崩（侥幸与否取决于缓存命中面）。
疑点仍是 UniAccessAgent/UniAccessAgentDaemon 对 CreateProcess 的挂钩，
只是重启后阈值从「必崩」退化为「并发崩」。**处置建议：管控服务重装/
豁免前，Go 命令一律带 `-p=1`（或 `GOFLAGS=-p=1` 经 GOENV 临时文件下发，
勿写 owner 的 go env 配置文件）。**

### 12-12 补跑真实结果（串行前提，全部贴退出码；同批命令换官方 go 默认并发即全绿，见顶部更正矩阵）

| 命令（gui/ 下） | 退出码 | 结果 |
| --- | --- | --- |
| `gofmt -l .` | 0 | 空输出（无需串行前提） |
| `go vet ./...`（默认并发） | 2 | 仍崩 0xc0000005，两次复现 |
| `go vet -p=1 ./...` | 0 | 通过，无输出 |
| `go test -race -count=1 -p=1 ./...` | 0 | ok 5.210s，**-v 实数 55 PASS / 0 FAIL / 0 SKIP**，与静态 55 个 Test 函数一致（基线 41 → 55 ✓） |
| `go mod tidy -diff` | 0 | 零 diff，`=> ../` 与 go-epub 两个 replace 原样保留 |
| `just gui-build`（默认） | 2 | 崩 |
| `GOENV=<临时文件 GOFLAGS=-p=1> just gui-build` | 0 | 成功，产物见下 |

重建产物（`just gui-build` 写 `gui/build/windows-amd64/`，与 justfile 的
`gui-build` 目标一致；根 `build` 目标才写 dist/）：

- `gui/build/windows-amd64/kaf-cli.exe` 20,207,104 B，mtime 2026-12-12 10:49:06
- `gui/build/windows-amd64/kaf-cli-setup-0.1.0-amd64.exe` 6,447,995 B，10:49:15

新 exe 字号复测（离屏 UIA 全角宽度法，与五轮度量同法）：「转换队列」
4 全角 W=48 → **12**；「待处理文件列表」7 全角 W=84 → **12**；空队列提示
25 全角+2 半角 W=255 → **10**（12 档应 ≈306）；拖放提示 13 全角+11 半角
W=193 → **11**（12 档应 ≈211，10 档应 ≈172）。品牌字 15 / 副题 9：新 exe
空态整幅截图与 12-11 旧 exe 同屏截图逐像素 diff **diffpx=0**（1164×721），
渲染零变化，档位不可能动过。owner prefs 哨兵本轮仍 PREF-BEFORE/AFTER=
MISSING（两候选路径本机从不存在），APPDATA 全程隔离 `%TEMP%\kaf-r5`，
跑完 kaf-cli 进程数 0。

**一句话口径（2026-12-12 更正）**：验收与构建直接走官方安装包的 go
（`C:\Program Files\Go\bin`，已前置用户 PATH），冷缓存 + 默认并发全绿，
不需要 `-p=1`；`0xc0000005` 只在 scoop 版 go 上出现，而它已从本机移除。
下方 12-10 ~ 12-12 各节保留原文，口径以本节开头为准。

## item17：封面与排版页题被表单盖死（2026-12-12 定位并修复）

**现象（真实窗口，UIA BoundingRectangle，客户区 1164×721）**：队列选中
一本书后切到「封面与排版」，页题「封面与排版」[224,24 916×15] 与副题
[224,48 916×17] 被第一张卡「封面图」盖住——它量在 **[237,21]**，比页题还
高 3px；整张表单从负 y 开始铺，滚轮怎么滚页题都回不来（空态无此病，
「章节与正则」页有选中也无此病）。截图
`shots/fix17-design-before-selected.png`：页题区整段消失。

**根因（mygo v1.0.0-beta.6 源码级，非猜测）**：`view_design.go` 把
`Row(Grow)`（表单 + 右侧封面预览卡）当页列的第三个孩子，而 mygo 的
`ui.Row()` 底子自带 **`Align(Center)`**（`ui/engine.go:1976`），于是行里的
ScrollView 不设 Height 时：① 跨轴不再 stretch
（`ui/layout_flex.go:734` `stretch := k.align == style.Stretch && …` 为
false）→ ② 跨轴按「内容自然高」量出（`layout_flex.go:746` 不 resolve →
`layout_flex.go:905` natural sizes，实测 ≈958px > 行高）→ ③ 单行行高被钉回
行自身高（`layout_flex.go:959` `lines[0].cross = crossSize`）→ ④ 居中摆放
`room/2` 取负（`layout_flex.go:1105-1106` `case k.align == style.Center:
crossOff = room / 2`），实测首行落在 **y=-76**（真窗 [-31992+224, -31969+1]，
即视口顶之上）。盒高等于内容高 ⇒ 内部零溢出 ⇒ 滚轮空转。章节页的
ScrollView 是列的直接孩子（Grow 给高），同窗对照正常。

**修复（1 行，不动任何视觉刻度）**：`gui/view_design.go` 表单 ScrollView
补 `s.Height(s.Fill)`，跨轴回到 resolve 路径、被行高 constrain，内部溢出
出现、滚动恢复；行保持 Align(Center)，右侧预览卡仍垂直居中（与设计稿
一致）。空态/有选中/切页 revisit 三态页题都在位。

**修后实测（同一量法）**：「封面图」卡回到 **[237,94]**（章节页「正则
规则」同为 [237,94]），页题/副题原位 [224,24]/[224,48] 不被盖；压窗到
1164×561 后页题仍在位、「自定义样式表」[237,699] 裁在视口外——即溢出
在滚动盒内部，不在页头上（`shots/fix17-design-after-selected.png`、
`shots/fix17-design-after-shrink.png`）。离屏 Tester（同引擎滚动
代码）：修复前首行 y=-76、滚轮 dy=0（滚不动）；修复后 y=51、下滚
y=-202、上滚回 y=51。回归测试 `gui/view_design_scroll_test.go`
（TestDesignHeaderStaysAboveForm）在修复前 FAIL（副题底边 y=67 > 首卡顶边
y=30；滚轮 655→655 不动），修复后 PASS。

**已知取证限制**：合成 WM_MOUSEWHEEL/SendInput 滚轮对本机真窗连正常
的章节页都滚不动（harness 局限，与修复无关），故真窗侧只以
BoundingRectangle + 截图为准，滚动行为以离屏 Tester 为准；滚动条不是 UIA
节点、静图里也不可见（mygo 自绘），溢出与否一律以 BoundingRectangle 量。
