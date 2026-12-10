package main

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 字体生效的度量差证据(三轮,协调方指定的方法):
// mygo 无头 Tester 不提供像素读取,退而比排版宽度——family 若被排版器
// 忽略,同文本不同 family 的 rect 宽度必然一致;反之宽度差就是字形
// 真被替换的证据。每个 tester 只放一个 Text 节点,保证 Find 命中唯一。

// mixedText 拉丁+数字+中文混排:拉丁段应走 Inter,中文走系统回退。
const mixedText = "Halo 0O1l 章节 123"

// widthOf 用单节点 tester 量一行文本的排版宽度。font 为空 = 不接任何
// family 的基线。
func widthOf(t *testing.T, text, font string, size float32) float32 {
	t.Helper()
	if err := registerFonts(); err != nil {
		t.Fatalf("注册字体失败: %v", err)
	}
	// NewTesterWith 而非 NewTester:后者把文本系统换成了假后端(宽度一律
	// 铺满),字体差异测不出来;前者走 newEngine 的真实 DirectWrite 排版。
	tt := ui.NewTesterWith(func() {
		ui.Row().Children(func() {
			n := ui.Text(text)
			if font == "" {
				n.Style(s.FontSize(size))
			} else {
				n.Style(s.FontSize(size), s.Font(font))
			}
		})
	}, 400, 80, ui.TesterOptions{})
	rect, ok := tt.Find(text)
	if !ok {
		t.Fatalf("排版结果里找不到文本 %q", text)
	}
	if rect.W <= 0 {
		t.Fatalf("文本 %q 宽度为 %v,没排出来", text, rect.W)
	}
	return rect.W
}

// TestFontMetricsProveRendering 度量差三断言:
//  1. 同字号同文本,接 Inter 与不接的宽度必须不同 → family 进了排版;
//  2. Inter(比例)与 JetBrains Mono(等宽)宽度必须不同 → 挡住
//     「两个名字被同一个默认字体渲染」的假阳性;
//  3. 等宽性直测:Mono 节点上「0O1lIl10」与「OOOOOOOO」等宽,
//     Inter 节点上不等宽 → 两款字面真的在渲染,不是名字巧合。
func TestFontMetricsProveRendering(t *testing.T) {
	const size = 16
	wPlain := widthOf(t, mixedText, "", size)
	wInter := widthOf(t, mixedText, "Inter", size)
	wMono := widthOf(t, mixedText, "JetBrains Mono", size)
	t.Logf("混排 %q @%vpx: 默认=%v Inter=%v Mono=%v", mixedText, size, wPlain, wInter, wMono)

	if wPlain == wInter {
		t.Errorf("接 Inter 与不接宽度一致(%v),family 没进排版", wPlain)
	}
	if wInter == wMono {
		t.Errorf("Inter 与 JetBrains Mono 宽度一致(%v),family 名被排版器忽略了", wInter)
	}

	const monoProbe = "0O1lIl10"
	const monoProbeWide = "OOOOOOOO"
	wMonoNarrow := widthOf(t, monoProbe, "JetBrains Mono", size)
	wMonoWide := widthOf(t, monoProbeWide, "JetBrains Mono", size)
	wInterNarrow := widthOf(t, monoProbe, "Inter", size)
	wInterWide := widthOf(t, monoProbeWide, "Inter", size)
	t.Logf("等宽探针 @%vpx: Mono %q=%v %q=%v | Inter %q=%v %q=%v",
		size, monoProbe, wMonoNarrow, monoProbeWide, wMonoWide, monoProbe, wInterNarrow, monoProbeWide, wInterWide)

	if wMonoNarrow != wMonoWide {
		t.Errorf("JetBrains Mono 下 8 个拉丁字符宽度不等(%v vs %v),不像真等宽字面", wMonoNarrow, wMonoWide)
	}
	if wInterNarrow == wInterWide {
		t.Errorf("Inter 下两串宽度相等(%v),不像真比例字面", wInterNarrow)
	}

	// 西里尔判别探针(四轮):随包子集是 Latin-only(gui/fonts.go:10),西里尔必走
	// 系统回退;但本机系统装了 JetBrains Mono(四轮协调方枚举 221 字族:命中仅
	// Mono 无 Inter)。实测(16px):西里尔 8 字 = 110.9375,不等于拉丁等宽基准
	// 76.8,且与 Inter 下的西里尔宽度完全相同(同一个系统回退字面)。结论:
	// 西里尔没命中任何 JetBrains Mono 字面(系统那份的 Cyrillic 覆盖也没被这个名字
	// 接到),拉丁部分走的是随包内嵌子集 → 「随包子集在渲染」这一半证据补全。
	const cyrillicProbe = "ЖЖЖЖЖЖЖЖ"
	wCyr := widthOf(t, cyrillicProbe, "JetBrains Mono", size)
	wCyrInter := widthOf(t, cyrillicProbe, "Inter", size)
	t.Logf("西里尔探针 @%vpx: Mono %q=%v | Inter %q=%v (拉丁等宽基准=%v)",
		size, cyrillicProbe, wCyr, cyrillicProbe, wCyrInter, wMonoNarrow)

	if wCyr == wMonoNarrow {
		t.Errorf("西里尔 advance 与拉丁等宽基准相同(%v):命中的是覆盖西里尔的字面,"+
			"分不清随包子集还是系统装的那份 JetBrains Mono", wCyr)
	}
	if wCyr != wCyrInter {
		t.Errorf("同一串西里尔在两个 family 下宽度不同(%v vs %v),与「子集不含西里尔、"+
			"两边都走系统回退」的判别假设矛盾,需重查", wCyr, wCyrInter)
	}
}
