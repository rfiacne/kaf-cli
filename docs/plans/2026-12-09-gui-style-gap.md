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
