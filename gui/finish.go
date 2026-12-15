package main

import (
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/ystyle/kaf-cli/gui/internal/settings"
)

// openFolderLabel 是完成提示里那个按钮的文字,测试也用它定位按钮。
const openFolderLabel = "打开所在文件夹"

// finishTimeout 是完成提示停留的时间。默认的 4 秒不够:这条提示上还有个按钮,
// 人要看完再伸手去点。
const finishTimeout = 12 * time.Second

// finishToastID 让下一次转换的提示盖上这一条,不会在窗口角上堆成三张。
const finishToastID = "convert-finished"

// revealPath 让系统的文件管理器打开这个路径:文件就选中它,目录就走进去。
//
// 单测会把它换掉:mygo.Shell 这两个方法在没有运行中的应用时先 panic(needsApp),
// headless tester 开的那扇窗不算「应用跑起来了」。
var revealPath = func(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return mygo.Shell.OpenPath(path)
	}
	// 文件用 ShowItemInFolder:进目录顺便把它选中,省得用户在一堆文件里找。
	mygo.Shell.ShowItemInFolder(path)
	return nil
}

// finishTarget 是完成提示要点开的东西:reveal 是给文件管理器看的路径(优先是
// 产物文件,找不到就退成目录),dir 是它所在的目录,显示给人看。
type finishTarget struct {
	reveal string
	dir    string
}

// productAt 猜这本书的产物落在哪儿。核心库把文件写成 out+".epub" / ".azw3" /
// ".mobi",按这个顺序找第一个存在的。分卷的 azw3 叫 书名_1.azw3,这儿找不到,
// 就退回输出目录——至少「打开所在文件夹」还是对的。
func productAt(out string) finishTarget {
	for _, ext := range []string{".epub", ".azw3", ".mobi"} {
		if p := out + ext; settings.FileExists(p) {
			return finishTarget{reveal: p, dir: filepath.Dir(p)}
		}
	}
	dir := filepath.Dir(out)
	return finishTarget{reveal: dir, dir: dir}
}

// finishToast 在整队转换跑完时弹一条提示,上面带「打开所在文件夹」。
//
// 只能在主线程调(ui.Context.Toast 要界面线程),所以由 runQueue 收尾那次
// onUI 顺手调。没开窗口的地方(单元测试)什么都不做——成败已经写在底栏和
// 日志里了。
func (a *app) finishToast(ok, failed int, target finishTarget) {
	// 弹提示得用开窗时那个界面上下文,它跟 post 同一条锁(见 state.go 的 toastCtx)。
	ctx := a.toastCtx()
	if ctx == nil {
		return
	}
	toast := ui.Toast{
		ID:      finishToastID,
		Title:   "转换完成:成功 " + strconv.Itoa(ok) + " 本",
		Timeout: finishTimeout,
	}
	switch {
	case failed > 0:
		toast.Type = "error"
		toast.Description = "失败 " + strconv.Itoa(failed) + " 本,原因见「CLI 与日志」"
	case target.dir != "":
		toast.Description = "输出目录:" + target.dir
	}
	if target.reveal != "" {
		toast.Action = openFolderLabel
		toast.OnAction = func() {
			if err := revealPath(target.reveal); err != nil {
				a.noticeLog("打不开 " + target.dir + ":" + cleanError(err))
			}
		}
	}
	ctx.AddToast(toast)
	// 窗口不在前台时再发一条系统通知(见 tray.go):最小化去干别的也能收到。
	// 放在 toast 之后:界面里的提示无论如何先给到。
	notifyFinished(a, ok, failed, target)
}
