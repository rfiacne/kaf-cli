package main

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/ystyle/kaf-cli/gui/internal/settings"
)

// 队列条目的状态码。它们是内部标识(参与主题取色、测试断言与
// 状态比较),展示给人看时走 statusLabel(i18n.go)翻译成当前语言。
const (
	statusWait    = "待处理"
	statusReady   = "就绪"
	statusBad     = "无法识别"
	statusRunning = "转换中"
	statusDone    = "已完成"
	statusFailed  = "失败"
)

// 底栏状态信号存的是「状态码 + 数字」而不是拼好的句子(i18n 改造):
// 句子是展示物,存了句子切语言就换不动它。statusBar 可比,能进信号。
type statusBar struct {
	kind   int // barIdle / barSummary
	ok     int
	failed int
}

const (
	barIdle    = iota // 空闲:底栏显示「等待入队」
	barSummary        // 刚跑完一队:显示「完成 N 本,失败 M 本」
)

// queueItem 是队列里的一本书。可编辑的字段各用一个信号,
// 改一本不会惊动整张表;转换用的 Book 在开工那一刻才拼出来。
type queueItem struct {
	path string

	bookname *ui.Signal[string]
	author   *ui.Signal[string]
	out      *ui.Signal[string]
	lang     *ui.Signal[string]
	encoding *ui.Signal[string]
	epub     *ui.Signal[bool]
	azw3     *ui.Signal[bool]
	mobi     *ui.Signal[bool]
	status   *ui.Signal[string]
	notice   *ui.Signal[string]
	// progress 是这一本自己的进度(0..1),画在队列行的细进度条上。
	// kaf-cli 只写人话不报数字,所以它是阶段值:入队 0,开工起头,完成走满。
	progress *ui.Signal[float64]

	// 章节规则。留空表示沿用核心库的默认值,与命令行不传 -match 一致。
	match    *ui.Signal[string]
	volMatch *ui.Signal[string]
	exclude  *ui.Signal[string]
	unknown  *ui.Signal[string]
	separate *ui.Signal[bool]
	tips     *ui.Signal[bool]
	// 试解析的开关与结果。parsing 为 true 时不给再点,免得同一个 txt 解两遍。
	parsing     *ui.Signal[bool]
	parseResult *ui.Signal[string]
	parseList   *ui.Signal[string]
	// parseToken 是这一行最近一次试解析的编号,只在界面线程读写:后台回来的
	// 结果靠它对号,对不上说明这一行被删过又加了回来,已经是另一本书(见 finishParse)。
	parseToken  int
	parseCancel context.CancelFunc

	// 封面与排版。cover 与 coverFile 二者取一:选了本地图片就以图片为准。
	cover      *ui.Signal[string]
	coverFile  *ui.Signal[string]
	orlyColor  *ui.Signal[string]
	orlyIdx    *ui.Signal[string]
	align      *ui.Signal[string]
	indent     *ui.Signal[string]
	bottom     *ui.Signal[string]
	lineHeight *ui.Signal[string]
	titleSize  *ui.Signal[string]
	cssFile    *ui.Signal[string]
}

// App 持有界面状态。队列只在界面线程上改;耗活(解析、转换)在 P4/P6 里
// 交给 ui.NewAsync,结果由它送回主线程。
type app struct {
	page *ui.Signal[int]
	// status 是底栏状态(见 statusBar):存码不存句子,切语言即时重拼。
	status *ui.Signal[statusBar]
	// uiLang 是界面语言的存储值(auto|zh|en),由「默认设置」页的下拉驱动,
	// Effect 负责存盘并调 applyLangCode(见 view.go)。
	uiLang *ui.Signal[string]

	items []queueItem
	// rev 在队列增删或改序时加一,读它的界面才知道要重画。
	rev *ui.Signal[int]
	// sel 是选中项的 key,即 txt 的绝对路径。空串表示没有选中。
	sel *ui.Signal[string]
	// parseSeq 是试解析的发票号:点一次加一,只在界面线程动 (startParse)。
	parseSeq int
	// parseSem 限制同时进行的试解析数量;试解析会完整读一遍 txt,不能无限并发。
	parseSem chan struct{}

	// running 与 cancel 管「开始转换」那一个后台任务。用信号而不是 atomic.Bool:
	// 底栏两个按钮的 Disabled 要跟着它变,普通原子量 MyGo 跟踪不到。
	// 信号本身不带锁,只能在主线程读写;后台线程要动它得走下面的 post。
	running *ui.Signal[bool]
	cancel  context.CancelFunc
	// progress 是 kaf-cli 最近写的一行进度。kaf-cli 只写人话不报数字,
	// 所以百分比与「第几本」由界面自己数。
	progress *ui.Signal[string]
	percent  *ui.Signal[float64]
	done     *ui.Signal[int]
	total    *ui.Signal[int]
	// console 是日志面板。写它的有两个线程:转换那边的 kafcli 与界面自己
	// (noticeLog、清空按钮),所以 Ring 内部上锁,改信号那一步再交回主线程。
	console *Ring
	// cliText 跟着选中项重算命令行预览。
	cliText *ui.Memo[string]
	// post 把一次改动交回主线程,由 view 打开时抓住 (ui.Context.Post)。
	// 没开窗口的地方(单元测试)是 nil,改动就地执行。
	// 转换线程会透过 onUI 读它,界面线程搭页面时写它,所以读写都过 postMu。
	postMu sync.RWMutex
	post   func(func())
	// ctx 是开窗时那个界面上下文,弹提示要用它 (ui.Context.Toast)。写它的只有
	// 界面线程,读它的却可能是后台投递回来的闭包,所以它和 post 同进一把锁,
	// 取的时候一律走 toastCtx。
	ctx *ui.Context
	// store 读写「新书默认用什么」那份设置 (见 prefs.go)。nil 表示不持久化,
	// 单元测试都走这条路,免得往用户的 %AppData% 里写东西。
	store prefStore

	// win / hwnd / tray 是窗口与托盘(见 tray.go)。win 与 hwnd 在 WhenReady 里
	// 填上,托盘建失败时 tray 为 nil,应用照常能用。
	// hwnd 是 Windows 的窗口句柄(MyGo beta.11 的 Window.NativeHandle),
	// 通知点击要把窗口提到前台时用。
	win  *mygo.Window
	hwnd uintptr
	tray *mygo.Tray

	// defaults 是「新书继承的那套默认值」,只给「默认设置」页与入队用。
	// 它是一个没有路径的 queueItem:信号、表单、prefs 序列化全部复用单本那套,
	// 只是不参与队列、不参与转换。之前默认值散在两处（核心库默认表 +
	// 上一次编辑值），这一条把它们收成一。
	defaults *queueItem
	// defaultsLoaded 保证盘上的默认值只灌一次(见 ensureDefaults)。
	defaultsLoaded bool
	// editOpen / editFor 管「这本的规则与排版」弹窗:行上的按钮把要改的那本
	// 放进 editFor,再把 editOpen 置 true。
	editOpen *ui.Signal[bool]
	editFor  *queueItem
	// editTab 是抽屉里的页签:0 规则、1 排版。一次只渲染一半表单,滚动更轻。
	editTab *ui.Signal[int]
}

func newApp() *app {
	a := &app{
		page:     ui.NewSignal(0),
		status:   ui.NewSignal(statusBar{}),
		uiLang:   ui.NewSignal("auto"),
		running:  ui.NewSignal(false),
		rev:      ui.NewSignal(0),
		sel:      ui.NewSignal(""),
		progress: ui.NewSignal(""),
		percent:  ui.NewSignal[float64](0),
		done:     ui.NewSignal(0),
		total:    ui.NewSignal(0),
		editOpen: ui.NewSignal(false),
		editTab:  ui.NewSignal(0),
		parseSem: make(chan struct{}, parseConcurrency),
	}
	// 日志环在开工前就好:转换期间后台线程要读这个字段,界面同时在搭页面,
	// 等到打开那一页才建就等于两个人抢一个字段。
	// onUI 接的是 a.onUI 本身 (不是 a.post):post 要等界面搭起来才有着落,
	// 而 a.onUI 每次调用时才去读它。
	a.console = NewRing()
	a.console.onUI = a.onUI
	// 默认值容器先建出来:「默认设置」页和每次入队都要读它。
	// 盘上的设置等到真的要用了再读(ensureDefaults):main.go 与单测都是
	// 先 newApp() 再给 a.store 赋值,构造时就读会读了个空。
	a.defaults = newDefaultItem()
	return a
}

// ensureDefaults 把盘上记住的默认值灌进 a.defaults,只做一次。
//
// 为什么不在 newApp 里读:调用方都是先建 app 再给 store 赋值(main.go 与
// 单测都这样),构造时读只会读到空,然后「第一次入队前用户改的默认」会被
// 后一次读盘盖掉。这里按「第一次用到」的时机读,谁先来都只读一次。
func (a *app) ensureDefaults() {
	if a.defaultsLoaded || a.defaults == nil {
		return
	}
	a.defaultsLoaded = true
	if saved, ok := a.rememberedPrefs(); ok {
		a.defaults.applyPrefs(saved)
	}
}

// newDefaultItem 建「默认设置」页那份容器。与 newItem 共用同一个构造
// (newQueueItem),只是没有路径、不探测文件:默认值的底子就来自核心库的
// 默认参数(SetDefault),这是「用户没改过时实际会用什什么样的」唯一出处。
func newDefaultItem() *queueItem {
	it := newQueueItem("")
	return &it
}

// newQueueItem 是队列条目和「默认设置」容器共用的构造:信号、格式、排版
// 初值都在这一处。path 为空串就是那份默认值容器(见 newDefaultItem)。
// 初值本身(含命令行默认值那一遍回填)由 settings.InitialValues 算,
// 这里只负责把值灌进信号。
func newQueueItem(path string) queueItem {
	v := settings.InitialValues(path)
	it := queueItem{
		path:     path,
		bookname: ui.NewSignal(v.Bookname),
		author:   ui.NewSignal(v.Author),
		out:      ui.NewSignal(v.Out),
		lang:     ui.NewSignal(v.Lang),
		encoding: ui.NewSignal(v.Encoding),
		epub:     ui.NewSignal(v.Epub),
		azw3:     ui.NewSignal(v.Azw3),
		mobi:     ui.NewSignal(v.Mobi),
		status:   ui.NewSignal(statusWait),
		notice:   ui.NewSignal(""),
		progress: ui.NewSignal[float64](0),

		match:       ui.NewSignal(v.Match),
		volMatch:    ui.NewSignal(v.VolMatch),
		exclude:     ui.NewSignal(v.Exclude),
		unknown:     ui.NewSignal(v.Unknown),
		separate:    ui.NewSignal(v.Separate),
		tips:        ui.NewSignal(v.Tips),
		parsing:     ui.NewSignal(false),
		parseResult: ui.NewSignal(""),
		parseList:   ui.NewSignal(""),

		cover:      ui.NewSignal(v.Cover),
		coverFile:  ui.NewSignal(v.CoverFile),
		orlyColor:  ui.NewSignal(v.OrlyColor),
		orlyIdx:    ui.NewSignal(v.OrlyIdx),
		align:      ui.NewSignal(v.Align),
		indent:     ui.NewSignal(v.Indent),
		bottom:     ui.NewSignal(v.Bottom),
		lineHeight: ui.NewSignal(v.LineHeight),
		titleSize:  ui.NewSignal(v.TitleSize),
		cssFile:    ui.NewSignal(v.CSSFile),
	}
	return it
}

// values 把这一项可编辑的设置读成纯值(只读信号,不做换算)。
// 拼 Book、抄 prefs、盖记住的设置都交给 settings 包里的纯函数,
// 所以换算逻辑能在 gui/internal/settings 里单测。
func (it *queueItem) values() settings.Values {
	return settings.Values{
		Bookname:   it.bookname.Get(),
		Author:     it.author.Get(),
		Out:        it.out.Get(),
		Lang:       it.lang.Get(),
		Encoding:   it.encoding.Get(),
		Epub:       it.epub.Get(),
		Azw3:       it.azw3.Get(),
		Mobi:       it.mobi.Get(),
		Match:      it.match.Get(),
		VolMatch:   it.volMatch.Get(),
		Exclude:    it.exclude.Get(),
		Unknown:    it.unknown.Get(),
		Separate:   it.separate.Get(),
		Tips:       it.tips.Get(),
		Cover:      it.cover.Get(),
		CoverFile:  it.coverFile.Get(),
		OrlyColor:  it.orlyColor.Get(),
		OrlyIdx:    it.orlyIdx.Get(),
		Align:      it.align.Get(),
		Indent:     it.indent.Get(),
		Bottom:     it.bottom.Get(),
		LineHeight: it.lineHeight.Get(),
		TitleSize:  it.titleSize.Get(),
		CSSFile:    it.cssFile.Get(),
	}
}

// applyPrefs 把记住的设置盖到这一项上。换算在 settings.ApplyPrefs 里做
// (空串跳过、布尔直覆盖,规则见那边注释),这里只把能变的字段写回信号。
// 没被 prefs 管的字段(书名、作者、本地封面、CSS)不碰。
func (it *queueItem) applyPrefs(p settings.Prefs) {
	v := settings.ApplyPrefs(it.values(), p)
	it.out.Set(v.Out)
	it.lang.Set(v.Lang)
	it.encoding.Set(v.Encoding)
	it.match.Set(v.Match)
	it.volMatch.Set(v.VolMatch)
	it.exclude.Set(v.Exclude)
	it.unknown.Set(v.Unknown)
	it.cover.Set(v.Cover)
	it.orlyColor.Set(v.OrlyColor)
	it.orlyIdx.Set(v.OrlyIdx)
	it.align.Set(v.Align)
	it.indent.Set(v.Indent)
	it.bottom.Set(v.Bottom)
	it.lineHeight.Set(v.LineHeight)
	it.titleSize.Set(v.TitleSize)

	it.epub.Set(v.Epub)
	it.azw3.Set(v.Azw3)
	it.mobi.Set(v.Mobi)
	it.separate.Set(v.Separate)
	it.tips.Set(v.Tips)
}

// newItem 建一个队列条目并立刻识别书名与作者。这里只走轻量 DetectBookMeta,
// 完整的编码、正则与封面校验留到真正转换时由核心库 Check 做。
//
// 记住过的设置在这一步盖上来,所以新书默认沿用上一本的排版与格式。
func (a *app) newItem(path string) queueItem {
	it := newQueueItem(path)
	info := probeBook(path)
	// 图形界面不能假设工作目录:记住 txt 所在目录的绝对路径,转换时再与书名
	// 拼在一起(outPath)。校验没过也先给个目录,用户才能在这儿改。
	it.out.Set(filepath.Dir(path))
	it.status.Set(statusReady)
	it.bookname.Set(info.Bookname)
	it.author.Set(info.Author)
	// 新书继承「默认设置」页那份模板。之前这里读的是「上次编辑过的值」，
	// 与没选中时那张「默认规则」表（核心库默认）不是一回事——两处默认并存
	// 才逼出「改配置得先选一本书」的别扭。现在只有一份默认，见 a.defaults。
	a.ensureDefaults()
	it.applyPrefs(a.defaults.values().Prefs())
	return it
}

// addPaths 把文件加入队列:非 txt、不存在的、已在队列里的都跳过。
// 返回「看了几个 / 真加入几个 / 为什么没加入」,拖整个文件夹时路径一大把,
// 所以逐条筛,并且一定要能说清筛掉了什么。
func (a *app) addPaths(_ context.Context, paths []string) (added int, summary string) {
	// 转换期间锁住队列:runQueue 一路拿着各项的地址,这时候 append 会让切片
	// 换底,那些地址就指向了旧数组,状态写回去谁也看不见。
	if a.running.Get() {
		return 0, T().StopFirst
	}
	// 先把当前选中项的设置记下来,下面新建的条目才沿用得到它。放在 append 之前:
	// 这时候 selected() 指的还是原来那本书。
	a.rememberPrefs()
	var fresh []queueItem
	considered, skipped := 0, 0
	// 去重要连这一批内部一起看:一次性拖进来的路径里可能自带重复。
	seen := make(map[string]bool, len(a.items)+len(paths))
	for i := range a.items {
		seen[a.items[i].path] = true
	}
	for _, p := range paths {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		considered++
		if !strings.EqualFold(filepath.Ext(p), ".txt") || !settings.FileExists(p) {
			skipped++
			continue
		}
		p = settings.AbsPath(p)
		if seen[p] {
			skipped++
			continue
		}
		seen[p] = true
		fresh = append(fresh, a.newItem(p))
	}
	if len(fresh) > 0 {
		a.items = append(a.items, fresh...)
		if a.sel.Get() == "" {
			a.sel.Set(fresh[0].path)
		}
		a.touch()
	}
	return len(fresh), addSummary(considered, len(fresh), skipped)
}

// enqueue 是按钮和拖拽的入口:加入队列并把结果写进日志。
// 界面只调它,别自己看个数——早先「点了没反应」就是因为没人把结果说给人听。
func (a *app) enqueue(paths []string) {
	_, summary := a.addPaths(context.Background(), paths)
	a.noticeLog(summary)
}

// enqueuePicked 同上,只是「文件对话框里按取消」要说的是另一句人话。
func (a *app) enqueuePicked(paths []string) {
	if len(paths) == 0 {
		a.noticeLog(T().NoFilesPicked)
		return
	}
	a.enqueue(paths)
}

// addSummary 把一次加入翻成一句日志。跑在界面线程,文案表读当前语言。
func addSummary(considered, added, skipped int) string {
	t := T()
	switch {
	case considered == 0:
		return t.SummaryNothing
	case added > 0 && skipped == 0:
		return fmt.Sprintf(t.SummaryAddedFmt, added)
	case added > 0:
		return fmt.Sprintf(t.SummaryAddedSkippedFmt, added, skipped)
	default:
		return fmt.Sprintf(t.SummaryNoneFmt, considered)
	}
}

// find 返回路径在队列里的下标,没有则 -1。
func (a *app) find(path string) int {
	// 用下标不用 range 取值:queueItem 里带着一整个 kafcli.Book,复制一份不小。
	for i := range a.items {
		if a.items[i].path == path {
			return i
		}
	}
	return -1
}

// removeAt 删掉第 i 项,并把选中挪到邻居,免得右侧表单凭空变空。
func (a *app) removeAt(i int) {
	if a.running.Get() || i < 0 || i >= len(a.items) {
		return
	}
	a.cancelParse(&a.items[i])
	was := a.items[i].path
	a.items = append(a.items[:i], a.items[i+1:]...)
	switch {
	case len(a.items) == 0:
		a.sel.Set("")
	case a.sel.Get() == was:
		if i >= len(a.items) {
			i = len(a.items) - 1
		}
		a.sel.Set(a.items[i].path)
	}
	a.touch()
}

// removeSelected 删掉选中项。
func (a *app) removeSelected() {
	if i := a.find(a.sel.Get()); i >= 0 {
		a.removeAt(i)
	}
}

// clear 清空队列。转换在跑时拦住:进度就显示在队列行里,清了人就找不到北。
func (a *app) clear() {
	if a.running.Get() || len(a.items) == 0 {
		return
	}
	for i := range a.items {
		a.cancelParse(&a.items[i])
	}
	a.items = nil
	a.sel.Set("")
	a.touch()
}

// cancelParse 停掉某一本还在跑的试解析。只在界面线程调用。
func (a *app) cancelParse(it *queueItem) {
	if it.parseCancel != nil {
		it.parseCancel()
		it.parseCancel = nil
	}
}

// reorder 按 ui.List 的 Reorder 回调改顺序:to 是「排到谁前面」的下标,
// 等于总数时排到最后——这正是 ui.MoveItems 的语义,不用自己重拼。
// 选中按路径记,顺序变了它自然跟着书走。
func (a *app) reorder(rows []int, to int) {
	// 转换期间不能改序:runQueue 按位置拿着正在转的那一项,换了位它就指错了人。
	if len(rows) == 0 || len(a.items) == 0 || a.running.Get() {
		return
	}
	a.items = ui.MoveItems(a.items, rows, to)
	a.touch()
}

// selected 返回选中项,没有则 nil。
// itemAt 按 txt 路径取队列里那一项的真指针（行渲染拿到的是副本）。
func (a *app) itemAt(path string) *queueItem {
	if i := a.find(path); i >= 0 {
		return &a.items[i]
	}
	return nil
}

func (a *app) selected() *queueItem {
	if i := a.find(a.sel.Get()); i >= 0 {
		return &a.items[i]
	}
	return nil
}

// count 返回队列长度。读 rev 是必需的:a.items 是普通切片,不读它 MyGo 就
// 不知道什么时候该重画,队列会一直停在启动那一刻的样子。
func (a *app) count() int {
	a.rev.Get()
	return len(a.items)
}

// itemsValue 给 ui.List 用。读 rev 是故意的:队列增删或改序后,
// 列表才知道要重画。
func (a *app) itemsValue() []queueItem {
	a.rev.Get()
	return a.items
}

// ready 返回状态为「就绪」的条数,开始转换的按钮按它决定能不能点。
// 同 count:先读 rev,不然新增的书永远不算进来。
func (a *app) ready() int {
	a.rev.Get()
	n := 0
	for i := range a.items {
		if a.items[i].status.Get() == statusReady {
			n++
		}
	}
	return n
}

// touch 让读队列的界面重画。
func (a *app) touch() {
	a.rev.Update(func(n int) int { return n + 1 })
}

// onUI 把一次状态改动交回主线程。转换在后台线程跑,而 MyGo 的信号不带锁:
// 后台直接 Set 就是数据竞争(-race 报过),必须走 ui.Context.Post。
// 没开窗口时(post 为 nil)就地执行,单元测试走这条路。
func (a *app) onUI(fn func()) {
	a.postMu.RLock()
	post := a.post
	a.postMu.RUnlock()
	if post == nil {
		fn()
		return
	}
	post(fn)
}

// setPost 记住往哪个窗口投递改动、用哪个上下文弹提示,由界面线程在搭页面时调。
func (a *app) setPost(post func(func()), ctx *ui.Context) {
	a.postMu.Lock()
	a.post = post
	a.ctx = ctx
	a.postMu.Unlock()
}

// toastCtx 取那个界面上下文;没开窗返回 nil,调用方就不弹提示。
func (a *app) toastCtx() *ui.Context {
	a.postMu.RLock()
	defer a.postMu.RUnlock()
	return a.ctx
}

// rowStartProgress 是「转换中」一行的进度条起点:刚开工还没有细节,
// 给一点点长度让人看出这一本已经动起来了,而不是空着像卡死。
const rowStartProgress = 0.05

// markRunning / succeed / fail 改这一项的状态。它们只动信号,调用方负责
// 在主线程上调(转换那边统一走 app.onUI)。
func (it *queueItem) markRunning() {
	it.status.Set(statusRunning)
	it.notice.Set("")
	it.progress.Set(rowStartProgress)
}

func (it *queueItem) succeed() {
	it.status.Set(statusDone)
	it.notice.Set("")
	it.progress.Set(1)
}

// fail 把失败原因写在条目上,队列行与右侧表单都会显示它。
func (it *queueItem) fail(reason string) {
	it.status.Set(statusFailed)
	it.notice.Set(reason)
}

// statusText 是底栏那一行的话:在转就显示 kafcli 给的进度,否则把状态码
// 拼成当前语言的句子。进度文案来自 kaf-cli 输出(未国际化),保持原样。
func (a *app) statusText() string {
	if a.running.Get() {
		if text := a.progress.Get(); text != "" {
			return text
		}
		return T().StPreparing
	}
	st := a.status.Get()
	if st.kind == barSummary {
		return fmt.Sprintf(T().SummaryLineFmt, st.ok, st.failed)
	}
	return T().StWaiting
}

// readyToStart 决定「开始转换」能不能点:队列得有东西,而且没在转。
// 不能转的那几本会在开工时自己报原因,不在这儿提前猜。
func (a *app) readyToStart() bool {
	return !a.running.Get() && a.count() > 0
}
