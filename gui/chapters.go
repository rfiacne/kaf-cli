package main

import (
	"context"
	"fmt"
	"strings"

	kafcli "github.com/ystyle/kaf-cli"
)

// tryParse 用页面上当前的规则把 txt 解一遍,只列章节,不写任何文件。
// 同步执行:解析本身是本地读文件加正则,快的多;异步反而要在测试里等。
// 点击处自己起协程,免得当着界面的面跑。
func (a *app) tryParse(it *queueItem) {
	if it.parsing.Get() {
		return
	}
	it.parsing.Set(true)
	defer it.parsing.Set(false)

	it.parseList.Set("")
	book, ok := it.bookOf()
	if !ok {
		it.parseResult.Set("这个 txt 读不到了,可能已被移走或改名")
		return
	}
	sections, err := kafcli.Preview(context.Background(), &book)
	if err != nil {
		it.parseResult.Set("解析失败:" + cleanError(err))
		return
	}
	titles := flattenTitles(sections)
	if len(titles) == 0 {
		it.parseResult.Set("一章都没匹配上,把正则放宽一点")
		return
	}
	it.parseResult.Set(fmt.Sprintf("%d 章", len(titles)))
	it.parseList.Set(numberLines(titles))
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
// 这样屏幕上有多少行,上面就写多少章。
func flattenTitles(sections []kafcli.Section) []string {
	titles := make([]string, 0, len(sections))
	var walk func(in []kafcli.Section)
	walk = func(in []kafcli.Section) {
		for _, section := range in {
			title := strings.TrimSpace(section.Title)
			if title == "" {
				title = "(无标题)"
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
