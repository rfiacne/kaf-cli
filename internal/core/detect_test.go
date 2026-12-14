package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"

	"github.com/ystyle/kaf-cli/internal/model"
)

// 识别规则逐条给「真实样本 + 反向样本」:
// 正文侧见 TestExtractMetaFromContent,文件名侧见 TestExtractMetaFromFilename,
// 两层优先级与回退见 TestCheck*BookMeta*。

func TestExtractMetaFromContent(t *testing.T) {
	tests := []struct {
		name       string
		lines      []string
		maxLen     int
		wantTitle  string
		wantAuthor string
	}{
		// —— 真实样本 ——
		{
			name:       "上一行书名下一行作者",
			lines:      []string{"希灵帝国", "作者：远瞳", "第一章 开端", "正文……"},
			wantTitle:  "希灵帝国",
			wantAuthor: "远瞳",
		},
		{
			name:       "书名标签行与作者标签行",
			lines:      []string{"书名：希灵帝国", "作者：远瞳"},
			wantTitle:  "希灵帝国",
			wantAuthor: "远瞳",
		},
		{
			name:       "独占一行的书名号带版本噪声",
			lines:      []string{"《遮天》（校对版全本）", "知轩藏书  txt下载"},
			wantTitle:  "遮天",
			wantAuthor: "",
		},
		{
			name:       "书名号后只有完结也算独占一行",
			lines:      []string{"《神墓》(完结)"},
			wantTitle:  "神墓",
			wantAuthor: "",
		},
		{
			name:       "同一行书名加行尾作者",
			lines:      []string{"希灵帝国 作者：远瞳"},
			wantTitle:  "希灵帝国",
			wantAuthor: "远瞳",
		},
		{
			name:       "书名号在前同一行作者在后",
			lines:      []string{"《希灵帝国》 作者：远瞳"},
			wantTitle:  "希灵帝国",
			wantAuthor: "远瞳",
		},
		{
			name:       "作者行里带书名号各归各位",
			lines:      []string{"作者：辰东《神墓》"},
			wantTitle:  "神墓",
			wantAuthor: "辰东",
		},
		{
			name:       "著者标签带空格也能识别",
			lines:      []string{"著 者：墨武"},
			wantTitle:  "",
			wantAuthor: "墨武",
		},
		{
			name:       "半角冒号同样有效",
			lines:      []string{"书名: 斗罗大陆", "作者:唐家三少"},
			wantTitle:  "斗罗大陆",
			wantAuthor: "唐家三少",
		},
		{
			name:       "书名里的手打下载噪声被清洗",
			lines:      []string{"神墓txt下载 手打", "作者：辰东"},
			wantTitle:  "神墓",
			wantAuthor: "辰东",
		},
		// —— 反向样本 ——
		{
			name:       "章节名行不当书名",
			lines:      []string{"第1章 命运的起点", "作者：远瞳"},
			wantTitle:  "",
			wantAuthor: "远瞳",
		},
		{
			name:       "中文数字章节同样不当书名",
			lines:      []string{"第一章 命运的起点", "作者：远瞳"},
			wantTitle:  "",
			wantAuthor: "远瞳",
		},
		{
			name:       "数字编号行不当书名",
			lines:      []string{"001 楔子", "作者：某某"},
			wantTitle:  "",
			wantAuthor: "某某",
		},
		{
			name:       "目录页没有元信息",
			lines:      []string{"目录", "第一章 起", "第二章 走", "第三章 收"},
			wantTitle:  "",
			wantAuthor: "",
		},
		{
			name:       "行首网址不当书名也不当作者",
			lines:      []string{"www.zhixuancangshu.com", "http://bbs.feiku.net"},
			wantTitle:  "",
			wantAuthor: "",
		},
		{
			name:       "只有正文没有元信息",
			lines:      []string{"夜色如墨。", "他握紧了刀。"},
			wantTitle:  "",
			wantAuthor: "",
		},
		{
			name:       "作者标签值为空不算识别到",
			lines:      []string{"作者：", "作者: "},
			wantTitle:  "",
			wantAuthor: "",
		},
		{
			name:       "超长书名被丢弃",
			lines:      []string{strings.Repeat("长", 40), "作者：远瞳"},
			maxLen:     35,
			wantTitle:  "",
			wantAuthor: "远瞳",
		},
		{
			name:       "书名号里的章节名不当书名",
			lines:      []string{"《第一章 起点》"},
			wantTitle:  "",
			wantAuthor: "",
		},
		{
			name:       "正文行中间的书名号不当书名",
			lines:      []string{"他忽然想起那本《希灵帝国》"},
			wantTitle:  "",
			wantAuthor: "",
		},
		{
			name:       "宣传语里的作者不产出错误书名",
			lines:      []string{"本书由起点官方网站（www.qidian.com）首发，作者：辰东。"},
			wantTitle:  "",
			wantAuthor: "辰东",
		},
		{
			name:       "书名号独占行但行尾有别的文字不算书名",
			lines:      []string{"《希灵帝国》小说,起点首发"},
			wantTitle:  "",
			wantAuthor: "",
		},
		// —— item24 复验:owner 三本真书的开头样本(取开头若干非空行做 fixture)——
		{
			name: "真书:我大学生，你让去先登斩将？书名含，？",
			lines: []string{
				"我大学生，你让去先登斩将？",
				"作者：苟不是鹅",
				"简介：",
				"【两界系统流】【梦境古武修仙+现实灵气复苏】",
				"徐言最近重复在做一个梦。",
				"在梦里他是古代战场的一名前线士兵，拿着长矛冲锋陷阵。",
			},
			wantTitle:  "我大学生，你让去先登斩将？",
			wantAuthor: "苟不是鹅",
		},
		{
			name: "真书:聚宝仙盆 书名+作者+简介段+章节行",
			lines: []string{
				"聚宝仙盆",
				"作者：香果味奶茶",
				"简介：【凡人流】【无系统】，太虚门杂役弟子【贺平生】机缘巧合之下获得了一个【聚宝盆】，从此走上了修仙道路。",
				"下品【聚气丹】放进盆里，一日之后，聚气丹变成两个，而且都是极品。",
				"贺平生从此走上了强者巅峰……",
				"第001章 捡个破盆",
			},
			wantTitle:  "聚宝仙盆",
			wantAuthor: "香果味奶茶",
		},
		{
			name: "真书:苟成武圣：从每日结算开始 书名含：",
			lines: []string{
				"苟成武圣：从每日结算开始",
				"作者：爱偷懒的小寻",
				"简介：",
				"面板在手，苟成武圣！",
				"【磐石桩功】：身如磐石，不动如山，动如山崩，打下坚实根基！",
				"陈元道，我只想安静地做个苟道中人，为何都要逼我？",
			},
			wantTitle:  "苟成武圣：从每日结算开始",
			wantAuthor: "爱偷懒的小寻",
		},
		// —— item24 复验:强证据路径放行书名标点,但精准防线仍在 ——
		{
			name:       "强证据路径的书名号内允许，？",
			lines:      []string{"《我大学生，你让去先登斩将？》"},
			wantTitle:  "我大学生，你让去先登斩将？",
			wantAuthor: "",
		},
		{
			name:       "以逗号收尾的行视为被截断残句,不当书名",
			lines:      []string{"他叫辰东，", "作者：辰东"},
			wantTitle:  "",
			wantAuthor: "辰东",
		},
		{
			name:       "含句号的行视为正文,不当书名",
			lines:      []string{"他说，事情不是这样的。", "作者：某某"},
			wantTitle:  "",
			wantAuthor: "某某",
		},
		{
			name:       "31字书名超过 metaTitleLenCap=30 被丢弃",
			lines:      []string{strings.Repeat("长", 31), "作者：远瞳"},
			maxLen:     35,
			wantTitle:  "",
			wantAuthor: "远瞳",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			title, author := extractMetaFromContent(tt.lines, tt.maxLen)
			if title != tt.wantTitle {
				t.Errorf("书名 = %q, 期望 %q", title, tt.wantTitle)
			}
			if author != tt.wantAuthor {
				t.Errorf("作者 = %q, 期望 %q", author, tt.wantAuthor)
			}
		})
	}
}

func TestExtractMetaFromFilename(t *testing.T) {
	tests := []struct {
		name       string
		filename   string
		wantTitle  string
		wantAuthor string
	}{
		// 既有知轩藏书风格必须原样可用(与 convert_test.go 的同名用例互为回归锁)。
		{
			name:       "知轩藏书风格",
			filename:   filepath.Join("dir", "《希灵帝国》（校对版全本）作者：远瞳.txt"),
			wantTitle:  "希灵帝国",
			wantAuthor: "远瞳",
		},
		// —— 新增形态的真实样本 ——
		{
			name:       "作者冒号书名号形态",
			filename:   "作者：远瞳《希灵帝国》.txt",
			wantTitle:  "希灵帝国",
			wantAuthor: "远瞳",
		},
		{
			name:       "短横分隔",
			filename:   "希灵帝国 - 远瞳.txt",
			wantTitle:  "希灵帝国",
			wantAuthor: "远瞳",
		},
		{
			name:       "下划线分隔",
			filename:   "人间词话_李煜.txt",
			wantTitle:  "人间词话",
			wantAuthor: "李煜",
		},
		{
			name:       "短横分隔无空格",
			filename:   "明朝那些事儿-当年明月.txt",
			wantTitle:  "明朝那些事儿",
			wantAuthor: "当年明月",
		},
		// —— 反向样本 ——
		{
			name:       "普通文件名不硬拆",
			filename:   "我的书.txt",
			wantTitle:  "",
			wantAuthor: "",
		},
		{
			name:       "日期样文件名不硬拆",
			filename:   "2023-10-01 笔记.txt",
			wantTitle:  "",
			wantAuthor: "",
		},
		{
			name:       "章节名开头的文件名不从短横拆",
			filename:   "第1234章-正文.txt",
			wantTitle:  "",
			wantAuthor: "",
		},
		// —— item24 复验:真书文件名 ——
		{
			name:       "真书文件名:带，？的书名不被硬拆",
			filename:   "我大学生，你让去先登斩将？.txt",
			wantTitle:  "",
			wantAuthor: "",
		},
		{
			name:       "知轩风格书名带，？也能识别",
			filename:   "《我大学生，你让去先登斩将？》作者：苟不是鹅.txt",
			wantTitle:  "我大学生，你让去先登斩将？",
			wantAuthor: "苟不是鹅",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			title, author := extractMetaFromFilename(tt.filename, 35)
			if title != tt.wantTitle {
				t.Errorf("书名 = %q, 期望 %q", title, tt.wantTitle)
			}
			if author != tt.wantAuthor {
				t.Errorf("作者 = %q, 期望 %q", author, tt.wantAuthor)
			}
		})
	}
}

// TestCleanMetaNoise 钉住噪声清洗的边界:站点/版本词被去掉,正常书名原样保留。
func TestCleanMetaNoise(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"希灵帝国（校对版全本）", "希灵帝国"},
		{"遮天(完结)知轩藏书txt下载", "遮天"},
		{"www.qidian.com 神墓", "神墓"},
		{"http://www.x.cn/《神墓》", "神墓"},
		{"神墓 手打", "神墓"},
		{"正常书名", "正常书名"},
		{"E书时代", "时代"}, // 已知取舍:E书 出现在书名开头会被当噪声
	}
	for _, tt := range tests {
		if got := cleanMetaNoise(tt.in); got != tt.want {
			t.Errorf("cleanMetaNoise(%q) = %q, 期望 %q", tt.in, got, tt.want)
		}
	}
}

func writeDetectTXT(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestCheckPrefersContentOverFilename:正文识别结果优于文件名回退结果。
func TestCheckPrefersContentOverFilename(t *testing.T) {
	dir := t.TempDir()
	path := writeDetectTXT(t, dir, "《文件名书名》作者：文件名作者.txt",
		"书名：正文书名\n作者：正文作者\n\n第一章 起\n\n正文A\n")
	book := &model.Book{Filename: path, Cover: "none", Out: filepath.Join(dir, "out")}
	if err := Check(testCtx, book, "test"); err != nil {
		t.Fatal(err)
	}
	if book.Bookname != "正文书名" {
		t.Errorf("书名 = %q, 期望正文识别结果 正文书名", book.Bookname)
	}
	if book.Author != "正文作者" {
		t.Errorf("作者 = %q, 期望正文识别结果 正文作者", book.Author)
	}
}

// TestCheckFallsBackToFilename:正文没有元信息时用文件名;
// 文件名也没有时保底为文件名去扩展名、作者保持默认。
func TestCheckFallsBackToFilename(t *testing.T) {
	dir := t.TempDir()

	path := writeDetectTXT(t, dir, "希灵帝国 - 远瞳.txt", "第一章 起\n\n正文A\n")
	book := &model.Book{Filename: path, Cover: "none", Out: filepath.Join(dir, "a")}
	if err := Check(testCtx, book, "test"); err != nil {
		t.Fatal(err)
	}
	if book.Bookname != "希灵帝国" || book.Author != "远瞳" {
		t.Errorf("文件名回退失败: 书名=%q 作者=%q", book.Bookname, book.Author)
	}

	path = writeDetectTXT(t, dir, "普通书名.txt", "第一章 起\n\n正文A\n")
	book = &model.Book{Filename: path, Cover: "none", Out: filepath.Join(dir, "b")}
	if err := Check(testCtx, book, "test"); err != nil {
		t.Fatal(err)
	}
	if book.Bookname != "普通书名" || book.Author != "" {
		t.Errorf("保底回退失败: 书名=%q 作者=%q", book.Bookname, book.Author)
	}
}

// TestCheckKeepsExplicitMeta:用户显式填写的书名/作者一律不被识别结果覆盖,
// 默认作者 YSTYLE 视同「用户还没填」,可被识别结果覆盖。
func TestCheckKeepsExplicitMeta(t *testing.T) {
	dir := t.TempDir()
	path := writeDetectTXT(t, dir, "book.txt", "书名：正文书名\n作者：正文作者\n\n第一章 起\n\n正文A\n")

	book := &model.Book{Filename: path, Bookname: "手填书名", Author: "手填作者", Cover: "none", Out: filepath.Join(dir, "out")}
	if err := Check(testCtx, book, "test"); err != nil {
		t.Fatal(err)
	}
	if book.Bookname != "手填书名" || book.Author != "手填作者" {
		t.Errorf("显式值被覆盖: 书名=%q 作者=%q", book.Bookname, book.Author)
	}

	book = &model.Book{Filename: path, Author: defaultAuthor, Cover: "none", Out: filepath.Join(dir, "out2")}
	if err := Check(testCtx, book, "test"); err != nil {
		t.Fatal(err)
	}
	if book.Author != "正文作者" {
		t.Errorf("默认作者应被识别结果覆盖: 作者=%q", book.Author)
	}
}

// TestDetectBookMetaSource:逐字段置信来源标记。书名/作者各自的来源只说明自己:
// 正文只认到作者时,AuthorSource=正文而书名由文件名补齐、TitleSource=文件名;
// 都没识别出则全空;DetectBookMeta 不改书字段。
func TestDetectBookMetaSource(t *testing.T) {
	dir := t.TempDir()

	path := writeDetectTXT(t, dir, "book.txt", "书名：正文书名\n作者：正文作者\n\n第一章 起\n\n正文A\n")
	meta := DetectBookMeta(&model.Book{Filename: path})
	if meta.Bookname != "正文书名" || meta.TitleSource != sourceContent {
		t.Errorf("书名命中正文: %+v, 期望来源 %q", meta, sourceContent)
	}
	if meta.Author != "正文作者" || meta.AuthorSource != sourceContent {
		t.Errorf("作者命中正文: %+v, 期望来源 %q", meta, sourceContent)
	}
	// DetectBookMeta 不许改 book 字段。
	book := &model.Book{Filename: path}
	DetectBookMeta(book)
	if book.Bookname != "" || book.Author != "" {
		t.Errorf("DetectBookMeta 不应改书字段: 书名=%q 作者=%q", book.Bookname, book.Author)
	}

	// 正文只认到作者、书名由文件名补齐:两个来源各说各的,不许笼统标成「正文」。
	path = writeDetectTXT(t, dir, "希灵帝国 - 文件名.txt", "作者：正文作者\n\n第一章 起\n\n正文A\n")
	meta = DetectBookMeta(&model.Book{Filename: path})
	if meta.Bookname != "希灵帝国" || meta.TitleSource != sourceFilename {
		t.Errorf("书名应来自文件名且来源如实: %+v, 期望来源 %q", meta, sourceFilename)
	}
	if meta.Author != "正文作者" || meta.AuthorSource != sourceContent {
		t.Errorf("作者应来自正文且来源如实: %+v, 期望来源 %q", meta, sourceContent)
	}

	path = writeDetectTXT(t, dir, "希灵帝国 - 远瞳.txt", "第一章 起\n\n正文A\n")
	meta = DetectBookMeta(&model.Book{Filename: path})
	if meta.Bookname != "希灵帝国" || meta.TitleSource != sourceFilename {
		t.Errorf("文件名回退书名: %+v, 期望来源 %q", meta, sourceFilename)
	}
	if meta.Author != "远瞳" || meta.AuthorSource != sourceFilename {
		t.Errorf("文件名回退作者: %+v, 期望来源 %q", meta, sourceFilename)
	}

	path = writeDetectTXT(t, dir, "book.txt", "第一章 起\n\n正文A\n")
	meta = DetectBookMeta(&model.Book{Filename: path})
	if meta != (BookMeta{}) {
		t.Errorf("都没识别出时期望全空, 实际 %+v", meta)
	}

	if nilMeta := DetectBookMeta(nil); nilMeta != (BookMeta{}) {
		t.Errorf("nil book 期望全空, 实际 %+v", nilMeta)
	}
	// 文件不存在也只在文件名层找,不报错也不 panic。
	meta = DetectBookMeta(&model.Book{Filename: filepath.Join(dir, "不存在的书 - 某某.txt")})
	if meta.Bookname != "不存在的书" || meta.TitleSource != sourceFilename ||
		meta.Author != "某某" || meta.AuthorSource != sourceFilename {
		t.Errorf("文件不存在应仍可用文件名识别: %+v", meta)
	}
}

// TestFilenameFallbackKeepsPunctuatedTitle:文件名识别不命中时,书名保底是
// 文件名去扩展名,标点(，？)原样保留,不会被识别规则吞成空串或残段。
func TestFilenameFallbackKeepsPunctuatedTitle(t *testing.T) {
	book := &model.Book{Filename: filepath.Join("dir", "我大学生，你让去先登斩将？.txt")}
	parseBookInfoFromFilename(book)
	if book.Bookname != "我大学生，你让去先登斩将？" {
		t.Errorf("书名 = %q, 期望文件名去扩展名且标点原样保留", book.Bookname)
	}
	if book.Author != "" {
		t.Errorf("作者 = %q, 期望空", book.Author)
	}
}

// TestCheckFixtureRealHeads:owner 三本真书各取开头若干行做 fixture 走 Check 端到端,
// 书名/作者必须都从正文识别出来(含带，？：的书名)。
func TestCheckFixtureRealHeads(t *testing.T) {
	tests := []struct {
		name       string
		filename   string
		head       string
		wantName   string
		wantAuthor string
	}{
		{
			name:     "聚宝仙盆",
			filename: "聚宝仙盆.txt",
			head:     "聚宝仙盆\n作者：香果味奶茶\n简介：【凡人流】【无系统】，太虚门杂役弟子【贺平生】机缘巧合之下获得了一个【聚宝盆】，从此走上了修仙道路。\n贺平生从此走上了强者巅峰……\n第001章 捡个破盆\n　　“你叫贺平生？多大了？”\n",
			wantName: "聚宝仙盆", wantAuthor: "香果味奶茶",
		},
		{
			name:     "苟成武圣：从每日结算开始",
			filename: "苟成武圣：从每日结算开始.txt",
			head:     "苟成武圣：从每日结算开始\r\n作者：爱偷懒的小寻\r\n简介：\r\n　　面板在手，苟成武圣！\r\n　　陈元道，我只想安静地做个苟道中人，为何都要逼我？\r\n",
			wantName: "苟成武圣：从每日结算开始", wantAuthor: "爱偷懒的小寻",
		},
		{
			name:     "我大学生，你让去先登斩将？",
			filename: "我大学生，你让去先登斩将？.txt",
			head:     "我大学生，你让去先登斩将？\r\n作者：苟不是鹅\r\n简介：\r\n【两界系统流】【梦境古武修仙+现实灵气复苏】\r\n　　徐言最近重复在做一个梦。\r\n",
			wantName: "我大学生，你让去先登斩将？", wantAuthor: "苟不是鹅",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := writeDetectTXT(t, dir, tt.filename, tt.head)
			book := &model.Book{Filename: path, Cover: "none", Out: filepath.Join(dir, "out")}
			if err := Check(testCtx, book, "test"); err != nil {
				t.Fatal(err)
			}
			if book.Bookname != tt.wantName {
				t.Errorf("书名 = %q, 期望 %q", book.Bookname, tt.wantName)
			}
			if book.Author != tt.wantAuthor {
				t.Errorf("作者 = %q, 期望 %q", book.Author, tt.wantAuthor)
			}
		})
	}
}

// TestCheckDetectsMetaFromGB18030File:正文识别与解析共用同一套编码探测,
// GBK/GB18030 的书头也要能认出书名作者。
func TestCheckDetectsMetaFromGB18030File(t *testing.T) {
	dir := t.TempDir()
	text := "书名：旧书新语\n作者：无名氏\n\n第一章 起\n\n正文一段。\n"
	bs, _, err := transform.String(simplifiedchinese.GB18030.NewEncoder(), text)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "编码书.txt")
	if err := os.WriteFile(path, []byte(bs), 0o600); err != nil {
		t.Fatal(err)
	}
	book := &model.Book{Filename: path, Cover: "none", Out: filepath.Join(dir, "out")}
	if err := Check(testCtx, book, "test"); err != nil {
		t.Fatal(err)
	}
	if book.Bookname != "旧书新语" || book.Author != "无名氏" {
		t.Errorf("GB18030 书头识别失败: 书名=%q 作者=%q", book.Bookname, book.Author)
	}
}

// TestReadHeadLinesCap:读取封顶——超过 detectScanLines 个非空行后不再继续,
// 空行不占额度。
func TestReadHeadLinesCap(t *testing.T) {
	dir := t.TempDir()
	var sb strings.Builder
	for i := 0; i < detectScanLines+50; i++ {
		sb.WriteString("行")
		sb.WriteString("\n\n")
	}
	path := filepath.Join(dir, "many.txt")
	if err := os.WriteFile(path, []byte(sb.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	lines := readHeadLines(&model.Book{Filename: path}, detectScanLines)
	if len(lines) != detectScanLines {
		t.Fatalf("读到 %d 行, 期望封顶 %d", len(lines), detectScanLines)
	}

	if lines := readHeadLines(&model.Book{Filename: filepath.Join(dir, "没有这个文件.txt")}, detectScanLines); lines != nil {
		t.Errorf("文件不存在应返回 nil, 实际 %d 行", len(lines))
	}
}

// TestDetectBookMetaRespectsMaxFlag:-max 是全书标题长度上限,书名识别同样受它约束。
func TestDetectBookMetaRespectsMaxFlag(t *testing.T) {
	dir := t.TempDir()
	path := writeDetectTXT(t, dir, "book.txt", "书名：这个名字特别特别长的书\n作者：某某\n\n第一章 起\n\n正文A\n")
	book := &model.Book{Filename: path}
	book.Max = 4
	meta := DetectBookMeta(book)
	if meta.Bookname != "" {
		t.Errorf("超过 -max 4 的书名应被丢弃, 实际 %q", meta.Bookname)
	}
	if meta.Author != "某某" {
		t.Errorf("作者不该受书名超长牵连: %q", meta.Author)
	}
}
