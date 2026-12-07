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
	p := book.Printer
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
		m.NewChapter(section.Title, []byte(section.Content))
		for _, subsection := range section.Sections {
			m.NewChapter(subsection.Title, []byte(subsection.Content))
		}
	}
	m.Write()

	p.Println("生成mobi电子书耗时:", time.Since(start))
	return nil
}

// addMobiCover 添加封面。第三方库读不到封面文件时直接 panic 而不是返回错误,
// 这里把 panic 收敛成 error,避免一个坏封面杀掉整个进程。
func addMobiCover(m *mobi.MobiWriter, cover string) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("添加封面失败(%s): %v", cover, r)
		}
	}()
	m.AddCover(cover, cover)
	return nil
}
