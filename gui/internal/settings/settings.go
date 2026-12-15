// Package settings 装图形界面的「值」:界面下拉与勾选的选项、它们与命令行
// 取值的双向换算、可编辑设置的纯值结构 Values、与 kafcli.Book / 记住的设置
// (Prefs)之间的映射。
//
// 这里全是普通 Go:不 import mygo,任何函数都不读信号,所以能用 go test
// 直接测。界面侧(gui 根包)只留视图、信号与装配。
package settings

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	kafcli "github.com/ystyle/kaf-cli"
)

// 界面里编码与语种的下拉取值。信号里存的是这些字面量,送给 kafcli 前再换成
// 命令行认的值——「自动」对应空字符串,交给核心库探测。
const (
	EncAuto     = "自动"
	EncUTF8     = "UTF-8"
	EncGB180    = "GB18030"
	EncGBK      = "GBK"
	EncBig5     = "Big5"
	LangZh      = "简体中文"
	LangZhTW    = "繁體中文"
	LangEnglish = "English"
)

// Encodings 是编码下拉的选项,顺序即显示顺序。
var Encodings = []string{EncAuto, EncUTF8, EncGB180, EncGBK, EncBig5}

// Langs 是语种下拉的选项。
var Langs = []string{LangZh, LangZhTW, LangEnglish}

// EncodingValue 把编码下拉的取值换成 -encoding 的值。
func EncodingValue(label string) string {
	if label == EncAuto {
		return ""
	}
	return strings.ToLower(label)
}

// LangValue 把语种下拉的取值换成 -lang 的值。
func LangValue(label string) string {
	switch label {
	case LangZhTW:
		return "zh-TW"
	case LangEnglish:
		return "en"
	default:
		return "zh"
	}
}

// FormatList 把三个勾选拼成 -format 的值,一个都没勾时仍产 epub。
func FormatList(epub, azw3, mobi bool) string {
	var picked []string
	if epub {
		picked = append(picked, "epub")
	}
	if azw3 {
		picked = append(picked, "azw3")
	}
	if mobi {
		picked = append(picked, "mobi")
	}
	if len(picked) == 0 {
		return "epub"
	}
	return strings.Join(picked, ",")
}

// 封面三种模式。下拉里存给人看的名字,递给 kafcli 的是 -cover 认的值。
const (
	CoverAuto  = "同目录 cover.png"
	CoverOrly  = "orly 色卡(联网)"
	CoverNone  = "不使用封面"
	OrlyRandom = "随机"
)

// Covers 是封面下拉的选项,顺序就是界面上的顺序。
var Covers = []string{CoverAuto, CoverOrly, CoverNone}

// CoverValue 把选项换成 -cover 的取值。图片不存在时核心库会自己退回到无封面。
func CoverValue(label string) string {
	switch label {
	case CoverOrly:
		return "orly"
	case CoverNone:
		return "none"
	default:
		return "cover.png"
	}
}

// CoverLabel 是反方向:把默认值换成下拉里那一行。
func CoverLabel(value string) string {
	switch value {
	case "orly", "gen":
		return CoverOrly
	case "", "none":
		return CoverNone
	default:
		return CoverAuto
	}
}

// OrlyIdxValue 把「随机」换成 -1(kafcli 里 -1 就是随机),其余直接转数字。
func OrlyIdxValue(label string) int {
	n, err := strconv.Atoi(strings.TrimSpace(label))
	if err != nil || label == OrlyRandom {
		return -1
	}
	return n
}

// OrlyIdxLabel 是反方向:把 Book 里的编号换成下拉里那一行。
func OrlyIdxLabel(idx int) string {
	if idx < 0 {
		return OrlyRandom
	}
	return strconv.Itoa(idx)
}

// OrlyIdxs 是图案编号下拉:随机 + 0..41。
func OrlyIdxs() []string {
	opts := make([]string, 0, 42)
	opts = append(opts, OrlyRandom)
	for i := range 42 {
		opts = append(opts, strconv.Itoa(i))
	}
	return opts
}

// Aligns 直接拿命令行的取值当选项,少一层翻译。
var Aligns = []string{"left", "center", "right"}

// Indents 是段落缩进字数(0..6)。真正的默认值只有一个 2,这里给几个常用值。
func Indents() []string {
	opts := make([]string, 0, 7)
	for i := range 7 {
		opts = append(opts, strconv.Itoa(i))
	}
	return opts
}

// orDefault 在格子里没东西时退回默认值。
func orDefault(value, fallback string) string {
	if v := strings.TrimSpace(value); v != "" {
		return v
	}
	return fallback
}

// uintOr 把下拉里的数字转成 uint,转不了就用默认值。
func uintOr(value string, fallback uint) uint {
	n, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || n < 0 {
		return fallback
	}
	return uint(n)
}

// FileExists 看这个路径是不是一个可读的文件(不是文件夹)。
func FileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// AbsPath 把拖进来的相对路径补成绝对路径,好让队列能分辨同一个文件的
// 两种写法。补不出来的原样留着,核心库会给出它自己的报错。
func AbsPath(path string) string {
	if abs, err := filepath.Abs(path); err == nil {
		return abs
	}
	return path
}

// NewBook 按 txt 路径建一份带默认值的 Book,默认值与 CLI 共用 kafcli.SetDefault。
func NewBook(path string) *kafcli.Book {
	book := &kafcli.Book{Filename: path}
	kafcli.SetDefault(book)
	return book
}
