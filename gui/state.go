package main

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
)

// 队列条目的状态文字。
const (
	statusWait    = "待处理"
	statusReady   = "就绪"
	statusBad     = "无法识别"
	statusRunning = "转换中"
	statusDone    = "已完成"
	statusFailed  = "失败"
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
	parseToken int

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
	page   *ui.Signal[int]
	status *ui.Signal[string]

	items []queueItem
	// rev 在队列增删或改序时加一,读它的界面才知道要重画。
	rev *ui.Signal[int]
	// sel 是选中项的 key,即 txt 的绝对路径。空串表示没有选中。
	sel *ui.Signal[string]
	// parseSeq 是试解析的发票号:点一次加一,只在界面线程动 (startParse)。
	parseSeq int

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
}

func newApp() *app {
	a := &app{
		page:     ui.NewSignal(0),
		status:   ui.NewSignal("等待入队"),
		running:  ui.NewSignal(false),
		rev:      ui.NewSignal(0),
		sel:      ui.NewSignal(""),
		progress: ui.NewSignal(""),
		percent:  ui.NewSignal[float64](0),
		done:     ui.NewSignal(0),
		total:    ui.NewSignal(0),
	}
	// 日志环在开工前就好:转换期间后台线程要读这个字段,界面同时在搭页面,
	// 等到打开那一页才建就等于两个人抢一个字段。
	// onUI 接的是 a.onUI 本身 (不是 a.post):post 要等界面搭起来才有着落,
	// 而 a.onUI 每次调用时才去读它。
	a.console = NewRing()
	a.console.onUI = a.onUI
	return a
}

// newItem 建一个队列条目并立刻识别书名与作者。识别失败不拦着入队:
// 用户可以在右侧手填书名,转换时核心库会再校验一次。
//
// 记住过的设置在这一步盖上来,所以新书默认沿用上一本的排版与格式。
func (a *app) newItem(ctx context.Context, path string) queueItem {
	it := queueItem{
		path:     path,
		bookname: ui.NewSignal(""),
		author:   ui.NewSignal(""),
		out:      ui.NewSignal(""),
		lang:     ui.NewSignal(langZh),
		encoding: ui.NewSignal(encAuto),
		epub:     ui.NewSignal(true),
		azw3:     ui.NewSignal(false),
		mobi:     ui.NewSignal(false),
		status:   ui.NewSignal(statusWait),
		notice:   ui.NewSignal(""),
		progress: ui.NewSignal[float64](0),

		match:       ui.NewSignal(""),
		volMatch:    ui.NewSignal(""),
		exclude:     ui.NewSignal(""),
		unknown:     ui.NewSignal(""),
		separate:    ui.NewSignal(false),
		tips:        ui.NewSignal(true),
		parsing:     ui.NewSignal(false),
		parseResult: ui.NewSignal(""),
		parseList:   ui.NewSignal(""),

		cover:      ui.NewSignal(coverAuto),
		coverFile:  ui.NewSignal(""),
		orlyColor:  ui.NewSignal(""),
		orlyIdx:    ui.NewSignal(orlyRandom),
		align:      ui.NewSignal("center"),
		indent:     ui.NewSignal("2"),
		bottom:     ui.NewSignal("1em"),
		lineHeight: ui.NewSignal(""),
		titleSize:  ui.NewSignal(""),
		cssFile:    ui.NewSignal(""),
	}
	// 章节规则与排版先把默认值灌上来,用户看到的就是实际会用的。
	// 不从 item 重拼一遍:默认值只在命令行参数与 SetDefault 里定一处。
	if base, ok := it.defaults(); ok {
		it.match.Set(base.Match)
		it.volMatch.Set(base.VolumeMatch)
		it.exclude.Set(base.ExclusionPattern)
		it.unknown.Set(base.UnknownTitle)
		it.separate.Set(base.SeparateChapterNumber)
		it.tips.Set(base.Tips)
		it.cover.Set(coverLabel(base.Cover))
		it.orlyIdx.Set(orlyIdxLabel(base.CoverOrlyIdx))
		it.align.Set(orDefault(base.Align, "center"))
		it.indent.Set(strconv.FormatUint(uint64(base.Indent), 10))
		it.bottom.Set(orDefault(base.Bottom, "1em"))
		it.lineHeight.Set(base.LineHeight)
		it.titleSize.Set(base.TitleSize)
	}
	info, err := probeBook(ctx, newBook(path))
	// 核心库给的 out 是个相对文件名(它默认工作目录就是当下目录)。
	// 图形界面不能这么假设:记住 txt 所在目录的绝对路径,转换时再与书名
	// 拼在一起(outPath)。校验没过也先给个目录,用户才能在这儿改。
	it.out.Set(filepath.Dir(path))
	switch {
	case err != nil:
		it.status.Set(statusBad)
		it.notice.Set(err.Error())
		it.bookname.Set(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))
	default:
		it.status.Set(statusReady)
		it.bookname.Set(info.Bookname)
		it.author.Set(info.Author)
	}
	if saved, ok := a.rememberedPrefs(); ok {
		it.applyPrefs(saved)
	}
	return it
}

// addPaths 把文件加入队列:非 txt、不存在的、已在队列里的都跳过。
// 返回「看了几个 / 真加入几个 / 为什么没加入」,拖整个文件夹时路径一大把,
// 所以逐条筛,并且一定要能说清筛掉了什么。
func (a *app) addPaths(ctx context.Context, paths []string) (added int, summary string) {
	// 转换期间锁住队列:runQueue 一路拿着各项的地址,这时候 append 会让切片
	// 换底,那些地址就指向了旧数组,状态写回去谁也看不见。
	if a.running.Get() {
		return 0, "正在转换,先点「停止」再加入文件。"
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
		if !strings.EqualFold(filepath.Ext(p), ".txt") || !fileExists(p) {
			skipped++
			continue
		}
		p = absPath(p)
		if seen[p] {
			skipped++
			continue
		}
		seen[p] = true
		fresh = append(fresh, a.newItem(ctx, p))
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
		a.noticeLog("没选中文件。")
		return
	}
	a.enqueue(paths)
}

// addSummary 把一次加入翻成一句日志。
func addSummary(considered, added, skipped int) string {
	switch {
	case considered == 0:
		return "没收到文件:把 .txt 拖进窗口,或用「选择 TXT 文件」。"
	case added > 0 && skipped == 0:
		return fmt.Sprintf("加入 %d 本。", added)
	case added > 0:
		return fmt.Sprintf("加入 %d 本,跳过 %d 个(不是 txt / 不存在 / 已在队列)。", added, skipped)
	default:
		return fmt.Sprintf("%d 个都没加入:不是 txt、已经在了,或者文件不存在。", considered)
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
	a.items = nil
	a.sel.Set("")
	a.touch()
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

// statusText 是底栏那一行的话:在转就显示 kafcli 给的进度,否则显示
// 最近一次动作的结果。
func (a *app) statusText() string {
	if a.running.Get() {
		if text := a.progress.Get(); text != "" {
			return text
		}
		return "正在准备…"
	}
	return a.status.Get()
}

// readyToStart 决定「开始转换」能不能点:队列得有东西,而且没在转。
// 不能转的那几本会在开工时自己报原因,不在这儿提前猜。
func (a *app) readyToStart() bool {
	return !a.running.Get() && a.count() > 0
}
