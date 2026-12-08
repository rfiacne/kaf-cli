package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 产物在哪决定「打开所在文件夹」点开的是文件还是目录。核心库把文件写成
// out+".epub" 之类,所以按这个顺序找;一个都没有时分卷书也要有个能点的地方。
func TestProductAtFindsArtifact(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "一本")

	if got := productAt(out); got.reveal != dir || got.dir != dir {
		t.Errorf("没产物时 = %+v,想要退回目录 %s", got, dir)
	}

	mobi := out + ".mobi"
	touchFile(t, mobi)
	if got := productAt(out); got.reveal != mobi || got.dir != dir {
		t.Errorf("只有 mobi 时 = %+v,想要 %s", got, mobi)
	}

	epub := out + ".epub"
	touchFile(t, epub)
	if got := productAt(out); got.reveal != epub {
		t.Errorf("epub 也在时 = %q,想要优先 %s", got.reveal, epub)
	}
}

// 跑完一整队:提示里要有汇总,还要有能点开的「打开所在文件夹」,点的就是
// 真正落盘的那本。
func TestFinishToastAfterQueueRun(t *testing.T) {
	a, tt := newWindowedApp(t)
	tt.Frame() // 让界面搭起来,a.ctx 才有着落

	var opened []string
	useFakeReveal(t, &opened)

	a.addPaths(context.Background(), []string{writeTXT(t, "一本.txt")})
	a.start()
	if !settle(t, tt, func() bool { return !a.running.Get() }) {
		t.Fatal("start 之后 running 一直没清")
	}
	tt.Frame()

	if !tt.HasText("转换完成:成功 1 本") {
		t.Errorf("提示里没有汇总,当前文案 %v", tt.Texts())
	}
	if err := tt.Click(openFolderLabel); err != nil {
		t.Fatalf("提示上没有「%s」:%v", openFolderLabel, err)
	}
	if len(opened) != 1 || filepath.Base(opened[0]) != "一本.epub" {
		t.Errorf("打开了 %v,想要那本 epub", opened)
	}
}

// 全失败时不该再给「打开所在文件夹」——那儿什么都没生成,该看的是日志。
func TestFinishToastOnFailurePointsAtLog(t *testing.T) {
	a, tt := newWindowedApp(t)
	tt.Frame()

	a.finishToast(0, 2, finishTarget{})
	tt.Frame()

	if !tt.HasText("失败 2 本,原因见「CLI 与日志」") {
		t.Errorf("提示没指向日志,当前文案 %v", tt.Texts())
	}
	if _, ok := tt.Find(openFolderLabel); ok {
		t.Error("没有产物时不该给「打开所在文件夹」")
	}
}

// 打不开 (路径被删了、资源管理器抽风) 也要在日志里留一句,不能点了没反应。
func TestRevealFailureGoesToLog(t *testing.T) {
	a, tt := newWindowedApp(t)
	tt.Frame()

	useFakeReveal(t, nil)

	a.finishToast(1, 0, finishTarget{reveal: `X:\没了\一本.epub`, dir: `X:\没了`})
	tt.Frame()
	if err := tt.Click(openFolderLabel); err != nil {
		t.Fatalf("提示上没有「%s」:%v", openFolderLabel, err)
	}
	if !strings.Contains(a.console.Value(), "打不开") {
		t.Errorf("日志里没记打不开,当前日志 %q", a.console.Value())
	}
}

// useFakeReveal 把 revealPath 换成记流水账的版本:opened 非空就记下路径当作
// 成功了,为 nil 就当作打不开。还原挂在 t.Cleanup 上。不换的话 mygo.Shell 在
// 没有运行中的应用时会 panic。
func useFakeReveal(t *testing.T, opened *[]string) {
	t.Helper()
	old := revealPath
	revealPath = func(path string) error {
		if opened != nil {
			*opened = append(*opened, path)
			return nil
		}
		return os.ErrNotExist
	}
	t.Cleanup(func() { revealPath = old })
}

// touchFile 放一个空文件,产物存在与否只看路径在不在。
func touchFile(t *testing.T, path string) {
	t.Helper()
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatalf("写 %s: %v", path, err)
	}
}
