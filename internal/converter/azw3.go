package converter

import (
	"bytes"
	"context"
	"fmt"
	"image"
	_ "image/jpeg" // azw3 封面支持 jpg
	_ "image/png"  // 和 png
	"math/rand"
	"os"
	"time"

	"github.com/leotaku/mobi"
	"github.com/leotaku/mobi/pdb"
	"golang.org/x/text/language"

	"github.com/ystyle/kaf-cli/internal/model"
)

// azw3TitleEnd 是章节标题的闭合标签。
const azw3TitleEnd = "</h3>"

// Azw3Converter 生成 azw3 格式。
// 标题与正文样式由 style.Options 推导,转换器本身不需要配置。
type Azw3Converter struct{}

// NewAzw3Converter 返回一个 azw3 转换器。
func NewAzw3Converter() *Azw3Converter { return &Azw3Converter{} }

// wrapTitle 生成一个章节的正文:标题标签(已套用样式) + 标题 + 内容。
// 标题要转义:这里直接拼 HTML。mobi.Chapter.Title 那个字段只进目录标签,
// 保持原文,两边各取所需。
func wrapTitle(titleTag, title, content string) string {
	var buff bytes.Buffer
	buff.WriteString(titleTag)
	buff.WriteString(escapeHTMLText(title))
	buff.WriteString(azw3TitleEnd)
	buff.WriteString(content)
	return buff.String()
}

// Build 生成 azw3 文件。章节数超过 chunks 大小时会拆成多个文件。
// 进度信息写到 book.Printer,ctx 取消时写完当前分卷就退出。
func (convert Azw3Converter) Build(ctx context.Context, book model.Book) error {
	p := book.Progress()
	p.Println("使用第三方库生成azw3, 不保证所有样式都能正常显示")
	p.Println("正在生成azw3...")
	start := time.Now()

	lang, err := language.Parse(book.Lang)
	if err != nil {
		return fmt.Errorf("语言标签无效(%s): %w", book.Lang, err)
	}

	options := styleOptions(book)
	// 先套用样式模板再拼接用户自定义 CSS,避免用户 CSS 里的 % 被当成格式动词。
	css, err := options.Finalize(options.Azw3CSS())
	if err != nil {
		return err
	}
	titleTag := options.Azw3TitleTag()

	cover, err := loadCover(book.Cover)
	if err != nil {
		return err
	}

	chunks := SectionSliceChunk(book.SectionList, Azw3ChunksSize)
	for i, chunk := range chunks {
		if err := checkCancel(ctx); err != nil {
			return err
		}
		title := fmt.Sprintf("%s_%d", book.Bookname, i+1)
		filename := fmt.Sprintf("%s_%d.azw3", book.Out, i+1)
		if len(chunks) == 1 {
			title = book.Bookname
			filename = book.Out + ".azw3"
		}

		mb := mobi.Book{
			Title:       title,
			Authors:     []string{book.Author},
			CreatedDate: time.Now(),
			Chapters:    make([]mobi.Chapter, 0, len(chunk)),
			Language:    lang,
			UniqueID:    rand.Uint32(),
			CSSFlows:    []string{css},
			CoverImage:  cover,
		}
		for _, section := range chunk {
			mb.Chapters = append(mb.Chapters, mobi.Chapter{
				Title:  section.Title,
				Chunks: mobi.Chunks(wrapTitle(titleTag, section.Title, section.Content)),
			})
			for _, subsection := range section.Sections {
				mb.Chapters = append(mb.Chapters, mobi.Chapter{
					Title:  subsection.Title,
					Chunks: mobi.Chunks(wrapTitle(titleTag, subsection.Title, subsection.Content)),
				})
			}
		}

		// Convert book to PalmDB database and write it out.
		if err := writePalmDB(filename, mb.Realize()); err != nil {
			return err
		}
	}

	p.Println("生成azw3电子书耗时:", time.Since(start))
	return nil
}

// Azw3ChunksSize 是单个 azw3 文件允许的最大章节数,超出后拆成
// out_1.azw3 / out_2.azw3 ……导出是为了让调用方(例如 mcp 负贵把产物
// 路径报给用户)能算出同样的文件名,不用拷一份常量各自漂移。
const Azw3ChunksSize = 2000

// loadCover 解码封面图片,未配置封面时返回 nil。
func loadCover(cover string) (img image.Image, err error) {
	if cover == "" {
		return nil, nil
	}
	f, err := os.Open(cover)
	if err != nil {
		return nil, fmt.Errorf("添加封面失败: %w", err)
	}
	defer func() {
		// 已有错误时不另报关闭失败,避免遮道真正的错误。
		if cerr := f.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("关闭封面文件失败: %w", cerr)
		}
	}()
	img, _, err = image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("添加封面失败: %w", err)
	}
	return img, nil
}

// writePalmDB 把转换结果写入文件,并确保句柄关闭。
func writePalmDB(filename string, db pdb.Database) error {
	f, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("创建文件失败(%s): %w", filename, err)
	}
	werr := db.Write(f)
	if cerr := f.Close(); cerr != nil && werr == nil {
		werr = fmt.Errorf("关闭文件失败(%s): %w", filename, cerr)
	}
	if werr != nil {
		return fmt.Errorf("保存失败(%s): %w", filename, werr)
	}
	return nil
}

// SectionSliceChunk 按 size 拆分章节列表。
func SectionSliceChunk(s []model.Section, size int) [][]model.Section {
	if size < 1 {
		// size 不为正时下面的循环永远不会推进,会死循环。
		return [][]model.Section{s}
	}
	var ret [][]model.Section
	for size < len(s) {
		// s[:size:size] 表示 len 为 size,cap 也为 size,第二个冒号后的 size 表示 cap
		s, ret = s[size:], append(ret, s[:size:size])
	}
	ret = append(ret, s)
	return ret
}
