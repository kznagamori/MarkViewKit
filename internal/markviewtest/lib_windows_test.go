package markviewtest

// Windows だけで使う準備。

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/kznagamori/MarkViewKit/internal/testenv"
)

const libPlatform = "windows"

// libSystemCommand は、Windows に付属するコマンドの絶対パスを返す。
func libSystemCommand(t testing.TB, name string) string {
	t.Helper()
	root := os.Getenv("SystemRoot")
	if root == "" {
		t.Fatal("環境変数 SystemRoot がない")
	}
	return filepath.Join(root, "System32", name)
}

// libOSTheme は、reg query で読んだ設定から、今の OS のテーマを返す。設定は変えない。
func libOSTheme(t testing.TB) string {
	t.Helper()
	const name = "AppsUseLightTheme"
	out, err := exec.Command(libSystemCommand(t, "reg.exe"), "query",
		`HKCU\Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, "/v", name).Output()
	if exit := (*exec.ExitError)(nil); errors.As(err, &exit) && exit.ExitCode() == 1 {
		return "light" // 値がない
	}
	if err != nil {
		t.Fatalf("reg query を実行できない: %v", err)
	}
	for line := range strings.Lines(string(out)) {
		f := strings.Fields(line)
		if len(f) != 3 || f[0] != name {
			continue
		}
		v, err := strconv.ParseUint(f[2], 0, 32)
		if err != nil {
			t.Fatalf("reg query の値を読めない: %q", line)
		}
		if v == 0 {
			return "dark"
		}
		return "light"
	}
	t.Fatalf("reg query の出力に %s がない:\n%s", name, out)
	return ""
}

// libLinkDir は、ジャンクションを作る。
func libLinkDir(t testing.TB, target, link string) {
	t.Helper()
	if out, err := exec.Command(libSystemCommand(t, "cmd.exe"), "/c", "mklink", "/J", link, target).CombinedOutput(); err != nil {
		t.Fatalf("ジャンクション %s → %s を作れない: %v\n%s", link, target, err, out)
	}
}

// libSharePath は、ローカルの絶対パスを、管理共有（\\localhost\C$ など）のパスに変える。
func libSharePath(path string) string {
	return `\\localhost\` + path[:1] + `$` + path[2:]
}

// libNeedShare は、管理共有を使えることを確かめる。
func libNeedShare(t testing.TB, path string) string {
	t.Helper()
	share := libSharePath(path)
	if _, err := os.Stat(share); err != nil {
		testenv.Missing(t, "管理共有を使えない: %v", err)
	}
	return share
}

// libVolumePath は、ローカルの絶対パスを \\?\Volume{…}\ の形に変える。
func libVolumePath(t testing.TB, path string) string {
	t.Helper()
	out, err := exec.Command(libSystemCommand(t, "mountvol.exe"), filepath.VolumeName(path)+`\`, "/L").Output()
	volume := strings.TrimSpace(string(out))
	if err != nil || !strings.HasPrefix(volume, `\\?\Volume{`) {
		t.Fatalf("ボリュームの名前を調べられない: %v\n%s", err, out)
	}
	return strings.TrimSuffix(volume, `\`) + path[2:]
}
