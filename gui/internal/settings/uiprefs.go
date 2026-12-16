package settings

// 界面语言(uiLang)单独一个 prefs.json 键,与 PrefsKey 那坨「书籍默认值」
// 分开存。两个原因:
//   - rememberPrefs 整包写 PrefsKey,若 uiLang 塞在 Prefs 里,写书籍默认值
//     时会把它抹掉(Prefs 结构体里没有这个字段);
//   - 界面语言是应用级偏好,不随书籍走,语义上也不该进书籍默认值。
//
// 这里只存字符串;auto|zh|en 的解析在 gui/internal/i18n,保持本包不依赖它。

// UILangKey 是界面语言在 prefs.json 里的键。
const UILangKey = "uiLang"

// uiLangAuto/uiLangZh/uiLangEn 是 uiLang 的合法存储值。
const (
	uiLangAuto = "auto"
	uiLangZh   = "zh"
	uiLangEn   = "en"
)

// Store 是本包需要的读写口;gui 主包的 prefStore(pluginStore)满足它。
type Store interface {
	Get(key string, v any) bool
	Set(key string, v any) error
}

// LoadUILang 读界面语言。没接存储、旧文件缺键、值非法,一律回 "auto"
// (向后兼容:升级前的 prefs.json 里没有这个键)。
func LoadUILang(store Store) string {
	if store == nil {
		return uiLangAuto
	}
	var s string
	if !store.Get(UILangKey, &s) {
		return uiLangAuto
	}
	switch s {
	case uiLangZh, uiLangEn:
		return s
	default:
		return uiLangAuto
	}
}

// SaveUILang 写界面语言。没接存储(单元测试)就什么都不做。
func SaveUILang(store Store, code string) error {
	if store == nil {
		return nil
	}
	return store.Set(UILangKey, code)
}
