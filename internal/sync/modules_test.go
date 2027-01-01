package sync

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"maps"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// goModule は、検証用の配布元に置く Go のパッケージ。
type goModule struct {
	path, version string
	files         map[string]string
}

// testModules は、配布元に置くもの。direct と indirect には、新しい版も置く。
func testModules() []goModule {
	mod := func(path, version, requires, code string) goModule {
		gomod := "module " + path + "\n\ngo 1.24\n"
		if requires != "" {
			gomod += "\nrequire " + requires + "\n"
		}
		name := path[strings.LastIndexByte(path, '/')+1:]
		return goModule{path, version, map[string]string{
			"go.mod": gomod, name + ".go": code, "LICENSE": mitLicense("The " + name + " authors"),
		}}
	}
	direct := "// Package direct は、直接使うパッケージ。\npackage direct\n\nimport \"example.com/indirect\"\n\n// Join は、2つの文字列をつなぐ。\nfunc Join(a, b string) string { return indirect.Trim(a) + b }\n"
	indirect := "// Package indirect は、間接的に使うパッケージ。\npackage indirect\n\n// Trim は、何もしない。\nfunc Trim(s string) string { return s }\n"
	winonly := "// Package winonly は、Windows だけで使うパッケージ。\npackage winonly\n\n// Name は、名前を返す。\nfunc Name() string { return \"windows\" }\n"
	unknown := mod("example.com/unknown", "v1.0.0", "", "// Package unknown は、ライセンスの種類が分からない。\npackage unknown\n\n// Name は、名前を返す。\nfunc Name() string { return \"unknown\" }\n")
	unknown.files["LICENSE"] = "Copyright (c) 2020 The unknown authors\nAll rights reserved.\n"
	gpl := mod("example.com/gpl", "v1.0.0", "", "// Package gpl は、許容しないライセンスのパッケージ。\npackage gpl\n\n// Name は、名前を返す。\nfunc Name() string { return \"gpl\" }\n")
	gpl.files["LICENSE"] = "SPDX-License-Identifier: GPL-3.0-only\n\nCopyright (c) 2020 The gpl authors\n"
	wails := mod("github.com/wailsapp/wails/v2", "v2.15.0", "", "")
	delete(wails.files, "v2.go")
	wails.files["pkg/runtime/runtime.go"] = "// Package runtime は、Wails の代わり。\npackage runtime\n\n// Name は、名前を返す。\nfunc Name() string { return \"wails\" }\n"
	return []goModule{
		mod("example.com/direct", "v1.2.0", "example.com/indirect v1.0.0", direct),
		mod("example.com/direct", "v1.3.0", "example.com/indirect v1.4.0", direct),
		mod("example.com/indirect", "v1.0.0", "", indirect),
		mod("example.com/indirect", "v1.1.0", "", indirect),
		mod("example.com/indirect", "v1.4.0", "", indirect),
		mod("example.com/winonly", "v1.0.3", "", winonly),
		mod("example.com/unused", "v1.5.0", "", "// Package unused は、使わないパッケージ。\npackage unused\n"),
		unknown, gpl, wails,
	}
}

// hash1 は、go.sum に書くハッシュ（h1:）を計算する。
func hash1(files map[string]string) string {
	h := sha256.New()
	for _, name := range slices.Sorted(maps.Keys(files)) {
		fmt.Fprintf(h, "%x  %s\n", sha256.Sum256([]byte(files[name])), name)
	}
	return "h1:" + base64.StdEncoding.EncodeToString(h.Sum(nil))
}

// goSum は、配布元のすべてのパッケージの go.sum を作る。
func goSum() string {
	var b strings.Builder
	for _, m := range testModules() {
		zipped := map[string]string{}
		for name, data := range m.files {
			zipped[m.path+"@"+m.version+"/"+name] = data
		}
		fmt.Fprintf(&b, "%s %s %s\n", m.path, m.version, hash1(zipped))
		fmt.Fprintf(&b, "%s %s/go.mod %s\n", m.path, m.version, hash1(map[string]string{"go.mod": m.files["go.mod"]}))
	}
	return b.String()
}

// unsetenv は、環境変数を、テストの間だけない状態にする。
func unsetenv(t *testing.T, name string) {
	t.Helper()
	t.Setenv(name, "") // 終わりに元へ戻すため
	if err := os.Unsetenv(name); err != nil {
		t.Fatal(err)
	}
}

// useGoProxy は、go コマンドが一時フォルダーの配布元とキャッシュだけを使うようにする。
// 環境変数を変えるので、呼んだテスト自体は並列にできない（中の t.Run は並列にできる）。
func useGoProxy(t *testing.T) {
	t.Helper()
	proxy := t.TempDir()
	lists := map[string]string{}
	for _, m := range testModules() {
		dir := filepath.Join(proxy, filepath.FromSlash(m.path), "@v")
		lists[filepath.Join(dir, "list")] += m.version + "\n"
		writeFile(t, filepath.Join(dir, m.version+".info"), []byte(`{"Version":"`+m.version+`","Time":"2026-01-01T00:00:00Z"}`))
		writeFile(t, filepath.Join(dir, m.version+".mod"), []byte(m.files["go.mod"]))
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		for _, name := range slices.Sorted(maps.Keys(m.files)) {
			w, err := zw.Create(m.path + "@" + m.version + "/" + name)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := w.Write([]byte(m.files[name])); err != nil {
				t.Fatal(err)
			}
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(dir, m.version+".zip"), buf.Bytes())
	}
	for path, text := range lists {
		writeFile(t, path, []byte(text))
	}
	path := filepath.ToSlash(proxy)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	setGoEnv(t, (&url.URL{Scheme: "file", Path: path}).String())
}

// setGoEnv は、go コマンドの環境変数を、配布元 proxy と、空の一時のキャッシュに向ける。
func setGoEnv(t *testing.T, proxy string) {
	t.Helper()
	for _, name := range []string{
		"GOFLAGS", "GOOS", "GOARCH", "CGO_ENABLED", "GOWORK", "GOTMPDIR",
		"GOPRIVATE", "GONOPROXY", "GONOSUMDB", "GOINSECURE", "GITHUB_TOKEN",
	} {
		unsetenv(t, name)
	}
	cache := t.TempDir()
	t.Setenv("GOENV", "off")
	t.Setenv("GOPROXY", proxy)
	t.Setenv("GOSUMDB", "off")
	t.Setenv("GOTOOLCHAIN", "local")
	t.Setenv("GOMODCACHE", cache)
	// 中のファイルは読み取り専用なので、go コマンドで消す。
	env := os.Environ()
	t.Cleanup(func() {
		cmd := exec.Command("go", "clean", "-modcache")
		cmd.Dir, cmd.Env = os.TempDir(), env
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("go clean -modcache: %v\n%s", err, out)
		}
	})
}

// runGo は、今の環境変数のまま go コマンドを実行する。
func runGo(dir string, args ...string) (string, error) {
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// mustGo は、go コマンドの成功を確かめ、出力を返す。
func mustGo(t testing.TB, dir string, args ...string) string {
	t.Helper()
	out, err := runGo(dir, args...)
	if err != nil {
		t.Fatalf("go %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return out
}
