package main

import (
	"flag"
	"strings"

	kafcli "github.com/ystyle/kaf-cli"
)

// cliPreview 是「按现在这些设置,命令行该怎么写」。选中哪本就显示哪本的。
func (a *app) cliPreview() string {
	it := a.selected()
	if it == nil {
		return "kaf-cli -filename 书.txt"
	}
	book, usable := it.bookOf()
	if !usable {
		return "kaf-cli -filename " + quoteArg(it.path)
	}
	return renderCommand(book)
}

// renderCommand 把一本书的设置拼成等价命令行。参数名与默认值都来自
// kafcli.NewBookFlags:命令行加了新参数,这里自动跟上,不必两处维护。
// 只写与默认值不同的参数,不然一行长得没法看。
func renderCommand(book kafcli.Book) string {
	// NewBookFlags 注册参数时会把绑定的字段刷成参数默认值,所以在一份副本上
	// 注册,注册完再把用户的设置写回副本:参数的值指着这些字段,还原之后
	// VisitAll 读到的才是真实设置。
	view := book
	fs := kafcli.NewBookFlags(&view)
	view = book

	parts := []string{"kaf-cli"}
	fs.VisitAll(func(f *flag.Flag) {
		// 旧拼写的别名是给老脚本用的,界面上不展示。
		if f.Name == "unknow-title" {
			return
		}
		if f.Value.String() == f.DefValue {
			return
		}
		parts = append(parts, "-"+f.Name, quoteArg(f.Value.String()))
	})
	return strings.Join(parts, " ")
}

// quoteArg 给带空格或引号的参数加引号。Windows 的 cmd 里 & 和括号也会被
// 吃掉,一并引起来。整条命令行是给人复制到终端的,按 cmd 的习惯来。
func quoteArg(value string) string {
	if value == "" {
		return `""`
	}
	if !strings.ContainsAny(value, " \t&()\"'") {
		return value
	}
	return `"` + strings.ReplaceAll(value, `"`, `\"`) + `"`
}
