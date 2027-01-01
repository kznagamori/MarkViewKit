package markviewtest

const (
	libPlatform     = "darwin"
	libThemeCommand = "defaults"

	// libThemeKey は、引数を確かめ、調べる項目を key に入れる。
	libThemeKey = `[ "$*" = "read -g AppleInterfaceStyle" ] || exit 1
key=AppleInterfaceStyle`
)

var (
	libThemeKeys   = []string{"AppleInterfaceStyle"}
	libDarkOutput  = map[string]string{"AppleInterfaceStyle": "Dark"}
	libLightOutput = map[string]string{} // 値がなく、終了コード 1

	// libThemeCases は、T-44 の表の macOS の行。
	libThemeCases = []libThemeCase{
		{"Dark", map[string]string{"AppleInterfaceStyle": "Dark"}, "dark"},
		{"値がなく終了コード 1", map[string]string{}, "light"},
		{"Light", map[string]string{"AppleInterfaceStyle": "Light"}, "light"},
	}
)
