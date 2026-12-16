package i18n

// Text 承载 GUI 全部界面文案。zh 与 en 两张表字段一一对应,
// 反射测试(i18n 包内 text_test.go)保证两边都非空、不缺字段。
//
// 中文一律照抄抽取前的原文(含全角/半角标点差异),改动它等于改界面,
// 要过 owner 审。英文按地道软件 UI 措辞写,同样过 owner 逐条审,
// 对照表见 docs/plans/2026-12-16-gui-i18n-catalog.md。
//
// 只放**展示用**文案。路径、正则、给程序看的标记、日志里的分级关键字
// 不属于这里(理由见交付报告)。
type Text struct {
	// ---- 左侧导航与底栏(shell.go) ----
	NavQueue       string // 转换队列
	NavDefaults    string // 默认设置
	NavConsole     string // CLI 与日志
	DropEntry      string // 添加 / 拖入 TXT
	AutoDetectHint string // 自动识别编码与书名
	InProcessHint  string // 转换在本进程内由 kaf-cli 完成
	Stop           string // 停止
	StartConvert   string // 开始转换

	// ---- 队列列表页(view_queue.go 左列) ----
	QueueTitle      string // 待处理文件列表
	ClearAll        string // 清空
	AddTxt          string // 添加 TXT
	Remove          string // 移除
	DropHintEmpty   string // 把 .txt 拖进来,或点上面的「添加 TXT」
	DropHintMore    string // 拖到这里继续添加
	EmptyQueueText  string // 队列为空。书名作者优先从正文识别,识别不到用文件名,都可以改。
	ReorderHint     string // 拖动行可以调整转换顺序。
	QueueCountFmt   string // 队列 %d 本,就绪 %d 本
	RulesBtn        string // 规则(队列行按钮与抽屉页签共用)
	RemoveOne       string // 移除这本(行尾 ✕ 按钮的无障碍名)
	DetailEmpty     string // 选中一本书后在这里改书名、作者与输出目录。
	Title           string // 书名
	Author          string // 作者
	Redetect        string // 从内容重新识别
	OutDir          string // 输出目录
	OutUnset        string // (未识别)
	Choose          string // 选择
	LangField       string // 语种
	EncField        string // 文本编码
	FormatField     string // 输出格式
	StatusPrefix    string // 状态:
	PickTxtTitle    string // 选择 TXT 文件
	TxtFilter       string // TXT 小说
	PickFilesFailed string // 打开文件选择框失败:
	PickOutTitle    string // 选择输出目录
	PickOutFailed   string // 打开输出目录选择框失败:

	// ---- 状态词(state.go / view_queue.go 的 pill 与状态行) ----
	StWait         string // 待处理
	StReady        string // 就绪
	StBad          string // 无法识别
	StRunning      string // 转换中
	StDone         string // 已完成
	StFailed       string // 失败
	StWaiting      string // 等待入队(底栏初始)
	StPreparing    string // 正在准备…
	SummaryLineFmt string // 完成 %d 本,失败 %d 本(底栏汇总)

	// ---- 排版表单(view_design.go) ----
	CoverCard       string // 封面图
	CoverMode       string // 封面模式 -cover
	PickImage       string // 选本地图片
	UseDefault      string // 改用默认
	ImagePicked     string // 已选:
	NoLocalImage    string // 没用本地图片
	OrlyColor       string // orly 主题色 -cover-orly-color(1-16 或 #hex,留空随机)
	OrlyIdx         string // orly 图案 -cover-orly-idx
	LayoutCard      string // 段落排版
	AlignLabel      string // 标题对齐 -align
	IndentLabel     string // 段落缩进字数 -indent
	BottomLabel     string // 段落间距 -bottom(可写 em、px)
	LineHeightText  string // 行高 -line-height(留空用 1.5rem)
	TitleSizeText   string // 标题字号 -title-size(单位 rem,留空用 1.8)
	CSSCard         string // 自定义样式表
	PickCSS         string // 选 CSS 文件
	ClearCSS        string // 清除
	CSSBuiltin      string // 只用内置样式
	CSSNote         string // 样式文件会被原样追加到默认样式之后,优先级高于命令行里的 -custom-css。
	CoverLocalLine  string // 封面:本地图片
	CoverOrlyLine   string // 封面:转换时联网生成 orly 色卡
	CoverNoneLine   string // 封面:不使用
	CoverAutoLine   string // 封面:同目录 cover.png
	PickCoverTitle  string // 选择封面图片
	ImageFilter     string // 图片(文件对话框的过滤器名)
	PickCoverFailed string // 打开封面图片选择框失败:
	PickCSSTitle    string // 选择 CSS 文件
	PickCSSFailed   string // 打开 CSS 文件选择框失败:

	// ---- 规则表单(view_chapters.go) ----
	RulesCard         string // 正则规则
	MatchLabel        string // 章节标题正则 -match
	VolMatchLabel     string // 卷标题正则 -vol-match
	ExcludeLabel      string // 排除正则 -exclude(匹配上的行不算章节)
	UnknownLabel      string // 无标题章节的名字 -unknown
	ChapterLayoutCard string // 章节排版与附加
	SeparateLabel     string // 章节序号与标题分开排版 -separate
	SeparateCheck     string // 把「第一章」这类序号单独成段
	TipsLabel         string // 附加章节 -tips
	TipsCheck         string // 在书的首尾加入「制作说明」章节(命令行默认加)
	ParseTry          string // 试解析(卡片标题与按钮)
	Parsing           string // 解析中…
	ParseNever        string // 还没试过
	ChapterListLabel  string // 章节列表
	ChapterListEmpty  string // 点「试解析」后,这里列出识别到的章节标题。
	UntitledTitle     string // (无标题)(章节列表里的占位)

	// ---- 默认设置页与抽屉(view_defaults.go) ----
	DefaultsHint string // 这里改的是新书继承的默认值；某一本要单独不同，在队列那一行点「规则与排版」。
	Close        string // 关闭
	DrawerHint   string // 只影响这一本；新书继承「默认设置」页里的值。
	TabLayout    string // 排版(抽屉页签)

	// ---- 界面语言卡(view_defaults.go 新增) ----
	UILangCard       string // 界面语言
	UILangFollow     string // 跟随系统
	UILangSaveFailed string // 界面语言没能保存:

	// ---- 命令行与日志页(view_console.go) ----
	CLIPreviewTitle string // 等价 kaf-cli 命令
	CopyCommand     string // 复制命令
	CLIPreviewHint  string // 命令行按当前设置生成,可以贴进终端里跑。
	CopyFailed      string // 复制命令失败:
	CopyDone        string // 命令已复制,贴进终端就能跑
	RunLog          string // 运行日志
	ClearLog        string // 清空日志

	// ---- 入队与转换流程(state.go / convert.go / redetect.go / prefs.go / chapters.go) ----
	StopFirst              string // 正在转换,先点「停止」再加入文件。
	NoFilesPicked          string // 没选中文件。
	SummaryNothing         string // 没收到文件:把 .txt 拖进窗口,或用「选择 TXT 文件」。
	SummaryAddedFmt        string // 加入 %d 本。
	SummaryAddedSkippedFmt string // 加入 %d 本,跳过 %d 个(不是 txt / 不存在 / 已在队列)。
	SummaryNoneFmt         string // %d 个都没加入:不是 txt、已经在了,或者文件不存在。
	RememberFailed         string // 没能记住设置:
	RedetectNothing        string // 未能从内容识别出书名或作者,保持原值
	Canceled               string // 已取消
	FileGone               string // 文件已经不在了
	ParseFileGone          string // 这个 txt 读不到了,可能已被移走或改名
	ParseFailed            string // 解析失败:
	ParseNoMatch           string // 一章都没匹配上,把正则放宽一点
	ParseChaptersFmt       string // %d 章

	// ---- 完成提示与通知(finish.go / tray.go) ----
	OpenFolder           string // 打开所在文件夹
	FinishToastTitleFmt  string // 转换完成:成功 %d 本(半角冒号,窗口内 toast)
	FinishToastFailedFmt string // 失败 %d 本,原因见「CLI 与日志」
	FinishToastOutFmt    string // 输出目录:%s
	FinishNoteTitleFmt   string // 转换完成：成功 %d 本(全角冒号,系统通知)
	FinishNoteFailedFmt  string // 失败 %d 本，原因见「CLI 与日志」
	FinishNoteOutFmt     string // 输出目录：%s
	OpenDirFailFmt       string // 打不开 %s:%s(toast 按钮)
	OpenDirFailNoteFmt   string // 打不开 %s：%s(通知按钮)
	NotifyFailedFmt      string // 系统通知没发出去：%s

	// ---- 托盘菜单(tray.go) ----
	TrayShow string // 显示主窗口
	TrayQuit string // 退出

	// ---- 下拉选项的展示名(settings 存的值是持久化键,展示时才翻译) ----
	OptEncAuto    string // 自动
	OptLangZh     string // 简体中文
	OptLangZhTW   string // 繁體中文
	OptCoverAuto  string // 同目录 cover.png
	OptCoverOrly  string // orly 色卡(联网)
	OptCoverNone  string // 不使用封面
	OptOrlyRandom string // 随机
}

// Chinese 返回简体中文文案表。zh 逐字照抄抽取前的界面原文。
func Chinese() Text {
	return Text{
		// 左侧导航与底栏
		NavQueue:       "转换队列",
		NavDefaults:    "默认设置",
		NavConsole:     "CLI 与日志",
		DropEntry:      "添加 / 拖入 TXT",
		AutoDetectHint: "自动识别编码与书名",
		InProcessHint:  "转换在本进程内由 kaf-cli 完成",
		Stop:           "停止",
		StartConvert:   "开始转换",

		// 队列列表页
		QueueTitle:      "待处理文件列表",
		ClearAll:        "清空",
		AddTxt:          "添加 TXT",
		Remove:          "移除",
		DropHintEmpty:   "把 .txt 拖进来,或点上面的「添加 TXT」",
		DropHintMore:    "拖到这里继续添加",
		EmptyQueueText:  "队列为空。书名作者优先从正文识别,识别不到用文件名,都可以改。",
		ReorderHint:     "拖动行可以调整转换顺序。",
		QueueCountFmt:   "队列 %d 本,就绪 %d 本",
		RulesBtn:        "规则",
		RemoveOne:       "移除这本",
		DetailEmpty:     "选中一本书后在这里改书名、作者与输出目录。",
		Title:           "书名",
		Author:          "作者",
		Redetect:        "从内容重新识别",
		OutDir:          "输出目录",
		OutUnset:        "(未识别)",
		Choose:          "选择",
		LangField:       "语种",
		EncField:        "文本编码",
		FormatField:     "输出格式",
		StatusPrefix:    "状态:",
		PickTxtTitle:    "选择 TXT 文件",
		TxtFilter:       "TXT 小说",
		PickFilesFailed: "打开文件选择框失败:",
		PickOutTitle:    "选择输出目录",
		PickOutFailed:   "打开输出目录选择框失败:",

		// 状态词
		StWait:         "待处理",
		StReady:        "就绪",
		StBad:          "无法识别",
		StRunning:      "转换中",
		StDone:         "已完成",
		StFailed:       "失败",
		StWaiting:      "等待入队",
		StPreparing:    "正在准备…",
		SummaryLineFmt: "完成 %d 本,失败 %d 本",

		// 排版表单
		CoverCard:       "封面图",
		CoverMode:       "封面模式 -cover",
		PickImage:       "选本地图片",
		UseDefault:      "改用默认",
		ImagePicked:     "已选:",
		NoLocalImage:    "没用本地图片",
		OrlyColor:       "orly 主题色 -cover-orly-color(1-16 或 #hex,留空随机)",
		OrlyIdx:         "orly 图案 -cover-orly-idx",
		LayoutCard:      "段落排版",
		AlignLabel:      "标题对齐 -align",
		IndentLabel:     "段落缩进字数 -indent",
		BottomLabel:     "段落间距 -bottom(可写 em、px)",
		LineHeightText:  "行高 -line-height(留空用 1.5rem)",
		TitleSizeText:   "标题字号 -title-size(单位 rem,留空用 1.8)",
		CSSCard:         "自定义样式表",
		PickCSS:         "选 CSS 文件",
		ClearCSS:        "清除",
		CSSBuiltin:      "只用内置样式",
		CSSNote:         "样式文件会被原样追加到默认样式之后,优先级高于命令行里的 -custom-css。",
		CoverLocalLine:  "封面:本地图片",
		CoverOrlyLine:   "封面:转换时联网生成 orly 色卡",
		CoverNoneLine:   "封面:不使用",
		CoverAutoLine:   "封面:同目录 cover.png",
		PickCoverTitle:  "选择封面图片",
		ImageFilter:     "图片",
		PickCoverFailed: "打开封面图片选择框失败:",
		PickCSSTitle:    "选择 CSS 文件",
		PickCSSFailed:   "打开 CSS 文件选择框失败:",

		// 规则表单
		RulesCard:         "正则规则",
		MatchLabel:        "章节标题正则 -match",
		VolMatchLabel:     "卷标题正则 -vol-match",
		ExcludeLabel:      "排除正则 -exclude(匹配上的行不算章节)",
		UnknownLabel:      "无标题章节的名字 -unknown",
		ChapterLayoutCard: "章节排版与附加",
		SeparateLabel:     "章节序号与标题分开排版 -separate",
		SeparateCheck:     "把「第一章」这类序号单独成段",
		TipsLabel:         "附加章节 -tips",
		TipsCheck:         "在书的首尾加入「制作说明」章节(命令行默认加)",
		ParseTry:          "试解析",
		Parsing:           "解析中…",
		ParseNever:        "还没试过",
		ChapterListLabel:  "章节列表",
		ChapterListEmpty:  "点「试解析」后,这里列出识别到的章节标题。",
		UntitledTitle:     "(无标题)",

		// 默认设置页与抽屉
		DefaultsHint: "这里改的是新书继承的默认值；某一本要单独不同，在队列那一行点「规则与排版」。",
		Close:        "关闭",
		DrawerHint:   "只影响这一本；新书继承「默认设置」页里的值。",
		TabLayout:    "排版",

		// 界面语言卡
		UILangCard:       "界面语言",
		UILangFollow:     "跟随系统",
		UILangSaveFailed: "界面语言没能保存:",

		// 命令行与日志页
		CLIPreviewTitle: "等价 kaf-cli 命令",
		CopyCommand:     "复制命令",
		CLIPreviewHint:  "命令行按当前设置生成,可以贴进终端里跑。",
		CopyFailed:      "复制命令失败:",
		CopyDone:        "命令已复制,贴进终端就能跑",
		RunLog:          "运行日志",
		ClearLog:        "清空日志",

		// 入队与转换流程
		StopFirst:              "正在转换,先点「停止」再加入文件。",
		NoFilesPicked:          "没选中文件。",
		SummaryNothing:         "没收到文件:把 .txt 拖进窗口,或用「选择 TXT 文件」。",
		SummaryAddedFmt:        "加入 %d 本。",
		SummaryAddedSkippedFmt: "加入 %d 本,跳过 %d 个(不是 txt / 不存在 / 已在队列)。",
		SummaryNoneFmt:         "%d 个都没加入:不是 txt、已经在了,或者文件不存在。",
		RememberFailed:         "没能记住设置:",
		RedetectNothing:        "未能从内容识别出书名或作者,保持原值",
		Canceled:               "已取消",
		FileGone:               "文件已经不在了",
		ParseFileGone:          "这个 txt 读不到了,可能已被移走或改名",
		ParseFailed:            "解析失败:",
		ParseNoMatch:           "一章都没匹配上,把正则放宽一点",
		ParseChaptersFmt:       "%d 章",

		// 完成提示与通知
		OpenFolder:           "打开所在文件夹",
		FinishToastTitleFmt:  "转换完成:成功 %d 本",
		FinishToastFailedFmt: "失败 %d 本,原因见「CLI 与日志」",
		FinishToastOutFmt:    "输出目录:%s",
		FinishNoteTitleFmt:   "转换完成：成功 %d 本",
		FinishNoteFailedFmt:  "失败 %d 本，原因见「CLI 与日志」",
		FinishNoteOutFmt:     "输出目录：%s",
		OpenDirFailFmt:       "打不开 %s:%s",
		OpenDirFailNoteFmt:   "打不开 %s：%s",
		NotifyFailedFmt:      "系统通知没发出去：%s",

		// 托盘菜单
		TrayShow: "显示主窗口",
		TrayQuit: "退出",

		// 下拉选项展示名
		OptEncAuto:    "自动",
		OptLangZh:     "简体中文",
		OptLangZhTW:   "繁體中文",
		OptCoverAuto:  "同目录 cover.png",
		OptCoverOrly:  "orly 色卡(联网)",
		OptCoverNone:  "不使用封面",
		OptOrlyRandom: "随机",
	}
}

// English 返回英文文案表。措辞按地道软件 UI 英文写,owner 逐条审,
// 出处对照见 docs/plans/2026-12-16-gui-i18n-catalog.md。
func English() Text {
	return Text{
		// 左侧导航与底栏
		NavQueue:       "Convert Queue",
		NavDefaults:    "Defaults",
		NavConsole:     "CLI & Log",
		DropEntry:      "Add / Drop TXT Files",
		AutoDetectHint: "Encoding and title detected automatically",
		InProcessHint:  "Conversion runs in-process through kaf-cli",
		Stop:           "Stop",
		StartConvert:   "Start Conversion",

		// 队列列表页
		QueueTitle:      "Pending Files",
		ClearAll:        "Clear",
		AddTxt:          "Add TXT",
		Remove:          "Remove",
		DropHintEmpty:   "Drop .txt files here, or click Add TXT above.",
		DropHintMore:    "Drop more files here",
		EmptyQueueText:  "The queue is empty. Titles and authors are read from the content first, falling back to the file name — all editable.",
		ReorderHint:     "Drag rows to change the conversion order.",
		QueueCountFmt:   "Queue: %d books, %d ready",
		RulesBtn:        "Rules",
		RemoveOne:       "Remove this book",
		DetailEmpty:     "Select a book to edit its title, author, and output directory.",
		Title:           "Title",
		Author:          "Author",
		Redetect:        "Detect From Content",
		OutDir:          "Output Directory",
		OutUnset:        "(not detected)",
		Choose:          "Choose",
		LangField:       "Language",
		EncField:        "Text Encoding",
		FormatField:     "Output Format",
		StatusPrefix:    "Status: ",
		PickTxtTitle:    "Select TXT Files",
		TxtFilter:       "TXT Novels",
		PickFilesFailed: "Failed to open the file picker: ",
		PickOutTitle:    "Choose Output Directory",
		PickOutFailed:   "Failed to open the directory picker: ",

		// 状态词
		StWait:         "Pending",
		StReady:        "Ready",
		StBad:          "Unrecognized",
		StRunning:      "Converting",
		StDone:         "Done",
		StFailed:       "Failed",
		StWaiting:      "Waiting to enqueue",
		StPreparing:    "Preparing…",
		SummaryLineFmt: "Finished: %d succeeded, %d failed",

		// 排版表单
		CoverCard:       "Cover",
		CoverMode:       "Cover Mode -cover",
		PickImage:       "Pick Local Image",
		UseDefault:      "Use Default",
		ImagePicked:     "Selected: ",
		NoLocalImage:    "No local image",
		OrlyColor:       "orly Theme Color -cover-orly-color (1-16 or #hex; blank = random)",
		OrlyIdx:         "orly Pattern -cover-orly-idx",
		LayoutCard:      "Paragraph Layout",
		AlignLabel:      "Heading Alignment -align",
		IndentLabel:     "Paragraph Indent (characters) -indent",
		BottomLabel:     "Paragraph Spacing -bottom (em or px)",
		LineHeightText:  "Line Height -line-height (default 1.5rem)",
		TitleSizeText:   "Heading Size -title-size (in rem; default 1.8)",
		CSSCard:         "Custom Stylesheet",
		PickCSS:         "Pick CSS File",
		ClearCSS:        "Clear",
		CSSBuiltin:      "Built-in styles only",
		CSSNote:         "The stylesheet is appended verbatim after the default styles and takes priority over -custom-css on the command line.",
		CoverLocalLine:  "Cover: local image",
		CoverOrlyLine:   "Cover: orly color card generated online while converting",
		CoverNoneLine:   "Cover: none",
		CoverAutoLine:   "Cover: cover.png in the same directory",
		PickCoverTitle:  "Select Cover Image",
		ImageFilter:     "Images",
		PickCoverFailed: "Failed to open the cover image picker: ",
		PickCSSTitle:    "Select CSS File",
		PickCSSFailed:   "Failed to open the CSS file picker: ",

		// 规则表单
		RulesCard:         "Regex Rules",
		MatchLabel:        "Chapter Title Regex -match",
		VolMatchLabel:     "Volume Title Regex -vol-match",
		ExcludeLabel:      "Exclude Regex -exclude (matching lines do not count as chapters)",
		UnknownLabel:      "Name for Untitled Chapters -unknown",
		ChapterLayoutCard: "Chapter Layout & Extras",
		SeparateLabel:     "Keep Chapter Numbers Separate -separate",
		SeparateCheck:     "Put ordinals like 第一章 on their own paragraph",
		TipsLabel:         "Extra Chapters -tips",
		TipsCheck:         "Add a Colophon chapter at the start and end of the book (on by default on the CLI)",
		ParseTry:          "Try Parse",
		Parsing:           "Parsing…",
		ParseNever:        "Not tried yet",
		ChapterListLabel:  "Chapter List",
		ChapterListEmpty:  "Run Try Parse to list the detected chapter titles here.",
		UntitledTitle:     "(Untitled)",

		// 默认设置页与抽屉
		DefaultsHint: "These are the defaults new books inherit; to change one book only, click Rules on its queue row.",
		Close:        "Close",
		DrawerHint:   "Affects this book only; new books inherit the values from the Defaults page.",
		TabLayout:    "Layout",

		// 界面语言卡
		UILangCard:       "Interface Language",
		UILangFollow:     "Follow System",
		UILangSaveFailed: "Failed to save the interface language: ",

		// 命令行与日志页
		CLIPreviewTitle: "Equivalent kaf-cli Command",
		CopyCommand:     "Copy Command",
		CLIPreviewHint:  "The command reflects your current settings — paste it into a terminal to run.",
		CopyFailed:      "Failed to copy the command: ",
		CopyDone:        "Command copied — paste it into a terminal to run",
		RunLog:          "Run Log",
		ClearLog:        "Clear Log",

		// 入队与转换流程
		StopFirst:              "Conversion is running — click Stop before adding more files.",
		NoFilesPicked:          "No file selected.",
		SummaryNothing:         "Nothing added: drop .txt files into the window, or use Select TXT Files.",
		SummaryAddedFmt:        "Added %d book(s).",
		SummaryAddedSkippedFmt: "Added %d; skipped %d (not txt / missing / already in queue).",
		SummaryNoneFmt:         "None of the %d files were added: not txt, already in queue, or missing.",
		RememberFailed:         "Failed to save settings: ",
		RedetectNothing:        "Could not detect a title or author from the content; values kept",
		Canceled:               "Canceled",
		FileGone:               "The file is gone",
		ParseFileGone:          "This txt can no longer be read — it may have been moved or renamed",
		ParseFailed:            "Parse failed: ",
		ParseNoMatch:           "No chapters matched — try loosening the regex",
		ParseChaptersFmt:       "%d chapters",

		// 完成提示与通知
		OpenFolder:           "Open Folder",
		FinishToastTitleFmt:  "Conversion finished: %d book(s) succeeded",
		FinishToastFailedFmt: "%d book(s) failed — see the CLI & Log page",
		FinishToastOutFmt:    "Output directory: %s",
		FinishNoteTitleFmt:   "Conversion finished: %d book(s) succeeded",
		FinishNoteFailedFmt:  "%d book(s) failed — see the CLI & Log page",
		FinishNoteOutFmt:     "Output directory: %s",
		OpenDirFailFmt:       "Cannot open %s: %s",
		OpenDirFailNoteFmt:   "Cannot open %s: %s",
		NotifyFailedFmt:      "The system notification could not be delivered: %s",

		// 托盘菜单
		TrayShow: "Show Window",
		TrayQuit: "Quit",

		// 下拉选项展示名
		OptEncAuto:    "Auto",
		OptLangZh:     "Simplified Chinese",
		OptLangZhTW:   "Traditional Chinese",
		OptCoverAuto:  "cover.png in the same folder",
		OptCoverOrly:  "orly color card (online)",
		OptCoverNone:  "No cover",
		OptOrlyRandom: "Random",
	}
}
