package main

// 「从内容重新识别」的接线:把与入队探测(kafcli.DetectBookMeta)同一套识别
// 逻辑重跑一遍,结果填进右栏的书名/作者字段(仍可手动编辑)。
// 这里只做填字段,识别规则全在 core,界面不另立标准。

import (
	kafcli "github.com/ystyle/kaf-cli"

	"github.com/ystyle/kaf-cli/gui/internal/settings"
)

// redetectFromContent 对一本书重跑书名/作者识别:
// 识别到就写入表单字段;什么都没识别到就提示并保持原值,不动用户已填的内容。
func (a *app) redetectFromContent(it *queueItem) {
	if it == nil {
		return
	}
	meta := kafcli.DetectBookMeta(settings.NewBook(it.path))
	if meta.Bookname == "" && meta.Author == "" {
		it.notice.Set("未能从内容识别出书名或作者,保持原值")
		return
	}
	if meta.Bookname != "" {
		it.bookname.Set(meta.Bookname)
	}
	if meta.Author != "" {
		it.author.Set(meta.Author)
	}
	it.notice.Set("")
}
