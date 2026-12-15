package settings

// PrefsKey 是这份设置在偏好文件里的键。
const PrefsKey = "book-defaults"

// Prefs 是「下一本新书默认长什么样」:输出目录、格式、语种、编码、章节规则与
// 排版参数。
//
// 不记书名、作者和 txt 路径——每本书都不一样,记下来只会把上一本的书名盖到
// 下一本上。也不记本地封面图与 CSS 文件的路径:那是别人电脑上的绝对路径,
// 重开之后十有八九不存在,最坏的情况是把上一本的封面塞给这一本。
//
// json tag 必须与偏好文件里既有的字段名逐字一致:磁盘上已经存着老文件,
// 改了名字用户的设置就丢了。
type Prefs struct {
	OutDir   string `json:"outDir"`
	Lang     string `json:"lang"`
	Encoding string `json:"encoding"`

	Epub bool `json:"epub"`
	Azw3 bool `json:"azw3"`
	Mobi bool `json:"mobi"`

	Match    string `json:"match"`
	VolMatch string `json:"volMatch"`
	Exclude  string `json:"exclude"`
	Unknown  string `json:"unknown"`
	Separate bool   `json:"separate"`
	Tips     bool   `json:"tips"`

	Cover      string `json:"cover"`
	OrlyColor  string `json:"orlyColor"`
	OrlyIdx    string `json:"orlyIdx"`
	Align      string `json:"align"`
	Indent     string `json:"indent"`
	Bottom     string `json:"bottom"`
	LineHeight string `json:"lineHeight"`
	TitleSize  string `json:"titleSize"`
}

// Prefs 从这份值里抄出可以复用的那部分(旧 queueItem.prefsValue)。
func (v Values) Prefs() Prefs {
	return Prefs{
		OutDir:     v.Out,
		Lang:       v.Lang,
		Encoding:   v.Encoding,
		Epub:       v.Epub,
		Azw3:       v.Azw3,
		Mobi:       v.Mobi,
		Match:      v.Match,
		VolMatch:   v.VolMatch,
		Exclude:    v.Exclude,
		Unknown:    v.Unknown,
		Separate:   v.Separate,
		Tips:       v.Tips,
		Cover:      v.Cover,
		OrlyColor:  v.OrlyColor,
		OrlyIdx:    v.OrlyIdx,
		Align:      v.Align,
		Indent:     v.Indent,
		Bottom:     v.Bottom,
		LineHeight: v.LineHeight,
		TitleSize:  v.TitleSize,
	}
}

// ApplyPrefs 把记住的设置盖到这份值上。
//
// 空串一律跳过:界面上空的意思是「沿用默认」,盖下去就把默认值抹成了空。
// 布尔项不跳过——它们没有「空」这个状态,记下来是什么就是什么。
// 旧版直接改信号(旧 applyPrefs),这里改成纯值,写回信号由界面侧完成。
func ApplyPrefs(v Values, p Prefs) Values {
	pick := func(dst *string, value string) {
		if value != "" {
			*dst = value
		}
	}
	pick(&v.Out, p.OutDir)
	pick(&v.Lang, p.Lang)
	pick(&v.Encoding, p.Encoding)
	pick(&v.Match, p.Match)
	pick(&v.VolMatch, p.VolMatch)
	pick(&v.Exclude, p.Exclude)
	pick(&v.Unknown, p.Unknown)
	pick(&v.Cover, p.Cover)
	pick(&v.OrlyColor, p.OrlyColor)
	pick(&v.OrlyIdx, p.OrlyIdx)
	pick(&v.Align, p.Align)
	pick(&v.Indent, p.Indent)
	pick(&v.Bottom, p.Bottom)
	pick(&v.LineHeight, p.LineHeight)
	pick(&v.TitleSize, p.TitleSize)

	v.Epub = p.Epub
	v.Azw3 = p.Azw3
	v.Mobi = p.Mobi
	v.Separate = p.Separate
	v.Tips = p.Tips
	return v
}
