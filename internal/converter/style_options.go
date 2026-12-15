package converter

import (
	"github.com/ystyle/kaf-cli/internal/model"
	"github.com/ystyle/kaf-cli/internal/style"
)

// styleOptions 把 Book 上的样式字段映射成 style.Options,供各格式转换器组装 CSS。
//
// 原来它是 model.Book 的方法,但那会让依赖底层的 model 反向依赖 style 包;
// 映射本身就是"写电子书"的关注点,放在转换器这一层更贴合分层方向。
func styleOptions(book model.Book) style.Options {
	return style.Options{
		Align:         book.Align,
		Bottom:        book.Bottom,
		Indent:        book.Indent,
		TitleSize:     book.TitleSize,
		LineHeight:    book.LineHeight,
		CustomCSS:     book.CustomCSS,
		CustomCSSFile: book.CustomCSSFile,
	}
}
