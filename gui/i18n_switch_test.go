package main

import (
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/ystyle/kaf-cli/gui/internal/i18n"
	"github.com/ystyle/kaf-cli/gui/internal/settings"
)

// TestMain 把单测钉在中文上:既有测试全按中文文案定位,而 view 的
// 语言 Effect 在建树时会把 auto 解析成**系统语言**——开发机是中文,
// 换台英文 CI 就会整片翻成英文、假失败。这里预先把 auto 标成已应用,
// 后建起来的 tester 视图就不会再去探测系统。
func TestMain(m *testing.M) {
	i18n.SetCode("zh")
	currentText = i18n.Chinese()
	langSig.Set(currentText)
	appliedLang = "auto"
	os.Exit(m.Run())
}

// TestLanguageSwitchRebuildsVisibleText 是热切换的端到端度量:
// 把界面语言的信号拨到 en,不重启、不重建窗口,队列表头与底栏
// 要当场换成英文;拨回 zh 再换回来。断言用 Find 的矩形(文案确实
// 在树上、且量得到位置),不截图。
func TestLanguageSwitchRebuildsVisibleText(t *testing.T) {
	a := newApp()
	tt := ui.NewTester(a.view, 1180, 760)
	t.Cleanup(func() {
		// 文案表与 appliedLang 是包级状态:-shuffle 下别的测试也从
		// 中文出发(见 TestMain),这里复原成同样的起点。
		currentText = i18n.Chinese()
		i18n.SetCode("zh")
		langSig.Set(currentText)
		appliedLang = "auto"
	})

	if _, ok := tt.Find("待处理文件列表"); !ok {
		t.Fatalf("起始界面找不到中文表头「待处理文件列表」")
	}
	if _, ok := tt.Find("等待入队"); !ok {
		t.Fatalf("起始界面找不到底栏「等待入队」")
	}

	// 走的是生产的切换路径:下拉写信号 → view.go 的 Effect 存盘并
	// applyLangCode → langSig 变 → DynamicOn 整片重搭。
	a.uiLang.Set("en")
	deadline := time.Now().Add(3 * time.Second)
	_, ok := tt.Find("Pending Files")
	for !ok && time.Now().Before(deadline) {
		tt.Advance(20 * time.Millisecond)
		_, ok = tt.Find("Pending Files")
	}
	if !ok {
		t.Fatalf("切到 en 后队列表头没换成英文(Pending Files)")
	}
	// 表头不再是中文旧文案:旧矩形应当查无此文。
	if _, stale := tt.Find("待处理文件列表"); stale {
		t.Errorf("切到 en 后中文表头「待处理文件列表」还挂在界面上")
	}
	// 英文位置要量得到(度量断言:矩形有实际大小)。刚找到文案那一帧
	// 可能还没排版,再推几帧重新量。
	for range 5 {
		tt.Advance(20 * time.Millisecond)
	}
	if r, _ := tt.Find("Pending Files"); r.W <= 0 || r.H <= 0 {
		t.Errorf("Pending Files 矩形异常:%+v", r)
	}
	if !waitText(tt, "Waiting to enqueue", 3*time.Second) {
		t.Errorf("底栏状态文字没跟着切英文")
	}

	a.uiLang.Set("zh")
	if !waitText(tt, "待处理文件列表", 3*time.Second) {
		t.Errorf("切回 zh 后队列表头没换回中文")
	}
}

// TestStatusLabelAndOptionNameTranslation 钉住两个展示层翻译函数的
// 边界:状态码与下拉存值本身不变,只有展示词跟着语言走;
// 认不出的值原样透传(数字、UTF-8、English 这些)。
func TestStatusLabelAndOptionNameTranslation(t *testing.T) {
	currentText = i18n.English()
	t.Cleanup(func() { currentText = i18n.Chinese() })

	if got := statusLabel(statusWait); got != "Pending" {
		t.Errorf("statusLabel(statusWait) = %q, want Pending", got)
	}
	if got := statusLabel("别的状态"); got != "别的状态" {
		t.Errorf("认不出的状态码应原样透传,got %q", got)
	}
	if got := optionName(settings.EncAuto); got != "Auto" {
		t.Errorf("optionName(自动) = %q, want Auto", got)
	}
	if got := optionName("UTF-8"); got != "UTF-8" {
		t.Errorf("ASCII 存值应原样透传,got %q", got)
	}
}
