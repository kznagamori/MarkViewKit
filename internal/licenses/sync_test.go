package licenses_test

// このファイルは、mvksync を最後まで動かして確かめる、ライセンスの走査のテスト（T-89、T-94）を持つ。

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io/fs"
	"maps"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/kznagamori/MarkViewKit/internal/githubtest"
	"github.com/kznagamori/MarkViewKit/internal/sync"
)

const syncTag = "v1.2.0"

// goModule は、検証用の配布元に置く Go のパッケージ。
type goModule struct {
	path, version string
	requires      string            // go.mod に書く依存先（「パス 版」）。なければ空
	imports       string            // 使うパッケージ。なければ空
	files         map[string]string // ライセンスの文書
}

// name は、パッケージの名前を返す。
func (m goModule) name() string { return m.path[strings.LastIndexByte(m.path, '/')+1:] }

func (m goModule) gomod() string {
	text := "module " + m.path + "\n\ngo 1.24\n"
	if m.requires != "" {
		text += "\nrequire " + m.requires + "\n"
	}
	return text
}

// contents は、モジュールのすべてのファイルを返す。
func (m goModule) contents() map[string]string {
	code := "// Package " + m.name() + " は、検証用のパッケージ。\npackage " + m.name() + "\n"
	if m.imports != "" {
		code += "\nimport _ \"" + m.imports + "\"\n"
	}
	files := map[string]string{"go.mod": m.gomod(), m.name() + ".go": code + "\n// Name は、名前を返す。\nfunc Name() string { return \"" + m.name() + "\" }\n"}
	maps.Copy(files, m.files)
	return files
}

// hash1 は、go.sum に書くハッシュ（h1:）を計算する。
func hash1(files map[string]string) string {
	h := sha256.New()
	for _, name := range slices.Sorted(maps.Keys(files)) {
		fmt.Fprintf(h, "%x  %s\n", sha256.Sum256([]byte(files[name])), name)
	}
	return "h1:" + base64.StdEncoding.EncodeToString(h.Sum(nil))
}

// goSum は、modules のすべてを書いた go.sum を作る。
func goSum(modules []goModule) string {
	var b strings.Builder
	for _, m := range modules {
		zipped := map[string]string{}
		for name, data := range m.contents() {
			zipped[m.path+"@"+m.version+"/"+name] = data
		}
		fmt.Fprintf(&b, "%s %s %s\n", m.path, m.version, hash1(zipped))
		fmt.Fprintf(&b, "%s %s/go.mod %s\n", m.path, m.version, hash1(map[string]string{"go.mod": m.gomod()}))
	}
	return b.String()
}

// writeFiles は、files（/ 区切りのパスと内容）を dir の下に書く。
func writeFiles(t testing.TB, dir string, files map[string]string) {
	t.Helper()
	for name, data := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// useProxy は、go コマンドが、modules だけを置いた一時の配布元と、一時のキャッシュを使うようにする。
func useProxy(t *testing.T, modules []goModule) {
	t.Helper()
	files := map[string]string{}
	for _, m := range modules {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		contents := m.contents()
		for _, name := range slices.Sorted(maps.Keys(contents)) {
			w, err := zw.Create(m.path + "@" + m.version + "/" + name)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := w.Write([]byte(contents[name])); err != nil {
				t.Fatal(err)
			}
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		base := m.path + "/@v/"
		files[base+"list"] += m.version + "\n"
		files[base+m.version+".info"] = `{"Version":"` + m.version + `","Time":"2026-01-01T00:00:00Z"}`
		files[base+m.version+".mod"] = m.gomod()
		files[base+m.version+".zip"] = buf.String()
	}
	proxy := t.TempDir()
	writeFiles(t, proxy, files)
	path := filepath.ToSlash(proxy)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	cache := t.TempDir()
	for name, value := range map[string]string{
		"GOENV": "off", "GOSUMDB": "off", "GOTOOLCHAIN": "local", "GOMODCACHE": cache,
		"GOPROXY": (&url.URL{Scheme: "file", Path: path}).String(),
		"GOFLAGS": "", "GOOS": "", "GOARCH": "", "GOWORK": "", "GOPRIVATE": "", "GONOPROXY": "", "GONOSUMDB": "", "GITHUB_TOKEN": "",
	} {
		t.Setenv(name, value)
	}
	env := os.Environ()
	// 中のファイルは読み取り専用なので、go コマンドで消す。
	t.Cleanup(func() {
		cmd := exec.Command("go", "clean", "-modcache")
		cmd.Dir, cmd.Env = os.TempDir(), env
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("一時の GOMODCACHE を消せない: %v\n%s", err, out)
		}
	})
}

// upstreamFiles は、検証用の同期元を作る。modules は go.mod に書くもの、
// code は internal/renderer/ に置く Go のファイル。
func upstreamFiles(t testing.TB, modules []goModule, code map[string]string) map[string]string {
	t.Helper()
	mit := fullText(t, "MIT")
	files := map[string]string{
		"LICENSE": mit,
		"go.sum":  goSum(modules),
		"internal/config/config.go": `package config

import "slices"

type Config struct {
	Theme         string ` + "`json:\"theme\"`" + `
	FrontMatter   string ` + "`json:\"frontMatter\"`" + `
	GitHubView    bool   ` + "`json:\"gitHubView\"`" + `
	MermaidTheme  string ` + "`json:\"mermaidTheme\"`" + `
	MermaidColor  string ` + "`json:\"mermaidColor\"`" + `
	PlantUMLTheme string ` + "`json:\"plantumlTheme\"`" + `
	PlantUMLColor string ` + "`json:\"plantumlColor\"`" + `
	WaveDromTheme string ` + "`json:\"wavedromTheme\"`" + `
}

func Default() Config {
	return Config{
		Theme:         "",
		FrontMatter:   "hidden",
		GitHubView:    false,
		MermaidTheme:  "default",
		MermaidColor:  "",
		PlantUMLTheme: "default",
		PlantUMLColor: "",
		WaveDromTheme: "default",
	}
}

var (
	mermaidThemes  = []string{"default", "mono", "classic", "github"}
	plantumlThemes = []string{"default", "mono", "classic"}
	wavedromThemes = []string{"default", "mono"}

	diagramColors = []string{"", "indigo", "emerald", "rose", "amber", "midnight"}
)

func (c *Config) Normalize() {
	d := Default()

	if c.Theme != "light" && c.Theme != "dark" {
		c.Theme = d.Theme
	}
	switch c.FrontMatter {
	case "hidden", "table", "source":
	default:
		c.FrontMatter = d.FrontMatter
	}
	for _, item := range []struct {
		value    *string
		allowed  []string
		fallback string
	}{
		{&c.MermaidTheme, mermaidThemes, d.MermaidTheme},
		{&c.MermaidColor, diagramColors, d.MermaidColor},
		{&c.PlantUMLTheme, plantumlThemes, d.PlantUMLTheme},
		{&c.PlantUMLColor, diagramColors, d.PlantUMLColor},
		{&c.WaveDromTheme, wavedromThemes, d.WaveDromTheme},
	} {
		if !slices.Contains(item.allowed, *item.value) {
			*item.value = item.fallback
		}
	}
}
`,
		"frontend/js/state.js": `export const state = {
  theme: "light",
  frontMatter: "hidden",
  gitHubView: false,
  mermaidTheme: "default",
  mermaidColor: "",
  plantumlTheme: "default",
  plantumlColor: "",
  wavedromTheme: "default",
};
`,
		"frontend/js/lazy.js": `const MERMAID_JS = "../vendor/mermaid/mermaid-max.esm.min.mjs";
const KATEX_JS = "vendor/katex/katex.min.js";
const KATEX_CSS = "vendor/katex/katex.min.css";
export const files = [MERMAID_JS, KATEX_JS, KATEX_CSS];
`,
		"frontend/js/pumlengine.js": `const PLANTUML_VIZ = "vendor/plantuml/viz-global.js";
const PLANTUML_JS = "vendor/plantuml/plantuml.js";
const PLANTUML_THEMES = "vendor/plantuml/themes.js";
export const files = [PLANTUML_VIZ, PLANTUML_JS, PLANTUML_THEMES];
`,
		"frontend/js/wave.js": "export const files = [\n  \"vendor/json5/index.min.js\",\n  \"vendor/wavedrom/wavedrom.unpkg.min.js\",\n" +
			"  ...[\"dark\", \"narrow\", \"narrower\", \"narrowerer\", \"lowkey\"].map((name) => `vendor/wavedrom/skins/${name}.js`),\n];\n",
		"frontend/index.html": "<!DOCTYPE html>\n<html><body><svg><symbol id=\"icon-copy\" viewBox=\"0 0 16 16\"><path d=\"M0 0h16v16H0z\"/></symbol></svg></body></html>\n",

		"scripts/genlicenses/main.go":                       entriesSource(entryCSS + entryOcticons),
		"scripts/genlicenses/texts/github-markdown-css.txt": mit,
		"scripts/genlicenses/texts/octicons.txt":            mit,
	}

	gomod := "module github.com/kznagamori/go_MarkView\n\ngo 1.26.0\n\nrequire (\n"
	for _, m := range modules {
		gomod += "\t" + m.path + " " + m.version + "\n"
	}
	files["go.mod"] = gomod + ")\n"
	for name, text := range code {
		files["internal/renderer/"+name] = text
	}

	vendor, items := vendorFixture(t)
	for _, p := range []struct {
		name, dir string
		files     []string
	}{
		{"PlantUML", "plantuml", []string{"plantuml.js", "viz-global.js", "themes.js"}},
		{"WaveDrom", "wavedrom", []string{"wavedrom.unpkg.min.js", "skins/dark.js", "skins/narrow.js", "skins/narrower.js", "skins/narrowerer.js", "skins/lowkey.js"}},
		{"JSON5", "json5", []string{"index.min.js"}},
	} {
		items = append(items, vendorItem{Name: p.name, Version: "1.0.0", SPDX: "MIT", License: p.dir + "/LICENSE"})
		vendor[p.dir+"/LICENSE"] = mit
		for _, name := range p.files {
			vendor[p.dir+"/"+name] = "window.example = {};\n"
		}
	}
	vendor["vendor.json"] = vendorJSON(t, items)
	for name, text := range vendor {
		files["frontend/vendor/"+name] = text
	}
	return files
}

// runSync は、検証用の同期元を公開し、リポジトリ root で mvksync を実行する。
func runSync(t testing.TB, root string, upstream map[string]string) (code int, stdout, stderr string) {
	t.Helper()
	gh := githubtest.New(t)
	published := map[string][]byte{}
	for name, text := range upstream {
		published[name] = []byte(text)
	}
	gh.Publish(syncTag, published)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	vendorToLib := func(count int) []sync.Rewrite {
		return []sync.Rewrite{{Old: "vendor/", New: "lib/", Count: count}}
	}
	var out, errOut bytes.Buffer
	code = sync.Main(ctx, sync.Config{
		Args: []string{"-tag", syncTag}, Version: "v0.0.1", Dir: root,
		DialContext: gh.DialContext, RootCAs: gh.RootCAs,
		Plan: sync.Plan{Items: []sync.Item{
			{Kind: sync.KindCopied, Source: "internal/renderer/*.go", Target: "internal/upstream/renderer"},
			{Kind: sync.KindCopied, Source: "frontend/vendor/**", Target: "assets/lib"},
			{Kind: sync.KindRewritten, Source: "frontend/js/lazy.js", Target: "assets/js/lazy.js", Rewrites: vendorToLib(3)},
			{Kind: sync.KindRewritten, Source: "frontend/js/pumlengine.js", Target: "assets/js/pumlengine.js", Rewrites: vendorToLib(3)},
			{Kind: sync.KindRewritten, Source: "frontend/js/wave.js", Target: "assets/js/wave.js", Rewrites: vendorToLib(3)},
			{Kind: sync.KindAdded, Template: "library.go.tmpl", Target: "library.go"},
		}},
		Templates: fstest.MapFS{"library.go.tmpl": {Data: []byte(`// Code generated by mvksync. DO NOT EDIT.

// Package markview は、検証用の生成ライブラリ。
package markview

import (
	"embed"

	"github.com/kznagamori/MarkViewKit/markview/internal/upstream/renderer"
)

//go:embed assets THIRD-PARTY-LICENSES.txt
var libraryFiles embed.FS

// LibraryNames は、使うパッケージの名前と、埋め込んだファイルを返す。
func LibraryNames() ([]string, embed.FS) { return renderer.Names(), libraryFiles }
`)}},
		Stdout: &out, Stderr: &errOut,
	})
	return code, out.String(), errOut.String()
}

// syncTargets は、入れ替える4つの対象（D-15）。
var syncTargets = []string{"markview", "THIRD-PARTY-LICENSES.txt", "go.mod", "go.sum"}

// newRepo は、既存の生成物のある、検証用のリポジトリを作る。
func newRepo(t testing.TB) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "repo")
	writeFiles(t, root, map[string]string{
		"go.mod":                            "module github.com/kznagamori/MarkViewKit\n\ngo 1.26.0\n",
		"go.sum":                            "",
		"THIRD-PARTY-LICENSES.txt":          "old licenses\n",
		"markview/THIRD-PARTY-LICENSES.txt": "old licenses\n",
		"markview/old.go":                   "package markview\n",
	})
	return root
}

// readTargets は、4つの対象のファイルの内容を返す。
func readTargets(t testing.TB, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	for _, target := range syncTargets {
		err := filepath.WalkDir(filepath.Join(root, target), func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(root, path)
			files[filepath.ToSlash(rel)] = string(data)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return files
}

// T-89: 生成ライブラリのビルドに使うパッケージだけを、実行した OS にかかわらず、すべて載せる。
func TestT89_ScansOnlyPackagesUsedByLibrary(t *testing.T) {
	license := func(holder string) map[string]string {
		return map[string]string{"LICENSE": replaceOnce(t, fullText(t, "MIT"), "Example Org", holder)}
	}
	modules := []goModule{
		{path: "example.com/direct", version: "v1.2.0", requires: "example.com/indirect v1.0.1", imports: "example.com/indirect", files: license("direct")},
		{path: "example.com/indirect", version: "v1.0.1", files: license("indirect")},
		{path: "example.com/winonly", version: "v1.0.2", files: license("winonly")},
		{path: "example.com/maconly", version: "v1.0.3", files: license("maconly")},
		{path: "example.com/linuxonly", version: "v1.0.4", files: license("linuxonly")},
		{path: "example.com/unused", version: "v1.0.5", files: license("unused")},
		{path: "example.com/testonly", version: "v1.0.6", files: license("testonly")},
	}
	useProxy(t, modules)
	code := map[string]string{
		"renderer.go":      "// Package renderer は、検証用の描画処理。\npackage renderer\n\nimport (\n\t\"strings\"\n\n\t\"example.com/direct\"\n)\n\n// Names は、使うパッケージの名前を返す。\nfunc Names() []string { return []string{strings.ToLower(direct.Name()), osName()} }\n",
		"renderer_test.go": "package renderer\n\nimport (\n\t\"testing\"\n\n\t\"example.com/testonly\"\n)\n\nfunc TestName(t *testing.T) { t.Log(testonly.Name()) }\n",
	}
	for goos, name := range map[string]string{"windows": "winonly", "darwin": "maconly", "linux": "linuxonly"} {
		code["os_"+goos+".go"] = "package renderer\n\nimport \"example.com/" + name + "\"\n\nfunc osName() string { return " + name + ".Name() }\n"
	}

	root := newRepo(t)
	exit, stdout, stderr := runSync(t, root, upstreamFiles(t, modules, code))
	if exit != sync.ExitOK {
		t.Fatalf("同期に成功しない（終了コード %d）\n--- 標準出力\n%s\n--- 標準エラー出力\n%s", exit, stdout, stderr)
	}
	data, err := os.ReadFile(filepath.Join(root, "THIRD-PARTY-LICENSES.txt"))
	if err != nil {
		t.Fatal(err)
	}

	// 同期元と同梱の部品を除いた残りが、Go のパッケージになる。標準ライブラリや MarkViewKit があれば、ここに残る。
	others := []string{
		"go_MarkView", "Mermaid", "@scope/alpha", "beta", "gamma", "KaTeX", "KaTeX fonts",
		"PlantUML", "WaveDrom", "JSON5", "github-markdown-css", "Octicons",
	}
	var names, packages []string
	for _, s := range parseListing(t, string(data)) {
		names = append(names, s.Name)
		if !slices.Contains(others, s.Name) {
			packages = append(packages, s.Name+" "+s.Version)
		}
	}
	want := []string{
		"example.com/direct v1.2.0", "example.com/indirect v1.0.1", "example.com/linuxonly v1.0.4",
		"example.com/maconly v1.0.3", "example.com/winonly v1.0.2",
	}
	if !slices.Equal(packages, want) {
		t.Errorf("Go のパッケージ = %q, want %q", packages, want)
	}
	for _, name := range others {
		if !slices.Contains(names, name) {
			t.Errorf("%s の記載がない: %q", name, names)
		}
	}
}

// T-94: ライセンスの問題をすべて表示してから失敗し、既存の生成物を変えない。
func TestT94_ReportsAllLicenseProblems(t *testing.T) {
	modules := []goModule{
		{path: "example.com/good", version: "v1.0.0", files: map[string]string{"LICENSE": fullText(t, "MIT")}},
		{path: "example.com/nodocument", version: "v1.1.0", files: map[string]string{"README.md": "# nodocument\n"}},
		{path: "example.com/mystery", version: "v1.2.0", files: map[string]string{"LICENSE": "Copyright 2020 Example Org\nAll rights reserved.\n"}},
		{path: "example.com/copyleft", version: "v1.3.0", files: map[string]string{"LICENSE": fullText(t, "GPL-3.0")}},
	}
	useProxy(t, modules)
	code := map[string]string{"renderer.go": `// Package renderer は、検証用の描画処理。
package renderer

import (
	"example.com/copyleft"
	"example.com/good"
	"example.com/mystery"
	"example.com/nodocument"
)

// Names は、使うパッケージの名前を返す。
func Names() []string {
	return []string{good.Name(), nodocument.Name(), mystery.Name(), copyleft.Name()}
}
`}

	root := newRepo(t)
	before := readTargets(t, root)
	exit, stdout, stderr := runSync(t, root, upstreamFiles(t, modules, code))
	if exit != sync.ExitFailed {
		t.Errorf("終了コード = %d, want %d", exit, sync.ExitFailed)
	}
	for _, line := range []string{
		"  指定されたタグ: " + syncTag,
		"  失敗した処理: ライセンスの走査",
		"既存の生成ライブラリは変更していません。",
	} {
		if !slices.Contains(strings.Split(strings.ReplaceAll(stderr, "\r\n", "\n"), "\n"), line) {
			t.Errorf("標準エラー出力に %q の行がない", line)
		}
	}
	// 2種類の問題の、エラーの詳細と対処方法を、どちらも表示する（U-14）。
	for _, text := range []string{
		"ライセンスを確認できないソフトウェアがあります",
		"配布元でライセンスを確認し、生成システムに情報を補うか、別のリリースのタグを指定してください。",
		"許容していないライセンスのソフトウェアがあります",
		"そのソフトウェアを含まないリリースのタグを指定するか、取り除くか許容するかを判断して生成システムを修正してください。",
	} {
		if !strings.Contains(stderr, text) {
			t.Errorf("標準エラー出力に %q がない", text)
		}
	}

	bullets := regexp.MustCompile(`(?m)^    - (.+?)\r?$`).FindAllStringSubmatch(stderr, -1)
	if len(bullets) != 3 {
		t.Errorf("表示した問題 = %d件, want 3件: %q", len(bullets), bullets)
	}
	reasons := map[string]string{}
	for _, p := range []struct{ name, version, license string }{
		{"example.com/nodocument", "v1.1.0", ""},
		{"example.com/mystery", "v1.2.0", ""},
		{"example.com/copyleft", "v1.3.0", "GPL-3.0"},
	} {
		i := slices.IndexFunc(bullets, func(m []string) bool { return strings.Contains(m[1], p.name) })
		if i < 0 {
			t.Errorf("%s の表示がない", p.name)
			continue
		}
		line := bullets[i][1]
		if !strings.Contains(line, p.version) || !strings.Contains(line, p.license) {
			t.Errorf("%s の表示に、版 %q か種類 %q がない: %q", p.name, p.version, p.license, line)
		}
		// 名称と版を除いた残りが、理由になる。
		reason := strings.NewReplacer(p.name, "", p.version, "").Replace(line)
		if strings.Trim(reason, " -:：（）()、,") == "" {
			t.Errorf("%s の表示に理由がない: %q", p.name, line)
		}
		reasons[p.name] = reason
	}
	if a, b := reasons["example.com/nodocument"], reasons["example.com/mystery"]; a != "" && a == b {
		t.Errorf("文書がない場合と、種類を特定できない場合の理由が同じ: %q", a)
	}
	if t.Failed() {
		t.Logf("--- 標準出力\n%s\n--- 標準エラー出力\n%s", stdout, stderr)
	}

	if after := readTargets(t, root); !maps.Equal(after, before) {
		t.Errorf("既存の生成物が変わった: %q, want %q", slices.Sorted(maps.Keys(after)), slices.Sorted(maps.Keys(before)))
	}
}
