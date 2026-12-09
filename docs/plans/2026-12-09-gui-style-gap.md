# GUI 与设计稿 (kaf_cli.html) 差距清单

审计基线:分支 `rfiacne/gui-gap-audit-vs` @ `41bb1d4`,MyGo v1.0.0-beta.6。
截图证据(空队列态 4 页 + 修复后 4 页):`%TEMP%/kaf-cli-gui-style/shots/`
(`app-0*` 为修复前,`new-10-*` 为 049a188 修复后)。
风险:new-* 截图用的是临时构建 `%TEMP%/kaf-cli-gui-style/kaf-gui-new.exe`,
`just gui-build` 的正式产物没重建(主检出 `G:/Projects/.../kaf-cli.exe` 被外部
进程僵尸句柄锁定),正式产物与截图版本的差异 = 本分支未合入的全部提交。

## 已修复(提交 049a188)

| 差距 | 根因 | 修法 |
| --- | --- | --- |
| 横向标签页 ≠ 设计稿左侧导航 + 通栏底栏 | 旧 `view.go` 用 `ui.Tabs` | `gui/shell.go`:`navRail`(品牌/四项导航/虚线入队入口)+ `bottomBar`;`ui.TabPanels` 直接盯 `a.page` 信号,测试仍按中文 label 点页 |
| 主按钮红色跟随系统强调色 | beta.6 `ui/window.go:199`:未显式 SetTheme 时 `e.followed()` 无条件采用 Windows accent | `gui/theme.go` `kafTheme()` + `view()` 开头 `ctx.SetTheme()`(定义在 `ui/engine.go:1351`,在任何控件搭起前设主题,信号只触发窗口子树) |
| 状态样式散写色号、字号失控 | 无 token 层 | `gui/theme.go` `shell` 变量(slate/blue-600);侧栏 13px、辅助 9-10px、品牌 15px |
| 底栏缺状态点 | — | `bottomBar`:绿点=就绪、蓝点=在转,接 `a.running` |
| 导航缺队列计数徽章 | — | `navItem` 第一项接 `a.count()`(经 `rev` 信号,反应式) |

## 剩余差距(按影响排序)

1. **卡片 token 旧灰**:`view_queue.go:14-16` 的 `cardStyle`(#e5e7eb/#fafafa)、
   `labelStyle`(#6b7280)还是 gray 系;应换成 `shell.border/shell.panel` 并加
   `s.Radius(shell.cardR)`。详情面板、拖放卡片同受影响。
2. **队列行是纯文本**:`queueRow`(view_queue.go:62)只有书名+一行状态;设计稿是
   卡片行:书名/作者、状态 pill(待转换蓝、完成绿、失败红)、每行进度条。
   `s.Background(func() …)` 反应式底色可直接驱动 pill。
3. **正则页/排版页是纯文本堆叠**:`view_chapters.go`/`view_design.go` 用裸
   `ui.Text` 列 label+值,没有表单卡片分组(设计稿每参数一张卡)。旧代码里
   未使用的 `s.row/s.field/s.area` 帮助函数已随架构修复删除,重建时直接写布局。
4. **无图标**:导航项、按钮、空态区按设计稿应有 lucide 线条图标。beta.6 支持
   内联 SVG:`ui.Icon[V SVGValue]`(ui/image.go:561,ui 根包)+
   `ui.ParseSVG(data []byte)`(ui/image.go:139),lucide 的 SVG 可直接编译期
   `//go:embed` 加载;位图入口是 `ui.DecodeImage`(ui/bitmap.go:87)。
   库不带图标集,需把 lucide SVG 文件入库(ISC 许可)。
   当前品牌位用色块+「K」占位。
5. **CLI 页**:设计稿是命令行卡片 + 复制按钮;现纯文本 + 6 行 TextArea + 清空
   按钮(view_console.go:144-163)。日志区深色块(#0f172a)与设计稿一致,可留。
6. **拖放入口形态**:导航底部虚线入队卡片已对齐,但队列页中空卡片无虚线边框
   (`s.BorderStyle(s.Dashed)` 可用于此)。
7. **原生标题栏**:设计稿是浅色自绘顶栏;现为系统标题栏。beta.6 没有暴露标题栏
   材质/自绘 API(grep TitleBarEffect 无命中),完全自绘需隐藏系统栏再画三键,
   工作量大收益小;建议接受系统标题栏,只统一底色。
8. **字体栈**:设计稿指定 Inter 系;现为 MyGo 默认 Segoe UI(14px)。
   字体族属性是 `style.Font[V StringValue]`(style/attrs_gen.go:1572,无
   `s.FontFamily`),加载自带字体用 `mygo.RegisterFont`(ui/window.go:34),
   需引入字体文件与许可证评估。

## 能力边界修正(逐条对 module cache 复核,替换早期报告的错误结论)

| 早期结论 | 实际(beta.6 已验证) |
| --- | --- |
| 渐变不支持 | 支持:`ui.GradientFill`/`ui.BorderGradient`(ui/styleattrs.go:548/554,`ui.LinearGradient{From,To,Angle,Oklab,Start,End}`);用例 examples/liquid-glass/main.go:196、examples/gallery/styling.go:90 |
| 阴影不支持 | 支持:`style.Shadow[V ShadowValue]`(style/attrs.go:533);绘制层 ui/effect.go:692 读 st.Shadow/st.Shadows,文本阴影 ui/effect.go:670 |
| 字距/行高不支持 | 支持:`style.LetterSpacing`(attrs_gen.go:1689)、`style.LineHeight`(attrs_gen.go:1672) |
| `s.BorderRadius` / `s.FontFamily` | 符号名错:实为 `s.Radius`(style/attrs.go:429)、`style.Font`(attrs_gen.go:1572) |
| `ui.Box()` 不存在 | 存在:ui/engine.go:1970;另有 `ui.Overlay`(ui/overlay.go:19) |
| `ui.Icon` 不存在 | 存在:ui/image.go:561(见上条图标),早期「做不到」误判 |
| 真限制 | 无内置图标集/字体文件;beta.6 无标题栏自绘 API(grep TitleBarEffect 无命中) |

## 数据态截图未验证(输入法干扰)

带文件队列/转换中/完成的渲染路径未截图:`addPaths`→`probeAndTag`(state.go:213)
起后台线程改信号 → `ctx.Post` 唤醒,与旧代码相同;`TestQueueUI`/`TestRunConversion`
覆盖逻辑但不验证外观。文件对话框自动化受输入法干扰失败,与数据态截图待人工
添加 `fixtures/凡人修仙传_混合章节.txt` 后补拍(3 章,可看多行列表与状态流转)。

## 构建备注

- `G:/Projects/kaf-cli/gui/build/windows-amd64/kaf-cli.exe` 被外部进程的僵尸句柄
  锁定(进程已退出未回收),主检出重编译前需先解决或换输出目录;本工作树验证
  一律 `go build -o %TEMP%/kaf-cli-gui-style/kaf-gui-new.exe .`。
- gui 是独立模块:测试要 `cd gui && go test ./...`(41 个全绿)。
