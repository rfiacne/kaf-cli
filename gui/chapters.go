package main

import (
	"context"
	"fmt"
	"strings"

	kafcli "github.com/ystyle/kaf-cli"
	"github.com/ystyle/kaf-cli/gui/internal/i18n"
)

// parseConcurrency 限制同时解码整本 txt 的试解析数量。
const parseConcurrency = 2

// startParse 用页面上当前的规则把 txt 解一遍,只列章节,不写任何文件。
//
// 界面线程只做到「把要用的东西快照成普通值 + 起协程」:bookOf 要读十几个信号,
// 而后台一次 Get / Set 都不能做(原因见 convert.go 的 job 与 state.go 的 onUI)。
// 结果也不写回调用方递进来的指针,而是带着 txt 路径回到界面线程按路径重新
// 定位,所以解析中途删行、清空、拖序都不会把结果串到别的书上——那条指针在
// removeAt 之后会指向被挪进来的另一本书。
func (a *app) startParse(it *queueItem) {
	if it.parsing.Get() {
		return
	}
	// 下面几行必须在开后台之前做完:读信号、认这一次的编号。
	book, ok := it.values().BookOf(it.path)
	onUI := a.onUI
	// token 认的是「这一行的这一次解析」。删掉再加回来的是另一本书,它会拿到
	// 新 token,旧结果回来就对不上,丢掉。
	a.parseSeq++
	it.parseToken = a.parseSeq
	a.cancelParse(it)
	ctx, cancel := context.WithCancel(context.Background())
	it.parseCancel = cancel
	path, token := it.path, it.parseToken
	// 文案表在界面线程抓一份带进后台:parseOutcome 跑在别的线程上,
	// 不能去读当前文案(见 i18n.go 的线程约定)。
	txt := T()

	it.parsing.Set(true)
	it.parseList.Set("")

	go func() {
		select {
		case a.parseSem <- struct{}{}:
			defer func() { <-a.parseSem }()
		case <-ctx.Done():
			onUI(func() { a.finishParse(path, token, txt.Canceled, "") })
			return
		}
		result, list := parseOutcome(ctx, ok, book, txt)
		onUI(func() { a.finishParse(path, token, result, list) })
	}()
}

// parseOutcome 是后台那一步:读文件、跑正则、拼成人话。参数与返回值全是普通
// 值,它不碰信号也不碰 app,所以能安全地跑在别的线程上。文案表 t 由调用方
// 在界面线程抓好后递进来(见 startParse)。
func parseOutcome(ctx context.Context, ok bool, book kafcli.Book, t i18n.Text) (result, list string) {
	if !ok {
		return t.ParseFileGone, ""
	}
	sections, err := kafcli.Preview(ctx, &book)
	if err != nil {
		if ctx.Err() != nil {
			return t.Canceled, ""
		}
		return t.ParseFailed + cleanError(err), ""
	}
	titles := flattenTitles(sections, t.UntitledTitle)
	if len(titles) == 0 {
		return t.ParseNoMatch, ""
	}
	return fmt.Sprintf(t.ParseChaptersFmt, len(titles)), numberLines(titles)
}

// finishParse 在界面线程把结果落到那一行。按路径重新定位:定位不到(行被删了
// 或队列被清空)就丢弃;token 对不上(删掉后又加回来,已经是另一本书的另一次
// 解析)也丢弃。
func (a *app) finishParse(path string, token int, result, list string) {
	i := a.find(path)
	if i < 0 {
		return
	}
	it := &a.items[i]
	if it.parseToken != token {
		return
	}
	if it.parseCancel != nil {
		it.parseCancel()
		it.parseCancel = nil
	}
	it.parsing.Set(false)
	it.parseResult.Set(result)
	it.parseList.Set(list)
}

// ruleLine 是一条规则的标签与值。
type ruleLine struct{ label, value string }

// defaultRules 是核心库的默认规则。没选书的时候只读展示它们,免得这一页
// 开起来一片空白;默认值仍然只在 SetDefault 里定一处。
func defaultRules() []ruleLine {
	book := &kafcli.Book{}
	kafcli.SetDefault(book)
	return []ruleLine{
		{"章节标题正则 -match", book.Match},
		{"卷标题正则 -vol-match", book.VolumeMatch},
		{"排除正则 -exclude(匹配上的行不算章节)", book.ExclusionPattern},
		{"无标题章节的名字 -unknown", book.UnknownTitle},
	}
}

// flattenTitles 把章节摊平成一列标题。卷下面挂的子章节跟着列出来,
// 这样屏幕上有多少行,上面就写多少章。untitled 是无标题章节的占位名,
// 由调用方从当前文案表里取。
func flattenTitles(sections []kafcli.Section, untitled string) []string {
	titles := make([]string, 0, len(sections))
	var walk func(in []kafcli.Section)
	walk = func(in []kafcli.Section) {
		for _, section := range in {
			title := strings.TrimSpace(section.Title)
			if title == "" {
				title = untitled
			}
			titles = append(titles, title)
			if len(section.Sections) > 0 {
				walk(section.Sections)
			}
		}
	}
	walk(sections)
	return titles
}

// numberLines 给标题标上序号,一行一条。
func numberLines(titles []string) string {
	var b strings.Builder
	for i, title := range titles {
		fmt.Fprintf(&b, "%d. %s\n", i+1, title)
	}
	return strings.TrimRight(b.String(), "\n")
}
