package main

import (
	"github.com/ystyle/kaf-cli/gui/internal/clipreview"
)

// cliPreview 是「按现在这些设置,命令行该怎么写」。选中哪本就显示哪本的。
// 渲染在 clipreview 包里,与参数表同源;这里只负责选书与兜底。
func (a *app) cliPreview() string {
	it := a.selected()
	if it == nil {
		return "kaf-cli -filename 书.txt"
	}
	book, usable := it.values().BookOf(it.path)
	if !usable {
		return "kaf-cli -filename " + clipreview.QuoteArg(it.path)
	}
	return clipreview.Render(book)
}
