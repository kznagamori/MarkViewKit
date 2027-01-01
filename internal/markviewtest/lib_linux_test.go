package markviewtest

const (
	libPlatform     = "linux"
	libThemeCommand = "gsettings"

	// libThemeKey は、引数を確かめ、調べる項目を key に入れる。
	libThemeKey = `[ "$1 $2" = "get org.gnome.desktop.interface" ] || exit 1
key="$3"`
)

var (
	libThemeKeys   = []string{"color-scheme", "gtk-theme"}
	libDarkOutput  = map[string]string{"color-scheme": "'prefer-dark'"}
	libLightOutput = map[string]string{"color-scheme": "'prefer-light'"}

	// libThemeCases は、T-44 の表の Linux の行。
	libThemeCases = []libThemeCase{
		{"color-scheme が prefer-dark", map[string]string{"color-scheme": "'prefer-dark'"}, "dark"},
		{"color-scheme が prefer-light で gtk-theme が Adwaita-dark", map[string]string{"color-scheme": "'prefer-light'", "gtk-theme": "'Adwaita-dark'"}, "light"},
		{"color-scheme が default で gtk-theme が Adwaita-dark", map[string]string{"color-scheme": "'default'", "gtk-theme": "'Adwaita-dark'"}, "dark"},
		{"color-scheme が default で gtk-theme が Adwaita", map[string]string{"color-scheme": "'default'", "gtk-theme": "'Adwaita'"}, "light"},
	}
)
