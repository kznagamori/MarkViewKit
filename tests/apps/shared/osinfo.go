package shared

import (
	"context"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

func output(name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).Output()
	return strings.TrimSpace(string(out)), err
}

// osTheme は、生成ライブラリとは別の方法で、OS のテーマを読む（T-103）。読めなければ light とする。
func osTheme() string {
	switch runtime.GOOS {
	case "windows":
		out, err := output("reg", "query", `HKCU\Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, "/v", "AppsUseLightTheme")
		if err == nil && strings.HasSuffix(out, "0x0") {
			return "dark"
		}
	case "darwin":
		if out, err := output("defaults", "read", "-g", "AppleInterfaceStyle"); err == nil && out == "Dark" {
			return "dark"
		}
	default:
		scheme, err := output("gsettings", "get", "org.gnome.desktop.interface", "color-scheme")
		if err == nil && scheme != "'default'" {
			if scheme == "'prefer-dark'" {
				return "dark"
			}
			return "light"
		}
		if theme, err := output("gsettings", "get", "org.gnome.desktop.interface", "gtk-theme"); err == nil &&
			strings.HasSuffix(strings.Trim(theme, "'"), "-dark") {
			return "dark"
		}
	}
	return "light"
}

// osName は、OS の名前と版を返す。分からない部分は省く。
func osName() string {
	var out string
	switch runtime.GOOS {
	case "windows":
		out, _ = output("cmd", "/c", "ver")
	case "darwin":
		out, _ = output("sw_vers", "-productVersion")
	default:
		out, _ = output("uname", "-sr")
	}
	return strings.TrimSpace(runtime.GOOS + " " + out)
}

func osArch() string { return runtime.GOARCH }
