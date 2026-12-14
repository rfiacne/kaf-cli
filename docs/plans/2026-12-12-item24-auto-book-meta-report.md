# item24 书名/作者自动识别 — 实现报告(未提交,工作区 merman @ 3aeab84)

## 1. 实现顺序与现状复核(我自己的 file:line 证据,基于基线 3aeab84)

复核结论与任务描述一致,补充两处任务未提到的事实:

| 现状 | 证据 |
| --- | --- |
| 只有文件名正则,知轩藏书风格 | `internal/core/convert.go:19-21`(改后 21)`bookInfoReg = 《(.*)》.*作者[：:](.*).txt`,且它匹配的是**整个传入路径**而非 Base(这是旧测试 `TestCheckSanitizesDerivedOutName/路径分隔符不能变成子目录` 隐含依赖的行为,改造时必须保留) |
| 文件名解析与回退 | `convert.go:54-68`(改前)`parseBookInfoFromFilename`:命中《》+作者则取用;作者仅在 `=="" || ==defaultAuthor` 时覆盖;书名保底=文件名去扩展名 |
| 默认作者兼「用户没填」判据 | `convert.go:24` `defaultAuthor = "YSTYLE"`;另发现 **`internal/model/book.go:167` `SetDefault` 也会把空作者填成 "YSTYLE"**(字面量重复,口径仍是同一个值,未动) |
| 正文侧完全不识别 | `internal/core/parser.go` 全文无书名/作者抽取;`Check`(convert.go:28)不读 txt 内容 |
| `maxTitleLen` | `parser.go:293-299`,把 `book.Max`(uint)夹到 int 上限,「超限按不限」 |
| GUI 探测链 | `gui/convert.go:105 probeBook` → `kafcli.Check`;`gui/state.go:193-206 newItem` 把 `info.Bookname/Author` 写入 `it.bookname/it.author` 信号 → 右栏字段(信号驱动,入队即填、选中即显示) |
| 提示语 | `gui/view_queue.go:68` |

顺序:复核现状 → 跑基线测试(见 §5,**改动前全绿**)→ 列规则表(§2)→ 写纯函数 `internal/core/detect.go` → 接线 Check/kaf.go → GUI 最小接线 → 补测试(§3)→ 全量复验(§5)。

## 2. 识别规则表

两层优先级:**用户显式值 > 正文层 > 文件名层 > 保底**。
「用户没填」判据统一沿用 convert.go 既有口径:书名 `==""`,作者 `=="" || ==defaultAuthor`(detect.go:104-113,与 parseBookInfoFromFilename 同一判据,没有第二套)。

正文层入口:`readHeadLines` 只读文件头 **64KB**(`detectHeadBytes`,detect.go:31)内**前 200 个非空行**(`detectScanLines`,detect.go:28),编码探测与 `readTxt` 共用 `pickEncoding/pickDecoder`;识别为纯函数 `extractMetaFromContent(lines, maxLen)`,书名/作者先到先得不改。

| # | 触发条件 | 取用 | 清洗/校验 | 置信来源 |
| --- | --- | --- | --- | --- |
| C1 | 行首 `书名[：:]X`(含全半角冒号、`书 名`) | 书名=X | cleanTitle | 正文 |
| C2 | 整行 `《X》`,行尾只允许噪声(cleanMetaNoise 后为空) | 书名=X | cleanTitle | 正文 |
| C3 | 整行 `作\s*者[：:]X` / `著\s*者[：:]X` | 作者=X;行内含《Y》时 Y→书名、《》前才是作者;否则**紧邻上一行**按书名校验通过则→书名 | cleanAuthor/cleanTitle | 正文 |
| C4 | 同行 `X〔作\|著〕者[：:]Y`(前缀≤60字符) | 作者=Y;前缀 X 含《》取括号内,否则整段按书名校验 | cleanAuthor/cleanTitle | 正文 |
| F1 | `《X》…作者：Y.txt`(既有 bookInfoReg) | 书名=X,作者=Y | 先清洗;**清洗后为空回退原始捕获组**(保住旧测试对 `《a/b/c》`、`《..》` 病态名交给 SanitizeFileName 的旧行为,零回归) | 文件名 |
| F2 | `作者：X《Y》.txt`(新增) | 作者=X,书名=Y | 双侧校验,不过整体放弃 | 文件名 |
| F3 | `书名 - 作者.txt` / `书名_作者.txt`(新增,按第一个分隔符切一刀) | 书名/作者 | 双侧都必须过校验(宁可漏认;`2023-10-01 笔记`、`第1234章-正文` 均被拒) | 文件名 |
| B | 全都没识别出 | 书名=文件名去扩展名,作者不动(默认 YSTYLE) | — | 保底(现状不变) |

清洗 `cleanMetaNoise`(detect.go:278):去 `http…/www.…` 网址、`（校对版全本）/(完结)/【知轩藏书】`式噪声括号组、`知轩藏书/txt下载/E书/手打/校对版/精校版` 裸噪声词、残留 `.txt`、空括号;压缩空白并 trim 标点。
书名校验 `cleanTitle`:清洗后非空、**长度 ≤ maxTitleLen**(超限丢弃;`-max` 生效,测试 TestDetectBookMetaRespectsMaxFlag)、非 `第X章/节/回/卷…` 开头、非数字开头(`001 楔子`)、不含句子级标点(`，。！？、；…（）()` — 拦截「本书由起点官网首发，作者：X」式宣传语)。作者 `cleanAuthor` 比书名宽松(允许标点,去尾部「著/译」)。
已知取舍:E书 出现在书名开头会被当噪声(测试里以注释钉住);F1 分支为保零回归未强制长度/章节名拒判。

## 3. 测试(每类真实样本 + 反向样本)

`internal/core/detect_test.go`(10 个 Test,共 ~40 断言组):
- `TestExtractMetaFromContent` 22 例:真实样本(上行为书名/`书名：`+`作者：`/`《遮天》（校对版全本）`+`知轩藏书 txt下载`/`《神墓》(完结)`/同行 `X 作者：Y`/`《X》 作者：Y`/`作者：辰东《神墓》`/`著 者：`/半角冒号/噪声清洗);**反向样本**(`第1章`、`第一章`、`001 楔子`、目录页、行首网址、纯正文无元信息、`作者：`空值、40字超长书名丢弃、`《第一章 起点》`、句中《》、宣传语、`《X》小说,起点首发`)。
- `TestExtractMetaFromFilename` 8 例(知轩旧风格回归锁 + 3 种新形态 + 3 个反向)。
- `TestCleanMetaNoise` 清洗边界 7 例。
- `TestCheckPrefersContentOverFilename`(正文赢过文件名)、`TestCheckFallsBackToFilename`(正文无元信息→文件名;再没有→保底)、`TestCheckKeepsExplicitMeta`(显式值不覆盖;默认作者可被覆盖)、`TestDetectBookMetaSource`(来源标记 正文/文件名/全空;不改 book 字段;文件不存在不报错)、`TestCheckDetectsMetaFromGB18030File`(GBK 书头)、`TestReadHeadLinesCap`(200 行封顶+空行不占额+缺文件 nil)、`TestDetectBookMetaRespectsMaxFlag`(-max 上限)。

GUI(`gui/redetect_test.go`):入队即从正文填字段;`redetectFromContent` 手改后填回、识别不到保持原值并提示。
既有测试**只改了一处断言**:`gui/state_test.go TestAddPathsProbesEachBook` 的夹具 `人间词话_李煜.txt` 原断言「作者不拆=YSTYLE」,与任务要求的 `书名_作者.txt` 新模式直接冲突——按新语义改为 书名=人间词话、作者=李煜,并在注释里记录这是 item24 行为变更,非回归。核心层 `convert_test.go TestParseBookInfoFromFilename` 原样未动、全绿。

## 4. 改动清单

新增:
- `internal/core/detect.go`(全文,321 行):BookMeta(detect.go:38)、DetectBookMeta(:87)、parseBookInfoFromContent(:104)、readHeadLines(:123)、extractMetaFromContent(:170)、extractMetaFromFilename(:240)、normalizeMetaLen(:269)、cleanMetaNoise(:278)、cleanTitle(:291)、cleanAuthor(:310)。
- `internal/core/detect_test.go`、`gui/redetect.go`、`gui/redetect_test.go`。

修改(逐行):
- `internal/core/convert.go`::26 Check 文档;:36 新增 `parseBookInfoFromContent(book)`(在 :37 文件名层之前→正文优先);:56-71 parseBookInfoFromFilename 改走 extractMetaFromFilename(判据/保底行为不变)。
- `kaf.go`::101-109 新增 `type BookMeta`、`func DetectBookMeta`;:111-112 Check 文档;:125 `-bookname` 帮助文案改为与实现一致。
- `README.md`:102 帮助快照同步(:bookname 行)。
- GUI(仅接线,未动渲染/样式;与另一 worker 的 gui 渲染文件无交集):
  - `gui/convert.go`:102-105 probeBook 注释更正(Check 现读头部 64KB);
  - `gui/view_queue.go`:68 提示语改为「队列为空。书名作者优先从正文识别,识别不到用文件名,都可以改。」;:148-150 作者字段下新增 `ui.Button("从内容重新识别").OnClick(...redetectFromContent)` 共 2 行(+1 行注释);
  - `gui/redetect.go`(新):redetectFromContent(:11)——复用 kafcli.DetectBookMeta,识别到填字段、识别不到提示并保持原值;
  - `gui/state.go` **未改**:入队探测已把识别结果填进 `it.bookname/it.author` 信号(state.go:205-206),右栏选中即显示、可继续编辑,无需接线。

## 5. 验证(Go 用官方 `C:\Program Files\Go\bin` go1.27.5;scoop 版未用)

注:本机直连 proxy.golang.org 超时,统一加 `GOPROXY=https://goproxy.cn,direct`(环境问题,与改动无关)。

- **基线**(改动前):`go test -count=1 ./...` 根模块+gui 全绿。
- **改动后** `gofmt -l .` 与 `gofmt -l gui`:空输出。
- `go vet ./...`(根)与 `cd gui && go vet ./...`:无输出通过。
- 根 `go test -race -count=1 ./...`:12 个包全部 `ok`(kaf-cli 1.478s、internal/core 1.421s、lib 3.793s…)。
- `cd gui && go test -race -count=1 ./...`:`ok github.com/ystyle/kaf-cli/gui 5.765s`。
- 未 commit/push/开 PR(遵守 owner 规则)。未做真窗口测试(无必要:按钮接线由 go test 覆盖,未模拟任何键盘输入)。


---

# 复验修复(12-12 第二轮)

owner 三本真书实测暴露三问题,逐条处理:

## 问题1(必修):带标点书名被一刀切标点防线误杀
- 根因:cleanTitle 的 titlePunctReg「含，。！？、；…括号即拒」把「我大学生，你让去先登斩将？」(紧邻作者行上一行)拒掉。
- 修法:书名判定拆证据两级(cleanTitleLevel strong 参数)。强证据路径=紧邻作者行的上一行、独占一行《X》、书名号内(含知轩文件名/作者行内《》)放行「，、：·？！」;弱证据路径(同行裸前缀「X 作者：Y」、文件名短横/下划线切分)维持旧的全标点拒绝。
- 不分强弱的新防线:titleBadPunctReg(含。；…或括号引号)、titleClauseEndReg(以，、：:,结尾=被截断残句/词条,如「他叫辰东，」「简介：」)、chapterStartReg、数字开头、长度超过 min(maxLen, metaTitleLenCap=30)。
- 关键配套:cleanMetaNoise 不再剥句读标点(原来把尾部「，。」洗掉,残句会洗成「像书名」骗过防线);作者侧改在 cleanAuthor 里单独剥尾部句读。
- 必不回归的反向样本逐条 PASS(go test -v 实录):章节名行不当书名 / 超长书名被丢弃 / 正文行中间的书名号不当书名 / 宣传语里的作者不产出错误书名 / 书名号独占行但行尾有别的文字不算书名;新增防线样本「以逗号收尾的行」「含句号的行」「31字书名超 metaTitleLenCap」也 PASS。

## 问题2(小修):Source 语义
- BookMeta 改为逐字段来源:TitleSource/AuthorSource("正文"/"文件名"/空=该字段未识别),删除整体 Source(kaf.go 与 core detect.go 文档同步)。
- DetectBookMeta 行为随之变为逐字段回退:正文只认到作者时,AuthorSource=正文、书名由文件名补齐且 TitleSource=文件名(TestDetectBookMetaSource 混合来源用例钉住)。

## 问题3:真书 fixture 与实测
- detect_test.go 新增:TestExtractMetaFromContent 三条真书开头样本(我大学生…含，？/聚宝仙盆首段/苟成武圣含：)、TestExtractMetaFromFilename 两条真书文件名样本(带，？不硬拆+保底、知轩风格带标点)、TestCheckFixtureRealHeads(三本书头 fixture 走 Check 端到端)、TestFilenameFallbackKeepsPunctuatedTitle(文件名保底时？不被吞)。
- 三本书修后实测(用一次性探针 KAF_PROBE_DIR 跑的,探针已按协调者要求删除,见文末「清理确认」):
  - 聚宝仙盆.txt => 书名="聚宝仙盆"(来源=正文) 作者="香果味奶茶"(来源=正文)
  - 苟成武圣：从每日结算开始.txt => 书名="苟成武圣：从每日结算开始"(来源=正文) 作者="爱偷懒的小寻"(来源=正文)
  - 我大学生，你让去先登斩将？.txt => 书名="我大学生，你让去先登斩将？"(来源=正文) 作者="苟不是鹅"(来源=正文) ← 修复前书名为空

---

# 清理确认(12-12 第三轮,收尾)

- 一次性实测探针 `probe_realbooks_test.go` 已删除(读 owner Downloads,不进产品仓;三本书头样本已以 fixture 形式常驻 detect_test.go)。`git status` 中不再出现该文件。
- 删除后复跑全量验收(Go 官方 `C:\Program Files\Go\bin`,go1.27.5 windows/amd64;GOPROXY=https://goproxy.cn,direct,直连 proxy.golang.org 超时属环境问题):
  - 根模块 `gofmt -l .`:空输出;`go vet ./...`:通过;`go test -race -count=1 ./...`:12 包全 ok(kaf-cli 1.472s、cmd/cli 1.423s、cmd/mcp 1.343s、internal/converter 1.469s、internal/core 1.439s、internal/mcp 1.641s、internal/model 1.158s、internal/progress 1.112s、internal/style 1.142s、internal/utils 1.666s、lib 4.434s、pkg/analytics 1.251s)。
  - `cd gui`:`gofmt -l .`:空输出;`go vet ./...`:通过;`go test -race -count=1 ./...`:`ok github.com/ystyle/kaf-cli/gui 5.414s`。
- ① `git status` 全部改动均服务于 item24 书名/作者识别两个需求,无夹带:README.md(-bookname 帮助快照同步)、gui/convert.go(probeBook 注释更正)、gui/state_test.go(夹具断言按新语义更新)、gui/view_queue.go(提示语+重新识别按钮)、internal/core/convert.go(Check 接线)、kaf.go(BookMeta/DetectBookMeta 导出+帮助文案)、新增 internal/core/detect.go、internal/core/detect_test.go、gui/redetect.go、gui/redetect_test.go、本报告。
- ② **未 commit、未 push、未开 PR**;基线仍为 3aeab84(分支 rfiacne/auto-detect-book-title),以上改动全部在工作区,合并时以 `git status`/`git diff` 为准。

## GUI 真窗口端到端验收(task_7fe5c0f7eec6 / task_0b4a106a648d,2026-12-12)

产物:`cd gui && go tool mygo build`(官方 go1.27.5 + GOPROXY=goproxy.cn)→ `gui/build/windows-amd64/kaf-cli.exe`(19.3MB,该目录被 git-ignore,未碰 owner 主检出 `G:/Projects/kaf-cli/gui/build`)。

脚本:`C:\tmp\kaf-item24-gui\run2.ps1`(pwsh 7.7.1),日志 `run2_out.txt`,截图 `C:\tmp\kaf-item24-gui\shots\`。

**纪律执行**:APPDATA 重定向到 `C:\tmp\kaf-item24-gui\appdata_final`(主人真实 `%APPDATA%\kaf-cli\preferences.json` 前后 SHA256 一致:`7CFF…86820`,UNTOUCHED=True;临时目录里只落了新 app 自己的 preferences/window-state/空 crash.log);主窗口 `SetWindowPos` 到 (-32000,-32000);物理光标全程停 (0,0);全程零键盘模拟(无 SendKeys/SendInput/keybd_event/剪贴板);截图 `PrintWindow`+`PW_RENDERFULLCONTENT(2)`,非 CopyFromScreen;收尾只 `Stop-Process` 自己的 PID。

**注入链**:UIA Invoke「添加 TXT」在后台 job(Invoke 同步阻塞至对话框关闭)→ 主线程 20ms 轮询本 pid 的 `#32770`(标题「选择 TXT 文件」)→ 祖先类名判据定位文件名 Edit(排除地址栏/搜索框)→ `WM_SETTEXT` 注入三条带引号全路径 → `WM_GETTEXT` 断言三个文件名全在(READBACK_LEN=139)→ `BM_CLICK`「打开(&O)」→ 对话框关闭,队列=3。

**断言读数(UIA ValuePattern 读 书名/作者,逐本按卡片文件名配对)**:
- 聚宝仙盆.txt → 书名=聚宝仙盆,作者=香果味奶茶;点「从内容重新识别」后不变(True/True/不变=True)
- 苟成武圣：从每日结算开始.txt → 书名=苟成武圣：从每日结算开始,作者=爱偷懒的小寻;同上全 True
- 我大学生，你让去先登斩将？.txt → 书名=我大学生，你让去先登斩将？,作者=苟不是鹅;同上全 True

截图:`dialog_attempt1.png`(文件对话框)、`queue_3items.png`、`item0/1/2_fields.png`(右侧书名/作者字段肉眼可读)、`final_state.png`,均为非黑屏(采样像素验证)。

**调试期间发现的自动化坑(供后续复用,不影响产品代码)**:mygo 的 UIA Invoke 会同步派发 OnClick,模态对话框期间 Invoke 挂起至对话框关闭;若在 Invoke 挂起期间让物理光标悬停在**另一个 kaf-cli 实例**的「添加 TXT」上,mygo press 会在光标处合成指针事件打中那个实例(本次 15:40-15:41 三次串台,主人的实例被误加了 3 本;主人本人也在弹窗上协助点过几次)。**规避**:Invoke 前 `SetCursorPos(0,0)`,并只信任自己 pid 的窗口/树。产品代码零改动,git status 与清理轮一致(11 项,无新增)。

## 「从内容重新识别」控件等级收敛(task_b9334da2893d,2026-12-12)

owner 复核 GUI 验收通过,但指出该按钮原为整宽蓝描边大按钮,夹在「作者」与「输出目录」之间像主操作,与稿子控件等级不符。

**改法**(只动 `gui/view_queue.go` 这一处,owner 点名的渲染/布局文件 theme.go、icons.go、main.go、view_console.go、resources/icon.png 全未碰):按稿子次级按钮一档处理——同「清空」(`text-[11px]`)、「复制 CLI」(细边框白底)的写法,`ui.Row()+ui.Spacer()` 右对齐、`s.FontSize(shell.fontMicro)`(=11px,与稿子 11px 一致)、不整宽、不加粗不填色,位置在作者字段下方右对齐。

**回归**:gui `gofmt -l .` 空;`go vet ./...` 过;`go test -race -count=1 ./...` 58 全过。重建 `gui/build/windows-amd64/kaf-cli.exe` 后重跑 run2.ps1 全流程:队列=3,三本 ASSERT TITLE_OK/AUTHOR_OK/UNCHANGED_AFTER_REDETECT 依旧全 True(新按钮 UIA 名不变,点得到、点得动),主人 preferences.json 哈希前后一致。

**改后截图**(与验收轮同角度同流程,PrintWindow+PW_RENDERFULLCONTENT,作者字段下方右侧小按钮):

![重新识别按钮改后](./2026-12-12-item24-redetect-btn-after.png)

源文件:`C:\tmp\kaf-item24-gui\run2_out_v2.txt`、`C:\tmp\kaf-item24-gui\shots\item2_fields.png`。仍未 commit、未 push、未开 PR;基线 3aeab84。
