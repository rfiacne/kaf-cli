package converter

import (
	"context"
	"fmt"
	"time"

	"github.com/766b/mobi"

	"github.com/ystyle/kaf-cli/internal/model"
	"github.com/ystyle/kaf-cli/internal/utils"
)

// MobiConverter 用第三方库直接生成 mobi,仅在找不到 kindlegen 时作为回退方案。
type MobiConverter struct{}

// NewMobiConverter 返回一个 mobi 回退转换器。
func NewMobiConverter() *MobiConverter { return &MobiConverter{} }

// Build 生成 mobi 文件。进度信息写到 book.Printer。
//
// 已知限制:github.com/766b/mobi 的 Write 方法不返回错误,
// 写盘失败无法在这里感知,因此首选路径始终是 kindlegen。
func (convert MobiConverter) Build(ctx context.Context, book model.Book) error {
	p := book.Progress()
	p.Println("使用第三方库生成mobi, 不保证所有样式都能正常显示")
	p.Println("正在生成mobi...")
	start := time.Now()

	m, err := mobi.NewWriter(book.Out + ".mobi")
	if err != nil {
		return fmt.Errorf("创建mobi文件失败: %w", err)
	}
	m.Title(book.Bookname)
	m.Compression(mobi.CompressionNone)

	if book.Cover != "" {
		exists, err := utils.IsExists(book.Cover)
		if err != nil {
			return fmt.Errorf("检查封面文件失败: %w", err)
		}
		if !exists {
			return fmt.Errorf("封面文件不存在: %s", book.Cover)
		}
		if err := addMobiCover(m, book.Cover); err != nil {
			return err
		}
	}

	m.NewExthRecord(mobi.EXTH_DOCTYPE, "EBOK")
	m.NewExthRecord(mobi.EXTH_AUTHOR, book.Author)
	for i, section := range book.SectionList {
		if i%128 == 0 {
			if err := checkCancel(ctx); err != nil {
				return err
			}
		}
		// 标题在这里转义:766b/mobi 把同一个 Title 字段直接拼进 <h1>(不转义),
		// 同时拿它做 CNCX 目录标签。一个字段两种用途,只能保一边:
		// 保 HTML 合法(不转义会产出不合法文件),代价是标题含 <>& 时目录标签会显示实体。
		m.NewChapter(escapeHTMLText(section.Title), []byte(section.Content))
		for _, subsection := range section.Sections {
			m.NewChapter(escapeHTMLText(subsection.Title), []byte(subsection.Content))
		}
	}
	// 库内部写失败是 panic(err),这里收敛成 error。
	if err := panicToError("写入mobi失败", m.Write); err != nil {
		return err
	}

	p.Println("生成mobi电子书耗时:", time.Since(start))
	return nil
}

// panicToError 执行 fn,把第三方 mobi 库抛出的 panic 收敛成 error。
//
// 这个库多处用 panic 代替返回错误:读不到封面、写盘失败都是 panic(err),
// 而 Write 本身不返回错误。不收敛的话磁盘满这类故障会让命令行喷一段栈,
// 或者把 mcp 服务进程直接打死,而不是让这一次转换失败并给出原因。
func panicToError(op string, fn func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%s: %v", op, r)
		}
	}()
	fn()
	return nil
}

// addMobiCover 添加封面。第三方库读不到封面文件时直接 panic 而不是返回错误,
// 这里把 panic 收敛成 error,避免一个坏封面杀掉整个进程。
func addMobiCover(m *mobi.MobiWriter, cover string) error {
	return panicToError(fmt.Sprintf("添加封面失败(%s)", cover), func() {
		m.AddCover(cover, cover)
	})
}
