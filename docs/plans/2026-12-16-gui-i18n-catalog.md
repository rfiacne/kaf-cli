# GUI i18n 文案对照表（2026-12-16）

机制：`gui/internal/i18n` 手写文案表（方案 A）。`Text` 字段 = key；zh/en 两表由反射测试保证字段对等、全非空。界面语言存 prefs.json 的 `uiLang` 键（auto|zh|en），**与书籍语种 `lang` 键无关**。切语言经 `langSig` 触发 DynamicOn 整树重搭，热切换即时生效。

行号为 2026-12-16 提交时 `gui/` 树内**首个调用点**；同一字段多个出处只列首个（去重）。


## 左侧导航与底栏(shell.go)

| NavQueue | 转换队列 | Convert Queue | `gui/shell.go:41` |
| NavDefaults | 默认设置 | Defaults | `gui/shell.go:42`, `gui/view_defaults.go:23` |
| NavConsole | CLI 与日志 | CLI & Log | `gui/shell.go:43` |
| DropEntry | 添加 / 拖入 TXT | Add / Drop TXT Files | `gui/shell.go:57` |
| AutoDetectHint | 自动识别编码与书名 | Encoding and title detected automatically | `gui/shell.go:60` |
| InProcessHint | 转换在本进程内由 kaf-cli 完成 | Conversion runs in-process through kaf-cli | `gui/shell.go:62` |
| Stop | 停止 | Stop | `gui/shell.go:127` |
| StartConvert | 开始转换 | Start Conversion | `gui/shell.go:133` |

## 队列列表页(view_queue.go 左列)

| QueueTitle | 待处理文件列表 | Pending Files | `gui/view_queue.go:40` |
| ClearAll | 清空 | Clear | `gui/view_queue.go:42` |
| AddTxt | 添加 TXT | Add TXT | `gui/view_queue.go:50` |
| Remove | 移除 | Remove | `gui/view_queue.go:52` |
| DropHintEmpty | 把 .txt 拖进来,或点上面的「添加 TXT」 | Drop .txt files here, or click Add TXT above. | `gui/view_queue.go:67` |
| DropHintMore | 拖到这里继续添加 | Drop more files here | `gui/view_queue.go:69` |
| EmptyQueueText | 队列为空。书名作者优先从正文识别,识别不到用文件名,都可以改。 | The queue is empty. Titles and authors are read from the content first, falling back to the file name — all editable. | `gui/view_queue.go:73` |
| ReorderHint | 拖动行可以调整转换顺序。 | Drag rows to change the conversion order. | `gui/view_queue.go:75` |
| QueueCountFmt | 队列 %d 本,就绪 %d 本 | Queue: %d books, %d ready | `gui/view_queue.go:106` |
| RulesBtn | 规则 | Rules | `gui/view_defaults.go:97`, `gui/view_queue.go:148` |
| RemoveOne | 移除这本 | Remove this book | `gui/view_queue.go:155` |
| DetailEmpty | 选中一本书后在这里改书名、作者与输出目录。 | Select a book to edit its title, author, and output directory. | `gui/view_queue.go:191` |
| Title | 书名 | Title | `gui/view_design.go:67`, `gui/view_queue.go:197` |
| Author | 作者 | Author | `gui/view_design.go:69`, `gui/view_queue.go:199` |
| Redetect | 从内容重新识别 | Detect From Content | `gui/view_queue.go:206` |
| OutDir | 输出目录 | Output Directory | `gui/view_queue.go:209` |
| OutUnset | (未识别) | (not detected) | `gui/view_queue.go:211` |
| Choose | 选择 | Choose | `gui/view_queue.go:213` |
| LangField | 语种 | Language | `gui/view_queue.go:216` |
| EncField | 文本编码 | Text Encoding | `gui/view_queue.go:220` |
| FormatField | 输出格式 | Output Format | `gui/view_queue.go:223` |
| StatusPrefix | 状态: | Status:  | `gui/view_queue.go:234`, `gui/view_queue.go:236` |
| PickTxtTitle | 选择 TXT 文件 | Select TXT Files | `gui/view_queue.go:246` |
| TxtFilter | TXT 小说 | TXT Novels | `gui/view_queue.go:248` |
| PickFilesFailed | 打开文件选择框失败: | Failed to open the file picker:  | `gui/view_queue.go:252` |
| PickOutTitle | 选择输出目录 | Choose Output Directory | `gui/view_queue.go:267` |
| PickOutFailed | 打开输出目录选择框失败: | Failed to open the directory picker:  | `gui/view_queue.go:273` |

## 状态词(state.go / view_queue.go 的 pill 与状态行)

| StWait | 待处理 | Pending | `gui/i18n.go:87` |
| StReady | 就绪 | Ready | `gui/i18n.go:89` |
| StBad | 无法识别 | Unrecognized | `gui/i18n.go:91` |
| StRunning | 转换中 | Converting | `gui/i18n.go:93` |
| StDone | 已完成 | Done | `gui/i18n.go:95` |
| StFailed | 失败 | Failed | `gui/i18n.go:97` |
| StWaiting | 等待入队 | Waiting to enqueue | `gui/state.go:599` |
| StPreparing | 正在准备… | Preparing… | `gui/state.go:593` |
| SummaryLineFmt | 完成 %d 本,失败 %d 本 | Finished: %d succeeded, %d failed | `gui/state.go:597` |

## 排版表单(view_design.go)

| CoverCard | 封面图 | Cover | `gui/view_design.go:17` |
| CoverMode | 封面模式 -cover | Cover Mode -cover | `gui/view_design.go:18` |
| PickImage | 选本地图片 | Pick Local Image | `gui/view_design.go:21` |
| UseDefault | 改用默认 | Use Default | `gui/view_design.go:22` |
| ImagePicked | 已选: | Selected:  | `gui/view_design.go:25` |
| NoLocalImage | 没用本地图片 | No local image | `gui/view_design.go:27` |
| OrlyColor | orly 主题色 -cover-orly-color(1-16 或 #hex,留空随机) | orly Theme Color -cover-orly-color (1-16 or #hex; blank = random) | `gui/view_design.go:30` |
| OrlyIdx | orly 图案 -cover-orly-idx | orly Pattern -cover-orly-idx | `gui/view_design.go:32` |
| LayoutCard | 段落排版 | Paragraph Layout | `gui/view_design.go:36` |
| AlignLabel | 标题对齐 -align | Heading Alignment -align | `gui/view_design.go:37` |
| IndentLabel | 段落缩进字数 -indent | Paragraph Indent (characters) -indent | `gui/view_design.go:39` |
| BottomLabel | 段落间距 -bottom(可写 em、px) | Paragraph Spacing -bottom (em or px) | `gui/view_design.go:41` |
| LineHeightText | 行高 -line-height(留空用 1.5rem) | Line Height -line-height (default 1.5rem) | `gui/view_design.go:43` |
| TitleSizeText | 标题字号 -title-size(单位 rem,留空用 1.8) | Heading Size -title-size (in rem; default 1.8) | `gui/view_design.go:45` |
| CSSCard | 自定义样式表 | Custom Stylesheet | `gui/view_design.go:49` |
| PickCSS | 选 CSS 文件 | Pick CSS File | `gui/view_design.go:51` |
| ClearCSS | 清除 | Clear | `gui/view_design.go:52` |
| CSSBuiltin | 只用内置样式 | Built-in styles only | `gui/view_design.go:53` |
| CSSNote | 样式文件会被原样追加到默认样式之后,优先级高于命令行里的 -custom-css。 | The stylesheet is appended verbatim after the default styles and takes priority over -custom-css on the command line. | `gui/view_design.go:56` |
| CoverLocalLine | 封面:本地图片 | Cover: local image | `gui/view_design.go:81` |
| CoverOrlyLine | 封面:转换时联网生成 orly 色卡 | Cover: orly color card generated online while converting | `gui/view_design.go:85` |
| CoverNoneLine | 封面:不使用 | Cover: none | `gui/view_design.go:87` |
| CoverAutoLine | 封面:同目录 cover.png | Cover: cover.png in the same directory | `gui/view_design.go:89` |
| PickCoverTitle | 选择封面图片 | Select Cover Image | `gui/view_design.go:111` |
| ImageFilter | 图片 | Images | `gui/view_design.go:112` |
| PickCoverFailed | 打开封面图片选择框失败: | Failed to open the cover image picker:  | `gui/view_design.go:116` |
| PickCSSTitle | 选择 CSS 文件 | Select CSS File | `gui/view_design.go:129` |
| PickCSSFailed | 打开 CSS 文件选择框失败: | Failed to open the CSS file picker:  | `gui/view_design.go:134` |

## 规则表单(view_chapters.go)

| RulesCard | 正则规则 | Regex Rules | `gui/view_chapters.go:19` |
| MatchLabel | 章节标题正则 -match | Chapter Title Regex -match | `gui/view_chapters.go:20` |
| VolMatchLabel | 卷标题正则 -vol-match | Volume Title Regex -vol-match | `gui/view_chapters.go:22` |
| ExcludeLabel | 排除正则 -exclude(匹配上的行不算章节) | Exclude Regex -exclude (matching lines do not count as chapters) | `gui/view_chapters.go:24` |
| UnknownLabel | 无标题章节的名字 -unknown | Name for Untitled Chapters -unknown | `gui/view_chapters.go:26` |
| ChapterLayoutCard | 章节排版与附加 | Chapter Layout & Extras | `gui/view_chapters.go:30` |
| SeparateLabel | 章节序号与标题分开排版 -separate | Keep Chapter Numbers Separate -separate | `gui/view_chapters.go:31` |
| SeparateCheck | 把「第一章」这类序号单独成段 | Put ordinals like 第一章 on their own paragraph | `gui/view_chapters.go:32` |
| TipsLabel | 附加章节 -tips | Extra Chapters -tips | `gui/view_chapters.go:33` |
| TipsCheck | 在书的首尾加入「制作说明」章节(命令行默认加) | Add a Colophon chapter at the start and end of the book (on by default on the CLI) | `gui/view_chapters.go:34` |
| ParseTry | 试解析 | Try Parse | `gui/view_chapters.go:40`, `gui/view_chapters.go:43` |
| Parsing | 解析中… | Parsing… | `gui/view_chapters.go:47` |
| ParseNever | 还没试过 | Not tried yet | `gui/view_chapters.go:49` |
| ChapterListLabel | 章节列表 | Chapter List | `gui/view_chapters.go:55` |
| ChapterListEmpty | 点「试解析」后,这里列出识别到的章节标题。 | Run Try Parse to list the detected chapter titles here. | `gui/view_chapters.go:64` |
| UntitledTitle | (无标题) | (Untitled) | `gui/chapters.go:71` |

## 默认设置页与抽屉(view_defaults.go)

| DefaultsHint | 这里改的是新书继承的默认值；某一本要单独不同，在队列那一行点「规则与排版」。 | These are the defaults new books inherit; to change one book only, click Rules on its queue row. | `gui/view_defaults.go:24` |
| Close | 关闭 | Close | `gui/view_defaults.go:92` |
| DrawerHint | 只影响这一本；新书继承「默认设置」页里的值。 | Affects this book only; new books inherit the values from the Defaults page. | `gui/view_defaults.go:94` |
| TabLayout | 排版 | Layout | `gui/view_defaults.go:97` |

## 界面语言卡(view_defaults.go 新增)

| UILangCard | 界面语言 | Interface Language | `gui/view_defaults.go:30` |
| UILangFollow | 跟随系统 | Follow System | `gui/view_defaults.go:38` |
| UILangSaveFailed | 界面语言没能保存: | Failed to save the interface language:  | `gui/view.go:42` |

## 命令行与日志页(view_console.go)

| CLIPreviewTitle | 等价 kaf-cli 命令 | Equivalent kaf-cli Command | `gui/view_console.go:226` |
| CopyCommand | 复制命令 | Copy Command | `gui/view_console.go:227` |
| CLIPreviewHint | 命令行按当前设置生成,可以贴进终端里跑。 | The command reflects your current settings — paste it into a terminal to run. | `gui/view_console.go:234` |
| CopyFailed | 复制命令失败: | Failed to copy the command:  | `gui/view_console.go:243` |
| CopyDone | 命令已复制,贴进终端就能跑 | Command copied — paste it into a terminal to run | `gui/view_console.go:247` |
| RunLog | 运行日志 | Run Log | `gui/view_console.go:261` |
| ClearLog | 清空日志 | Clear Log | `gui/view_console.go:279` |

## 入队与转换流程(state.go / convert.go / redetect.go / prefs.go / chapters.go)

| StopFirst | 正在转换,先点「停止」再加入文件。 | Conversion is running — click Stop before adding more files. | `gui/state.go:343` |
| NoFilesPicked | 没选中文件。 | No file selected. | `gui/state.go:393` |
| SummaryNothing | 没收到文件:把 .txt 拖进窗口,或用「选择 TXT 文件」。 | Nothing added: drop .txt files into the window, or use Select TXT Files. | `gui/state.go:404` |
| SummaryAddedFmt | 加入 %d 本。 | Added %d book(s). | `gui/state.go:406` |
| SummaryAddedSkippedFmt | 加入 %d 本,跳过 %d 个(不是 txt / 不存在 / 已在队列)。 | Added %d; skipped %d (not txt / missing / already in queue). | `gui/state.go:408` |
| SummaryNoneFmt | %d 个都没加入:不是 txt、已经在了,或者文件不存在。 | None of the %d files were added: not txt, already in queue, or missing. | `gui/state.go:410` |
| RememberFailed | 没能记住设置: | Failed to save settings:  | `gui/prefs.go:52` |
| RedetectNothing | 未能从内容识别出书名或作者,保持原值 | Could not detect a title or author from the content; values kept | `gui/redetect.go:21` |
| Canceled | 已取消 | Canceled | `gui/convert.go:38`, `gui/convert.go:129`, `gui/convert.go:137` |
| FileGone | 文件已经不在了 | The file is gone | `gui/convert.go:122` |
| ParseFileGone | 这个 txt 读不到了,可能已被移走或改名 | This txt can no longer be read — it may have been moved or renamed | `gui/chapters.go:62` |
| ParseFailed | 解析失败: | Parse failed:  | `gui/chapters.go:69` |
| ParseNoMatch | 一章都没匹配上,把正则放宽一点 | No chapters matched — try loosening the regex | `gui/chapters.go:73` |
| ParseChaptersFmt | %d 章 | %d chapters | `gui/chapters.go:75` |

## 完成提示与通知(finish.go / tray.go)

| OpenFolder | 打开所在文件夹 | Open Folder | `gui/finish.go:86` |
| FinishToastTitleFmt | 转换完成:成功 %d 本 | Conversion finished: %d book(s) succeeded | `gui/finish.go:75` |
| FinishToastFailedFmt | 失败 %d 本,原因见「CLI 与日志」 | %d book(s) failed — see the CLI & Log page | `gui/finish.go:81` |
| FinishToastOutFmt | 输出目录:%s | Output directory: %s | `gui/finish.go:83` |
| FinishNoteTitleFmt | 转换完成：成功 %d 本 | Conversion finished: %d book(s) succeeded | `gui/tray.go:152` |
| FinishNoteFailedFmt | 失败 %d 本，原因见「CLI 与日志」 | %d book(s) failed — see the CLI & Log page | `gui/tray.go:155` |
| FinishNoteOutFmt | 输出目录：%s | Output directory: %s | `gui/tray.go:157` |
| OpenDirFailFmt | 打不开 %s:%s | Cannot open %s: %s | `gui/finish.go:91` |
| OpenDirFailNoteFmt | 打不开 %s：%s | Cannot open %s: %s | `gui/tray.go:125` |
| NotifyFailedFmt | 系统通知没发出去：%s | The system notification could not be delivered: %s | `gui/tray.go:144` |

## 托盘菜单(tray.go)

| TrayShow | 显示主窗口 | Show Window | `gui/i18n.go:50` |
| TrayQuit | 退出 | Quit | `gui/i18n.go:52` |

## 下拉选项的展示名(settings 存的值是持久化键,展示时才翻译)

| OptEncAuto | 自动 | Auto | `gui/i18n.go:63` |
| OptLangZh | 简体中文 | Simplified Chinese | `gui/i18n.go:65` |
| OptLangZhTW | 繁體中文 | Traditional Chinese | `gui/i18n.go:67` |
| OptCoverAuto | 同目录 cover.png | cover.png in the same folder | `gui/i18n.go:69` |
| OptCoverOrly | orly 色卡(联网) | orly color card (online) | `gui/i18n.go:71` |
| OptCoverNone | 不使用封面 | No cover | `gui/i18n.go:73` |
| OptOrlyRandom | 随机 | Random | `gui/i18n.go:75` |

## 备注

- `gui/convert.go` 的 `canceledText = "已取消"`:cleanError 可能跑在后台线程(拿不到当前文案表)的常量兜底。所有正常展示路径(runQueue 取消分支、chapters.go 解析取消、cleanError 调用处的覆盖逻辑)都改用 `T().Canceled`/`txt.Canceled`,该常量与表中 Canceled 条目同文案,只在极端兜底路径生效。
- 本表行号以合并后的树(master,基线 3f125d5 + i18n 分支变基)为准,135 条目、143 处引用已用脚本逐条复核:每处引用行都含对应字段名。
