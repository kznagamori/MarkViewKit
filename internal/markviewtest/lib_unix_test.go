//go:build !windows

package markviewtest

// macOS と Linux で使う準備。OS の設定を調べるコマンドを、代わりのものに置き換える。

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// libCommand は、代わりのコマンドを置いたフォルダー。
type libCommand struct{ dir string }

// libNewCommand は、OS の設定を調べるコマンドの代わりを作り、PATH をそのフォルダーだけにする。呼ばれるたびに、引数を
// calls に1行で書く。続く動作は body（シェルの組み込みの命令だけで書く）で決める。
func libNewCommand(t testing.TB, body string) *libCommand {
	t.Helper()
	c := &libCommand{dir: t.TempDir()}
	script := "#!/bin/sh\ndir='" + c.dir + "'\necho \"$*\" >> \"$dir/calls\"\n" + body
	if err := os.WriteFile(filepath.Join(c.dir, libThemeCommand), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", c.dir)
	return c
}

// libThemeBody は、本物と同じ引数で呼ばれたら、set で決めた値を出力し、値がなければ終了コード 1 で終わる。
const libThemeBody = libThemeKey + `
[ -f "$dir/$key" ] || { echo 'no such key' >&2; exit 1; }
IFS= read -r value < "$dir/$key"
printf '%s\n' "$value"
`

// set は、コマンドが出力する値を入れ替える。
func (c *libCommand) set(t testing.TB, values map[string]string) {
	t.Helper()
	for _, key := range libThemeKeys {
		p := filepath.Join(c.dir, key)
		v, ok := values[key]
		if !ok {
			if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			continue
		}
		if err := os.WriteFile(p, []byte(v+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// calls は、コマンドが呼ばれた回数を返す。
func (c *libCommand) calls(t testing.TB) int {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(c.dir, "calls"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return strings.Count(string(data), "\n")
}

// libOSTheme は、OS の設定を dark と答える代わりのコマンドを使わせ、そのテーマを返す。
func libOSTheme(t testing.TB) string {
	t.Helper()
	libNewCommand(t, libThemeBody).set(t, libDarkOutput)
	return "dark"
}

// libLinkDir は、フォルダーへのシンボリックリンクを作る。
func libLinkDir(t testing.TB, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
}
