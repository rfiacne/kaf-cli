package converter

import (
	"testing"

	"github.com/ystyle/kaf-cli/internal/model"
)

func TestStyleOptions(t *testing.T) {
	book := model.Book{
		Align:         "left",
		Bottom:        "2em",
		Indent:        4,
		TitleSize:     "2.2",
		LineHeight:    "1.6rem",
		CustomCSS:     ".a{}",
		CustomCSSFile: "/tmp/a.css",
	}
	o := styleOptions(book)
	if o.Align != "left" || o.Bottom != "2em" || o.Indent != 4 ||
		o.TitleSize != "2.2" || o.LineHeight != "1.6rem" ||
		o.CustomCSS != ".a{}" || o.CustomCSSFile != "/tmp/a.css" {
		t.Errorf("styleOptions 漏传字段: %+v", o)
	}
}
