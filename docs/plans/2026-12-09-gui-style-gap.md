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
2. **封面/CSS 的 Dialog.Open 失败仍静默**(`view_queue.go` `pickOutDir` 同款):
   `pickFiles` 已在 d0b4c05 留痕,另两处待同款处理(小)。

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
- 文件对话框自动化配方:TOPMOST+ALT 抢焦点 → RawViewWalker 找 `ComboBoxEdit` →
  SendInput unicode 逐字 20ms → **只点「打开(O)」按钮(ENTER 会让 GetResults
  拿空)**。脚本:`%TEMP%/kaf-cli-gui-style/shotimpl.ps1`。
- 焦点在别的窗口时物理点击只激活不投递,主窗口点击前 `SetForegroundWindow`。

## 构建备注

- gui 是独立模块:`cd gui && go build ./... && go vet ./... && go test ./...`
  (53 个全绿)。
- 本工作树 `just gui-build` 正常;主检出 G:/Projects 的旧产物曾被外部进程僵尸句柄
  锁定,与本树无关。
