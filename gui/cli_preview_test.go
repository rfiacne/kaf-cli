package main

import (
	"context"
	"strings"
	"testing"
)

// 预览的命令行来自 kafcli.NewBookFlags 那份参数表:选了 epub 就该看见
// -format epub,旧拼写的别名不该露出来。
func TestCLIPreviewFollowsForm(t *testing.T) {
	a := newApp()
	path := writeTXT(t, "预览.txt")
	a.addPaths(context.Background(), []string{path})

	it := a.selected()
	it.bookname.Set("预览书名")
	it.author.Set("张三")
	it.epub.Set(true)
	it.azw3.Set(false)
	it.mobi.Set(false)

	line := a.cliPreview()
	for _, want := range []string{"kaf-cli ", "-bookname 预览书名", "-author 张三", "-format epub", "-filename"} {
		if !strings.Contains(line, want) {
			t.Errorf("预览里少了 %q:\n%s", want, line)
		}
	}
	if strings.Contains(line, "-unknow-title") {
		t.Errorf("废弃别名不该出现在预览里:\n%s", line)
	}
}

// 路径带空格得引起来,否则复制到终端里就断成两个参数。
func TestCLIPreviewQuotesSpacedPath(t *testing.T) {
	a := newApp()
	path := writeTXT(t, "第 一本.txt")
	a.addPaths(context.Background(), []string{path})

	line := a.cliPreview()
	if !strings.Contains(line, `-filename "`) {
		t.Errorf("带空格的路径该加引号:\n%s", line)
	}
}

// 没选中任何一本时也得有一行能看的话,不能空着。
func TestCLIPreviewWithoutSelection(t *testing.T) {
	a := newApp()
	if line := a.cliPreview(); !strings.HasPrefix(line, "kaf-cli ") {
		t.Errorf("没选中时也要给出示例命令,得到 %q", line)
	}
}
