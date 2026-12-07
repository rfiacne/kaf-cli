package core

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ystyle/kaf-cli/internal/model"
)

// testCtx 是各个测试用的背景 context,只用于满足签名,不验证取消。
// 取消行为在 TestParseRespectsCancellation 等用例里单独测试。
var testCtx = context.Background()

func TestCheckNilBook(t *testing.T) {
	if err := Check(testCtx, nil, "test"); err == nil {
		t.Fatal("book 为 nil 时必须返回错误,不能 panic")
	}
}

func TestCheckRejectsNonTxt(t *testing.T) {
	err := Check(testCtx, &model.Book{Filename: "book.pdf"}, "test")
	if !errors.Is(err, model.ErrNotTxtFile) {
		t.Fatalf("期望 model.ErrNotTxtFile,实际: %v", err)
	}
	if !strings.Contains(err.Error(), "book.pdf") {
		t.Errorf("错误信息应带上文件名,方便定位: %v", err)
	}
}

func TestParseBookInfoFromFilename(t *testing.T) {
	tests := []struct {
		name       string
		book       model.Book
		wantName   string
		wantAuthor string
	}{
		{
			name:       "知轩藏书风格文件名同时提取书名和作者",
			book:       model.Book{Filename: filepath.Join("dir", "《希灵帝国》（校对版全本）作者：远瞳.txt")},
			wantName:   "希灵帝国",
			wantAuthor: "远瞳",
		},
		{
			name:       "默认作者会被文件名里的作者覆盖",
			book:       model.Book{Filename: "《希灵帝国》作者：远瞳.txt", Author: "YSTYLE"},
			wantName:   "希灵帝国",
			wantAuthor: "远瞳",
		},
		{
			name:       "普通文件名只取文件名做书名",
			book:       model.Book{Filename: filepath.Join("dir", "我的书.txt")},
			wantName:   "我的书",
			wantAuthor: "",
		},
		{
			name:       "用户显式指定的书名和作者不被覆盖",
			book:       model.Book{Filename: "《希灵帝国》作者：远瞳.txt", Bookname: "自定义书名", Author: "自定义作者"},
			wantName:   "自定义书名",
			wantAuthor: "自定义作者",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			book := tt.book
			parseBookInfoFromFilename(&book)
			if book.Bookname != tt.wantName {
				t.Errorf("书名 = %q, 期望 %q", book.Bookname, tt.wantName)
			}
			if book.Author != tt.wantAuthor {
				t.Errorf("作者 = %q, 期望 %q", book.Author, tt.wantAuthor)
			}
		})
	}
}

// 回归测试:不指定 -out 时输出名默认取书名,而书名可能带 / : ? 这类
// 不能进文件名的字符,甚至 ".."。直接拼进输出路径的后果是
// 写不出文件、或者产物跑到另一个目录去。
func TestCheckSanitizesDerivedOutName(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		want     string
	}{
		{"Windows 非法字符替换成下划线", "《A:B*C》作者：某人.txt", "A_B_C"},
		{"路径分隔符不能变成子目录", "《a/b\\c》作者：某人.txt", `a_b_c`},
		{"纯点号不能逃出目录", "《..》作者：某人.txt", "book"},
		{"正常中文书名保持不变", "《希灵帝国》作者：远瞳.txt", "希灵帝国"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			book := &model.Book{Filename: tt.filename}
			if err := Check(testCtx, book, "test"); err != nil {
				t.Fatalf("Check 失败: %v", err)
			}
			if book.Out != tt.want {
				t.Errorf("Out = %q, 期望 %q", book.Out, tt.want)
			}
			if base := filepath.Base(book.Out); base != book.Out {
				t.Errorf("输出名不应包含目录成分: %q", book.Out)
			}
			if book.Bookname == "" {
				t.Error("元数据里的书名不应被输出名清洗影响")
			}
		})
	}
}

// 封面只是装饰,在线服务不可用时应该降级成无封面继续转换,
// 而不是让一本几百章的书白跑。以前这里直接 return err,离线就转不了书。
func TestCheckDegradesWhenOnlineCoverFails(t *testing.T) {
	old := genCover
	genCover = func(_ context.Context, _, _, _ string, _ int) (string, string, error) {
		return "", "", errors.New("封面服务不可用")
	}
	t.Cleanup(func() { genCover = old })

	book := &model.Book{Filename: "书.txt", Cover: "orly"}
	if err := Check(testCtx, book, "test"); err != nil {
		t.Fatalf("封面失败不该让整个转换失败: %v", err)
	}
	if book.Cover != "" {
		t.Errorf("降级后应不使用封面, 实际 Cover = %q", book.Cover)
	}
	if len(book.Warnings) != 1 || !strings.Contains(book.Warnings[0], "封面") {
		t.Errorf("降级必须留下提示, 实际 Warnings = %v", book.Warnings)
	}
}

// 取消是调用方主动停手,不能当成"封面服务坏了"静默降级。
func TestCheckPropagatesCancellationDuringCover(t *testing.T) {
	old := genCover
	genCover = func(ctx context.Context, _, _, _ string, _ int) (string, string, error) {
		<-ctx.Done()
		return "", "", ctx.Err()
	}
	t.Cleanup(func() { genCover = old })

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	book := &model.Book{Filename: "书.txt", Cover: "orly"}
	if err := Check(ctx, book, "test"); !errors.Is(err, context.Canceled) {
		t.Errorf("取消应原样传播, 实际: %v", err)
	}
	if len(book.Warnings) != 0 {
		t.Errorf("取消不是降级, 不该记提示: %v", book.Warnings)
	}
}

// 用户显式指定的封面找不到,十有八九是路径打错了,必须告知。
func TestCheckWarnsOnMissingExplicitCover(t *testing.T) {
	book := &model.Book{Filename: "书.txt", Cover: "确实不存在的封面.jpg"}
	if err := Check(testCtx, book, "test"); err != nil {
		t.Fatalf("Check 失败: %v", err)
	}
	if book.Cover != "" {
		t.Errorf("不存在的封面应降级为无封面, 实际 %q", book.Cover)
	}
	if len(book.Warnings) != 1 || !strings.Contains(book.Warnings[0], "确实不存在的封面.jpg") {
		t.Errorf("应提示是哪个封面找不到: %v", book.Warnings)
	}
}

// 默认的 cover.png 找不到是拖拽模式的常态,不能刷屏。
func TestCheckSilentlySkipsMissingDefaultCover(t *testing.T) {
	if _, err := os.Stat(model.DefaultCoverFile); err == nil {
		t.Skipf("工作目录下恰好有 %s, 无法验证静默降级", model.DefaultCoverFile)
	}
	book := &model.Book{Filename: "书.txt", Cover: model.DefaultCoverFile}
	if err := Check(testCtx, book, "test"); err != nil {
		t.Fatalf("Check 失败: %v", err)
	}
	if book.Cover != "" {
		t.Errorf("默认封面缺失应降级, 实际 %q", book.Cover)
	}
	if len(book.Warnings) != 0 {
		t.Errorf("默认封面缺失不该刷屏: %v", book.Warnings)
	}
}

// 回归测试:目录不存在时以前要把整本书解析完、跑到写盘那一步才失败,
// 拿到一句系统级的"找不到路径"。长书要白等几十秒。
func TestCheckFailsFastOnMissingOutputDir(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "确实不存在", "书")
	book := &model.Book{Filename: "书.txt", Out: missing}

	err := Check(testCtx, book, "test")
	if err == nil {
		t.Fatal("输出目录不存在时必须报错")
	}
	if !strings.Contains(err.Error(), "输出目录不存在") {
		t.Errorf("错误信息要说清哪里不对: %v", err)
	}
	if !strings.Contains(err.Error(), "确实不存在") {
		t.Errorf("错误信息里应带上那个目录: %v", err)
	}
}

// 输出名不带目录是常态(只传了个书名),不能被当成非法。
// -out 书.epub 的本意是产物叫 书.epub,不是 书.epub.epub。
// 不认识的后缀不能动:书名里带后缀是常事。
func TestCheckStripsDuplicatedFormatExtension(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"书.epub", "书"},
		{"书.MOBI", "书"},
		{"书.azw3", "书"},
		{"书.tar", "书.tar"},
		{"书", "书"},
		{"书.", "书."},
		{".epub", ".epub"}, // 去完就什么都不剩了
	} {
		book := &model.Book{Filename: "书.txt", Out: tc.in, Cover: "none"}
		if err := Check(testCtx, book, "test"); err != nil {
			t.Fatalf("Check(%q) 失败: %v", tc.in, err)
		}
		if book.Out != tc.want {
			t.Errorf("Out = %q, 期望 %q", book.Out, tc.want)
		}
	}
}

// 改了用户传进来的值就要说一声,不能默默改。
func TestCheckWarnsWhenOutExtensionStripped(t *testing.T) {
	book := &model.Book{Filename: "书.txt", Out: "书.epub", Cover: "none"}
	if err := Check(testCtx, book, "test"); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, w := range book.Warnings {
		if strings.Contains(w, "epub") {
			found = true
		}
	}
	if !found {
		t.Errorf("去重复后缀应留下提示, 实际 Warnings: %v", book.Warnings)
	}

	plain := &model.Book{Filename: "书.txt", Out: "书", Cover: "none"}
	if err := Check(testCtx, plain, "test"); err != nil {
		t.Fatal(err)
	}
	if len(plain.Warnings) != 0 {
		t.Errorf("没改动就不该有提示: %v", plain.Warnings)
	}
}

func TestCheckAcceptsBareOutputName(t *testing.T) {
	book := &model.Book{Filename: "书.txt", Out: "书"}
	if err := Check(testCtx, book, "test"); err != nil {
		t.Errorf("不带目录的输出名应该通过: %v", err)
	}
}

func TestCheckRejectsOutputDirThatIsAFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "我是一文件")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	book := &model.Book{Filename: "书.txt", Out: filepath.Join(file, "书")}

	if err := Check(testCtx, book, "test"); err == nil || !strings.Contains(err.Error(), "不是一个目录") {
		t.Errorf("输出目录是个文件时应报错, 实际: %v", err)
	}
}

func TestCompileRegexRejectsInvalidPatterns(t *testing.T) {
	tests := []struct {
		name       string
		book       model.Book
		wantSubstr string
	}{
		{"章节正则非法", model.Book{Match: "("}, "章节匹配规则"},
		{"卷正则非法", model.Book{VolumeMatch: "["}, "卷匹配规则"},
		{"排除正则非法", model.Book{ExclusionPattern: ")"}, "排除规则"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			book := tt.book
			err := compileRegex(&book)
			if err == nil {
				t.Fatal("非法正则必须返回错误,不能静默继续")
			}
			if !strings.Contains(err.Error(), tt.wantSubstr) {
				t.Errorf("错误信息应指明是哪条规则, 实际: %v", err)
			}
			if !strings.Contains(err.Error(), "error parsing regexp") {
				t.Errorf("应保留底层正则错误: %v", err)
			}
		})
	}
}

func TestCompileRegexEmptyMatchUsesDefault(t *testing.T) {
	book := model.Book{}
	if err := compileRegex(&book); err != nil {
		t.Fatalf("空 Match 应回落到默认规则: %v", err)
	}
	if book.Reg == nil {
		t.Fatal("章节正则未编译")
	}
	if book.Match != model.DefaultMatchTips {
		t.Errorf("Match = %q, 期望默认规则", book.Match)
	}
}

func TestCompileRegexExclusionDisabled(t *testing.T) {
	for _, pattern := range []string{"", "false"} {
		book := model.Book{ExclusionPattern: pattern}
		if err := compileRegex(&book); err != nil {
			t.Fatalf("排除规则 %q 应视为禁用: %v", pattern, err)
		}
		if book.ExclusionReg != nil {
			t.Errorf("排除规则 %q 应编译为 nil,实际非 nil", pattern)
		}
	}
}

func TestHandleCover(t *testing.T) {
	t.Run("none 表示不使用封面", func(t *testing.T) {
		book := model.Book{Cover: "none"}
		if err := handleCover(testCtx, &book); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if book.Cover != "" {
			t.Errorf("Cover = %q, 期望空字符串", book.Cover)
		}
	})

	t.Run("不存在的本地封面降级为无封面而不是报错", func(t *testing.T) {
		book := model.Book{Cover: filepath.Join(t.TempDir(), "nope.png")}
		if err := handleCover(testCtx, &book); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if book.Cover != "" {
			t.Errorf("Cover = %q, 期望空字符串", book.Cover)
		}
	})

	t.Run("存在的本地封面原样保留且不产生临时目录", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "cover.png")
		if err := os.WriteFile(path, []byte("fake"), 0o600); err != nil {
			t.Fatal(err)
		}
		book := model.Book{Cover: path}
		if err := handleCover(testCtx, &book); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if book.Cover != path {
			t.Errorf("Cover = %q, 期望 %q", book.Cover, path)
		}
		if book.CoverTempDir != "" {
			t.Errorf("用户自备封面不应产生临时目录: %q", book.CoverTempDir)
		}
	})
}
