package sync

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// library は、生成した markview/ のファイルを返す（フォルダーは除く）。
func library(t testing.TB, repo string) map[string]string {
	t.Helper()
	files := map[string]string{}
	for name, data := range readTree(t, filepath.Join(repo, "markview")) {
		if !strings.HasSuffix(name, "/") {
			files[name] = data
		}
	}
	if len(files) == 0 {
		t.Fatal("markview/ にファイルがない")
	}
	return files
}

// syncOnce は、files を v1.2.0 として同期し、成功を確かめてリポジトリを返す。
func syncOnce(t testing.TB, files map[string][]byte) *world {
	t.Helper()
	w := newWorld(t, true)
	w.gh.Publish(tagV120, files)
	mustSucceed(t, w.sync(tagV120))
	return w
}

var symbolPattern = regexp.MustCompile(`(?s)<symbol\b.*?</symbol>`)

// checkFrame は、frame.html が、ひな形の決めた場所に symbols を過不足なく入れたものかを調べ、違いを返す。
func checkFrame(frame, template string, symbols []string) []string {
	before, after, ok := strings.Cut(template, symbolsMark)
	if !ok {
		return []string{"ひな形に、アイコンの定義を入れる場所 " + symbolsMark + " がない"}
	}
	middle, ok := strings.CutPrefix(frame, before)
	if ok {
		middle, ok = strings.CutSuffix(middle, after)
	}
	if !ok {
		return []string{"アイコンの定義を除いた部分が、ひな形と違う"}
	}
	var problems []string
	got := symbolPattern.FindAllString(middle, -1)
	if symbols != nil && !slices.Equal(got, symbols) {
		problems = append(problems, fmt.Sprintf("アイコンの定義 = %q, want %q", got, symbols))
	}
	if len(got) == 0 {
		problems = append(problems, "アイコンの定義がない")
	}
	if rest := strings.TrimSpace(symbolPattern.ReplaceAllString(middle, "")); rest != "" {
		problems = append(problems, fmt.Sprintf("アイコンの定義のほかに %q がある", rest))
	}
	return problems
}

// T-15: 写す、書き換える、差し替える、加える、作成するの種類どおりにファイルを作り、一覧にないものを入れないことを確かめる。
func TestT15_EachKindProducesItsFile(t *testing.T) {
	useGoProxy(t)
	upstream := upstreamFiles()
	got := library(t, syncOnce(t, upstream).repo)

	var want []string
	for _, o := range expectedOutputs() {
		want = append(want, o.path)
		data, ok := got[o.path]
		if !ok {
			continue // 下の一覧の比較で失敗にする
		}
		if expected, fixed := o.content(upstream); fixed && data != expected {
			t.Errorf("%s（%s）の内容 =\n%q\nwant\n%q", o.path, o.kind, data, expected)
		}
	}
	want = append(want, "manifest.json")
	slices.Sort(want)
	// 一覧にないファイル（document.go、editors.js、api.js）と _test.go が余分にないことも、ここで分かる。
	if names := slices.Sorted(maps.Keys(got)); !slices.Equal(names, want) {
		t.Errorf("生成したファイル =\n  %s\nwant\n  %s", strings.Join(names, "\n  "), strings.Join(want, "\n  "))
	}
	for _, problem := range checkFrame(got["assets/frame.html"], templateFiles()["assets/frame.html.tmpl"], upstreamSymbols) {
		t.Errorf("assets/frame.html: %s", problem)
	}
}

// T-16: 同期元が一覧と合わない場合に、関係する名前や数を表示して、生成を失敗にすることを確かめる。
func TestT16_PlanMismatchFails(t *testing.T) {
	t.Parallel()
	const pumlengine = "frontend/js/pumlengine.js"
	tests := []struct {
		name   string
		tag    string
		change func(files map[string][]byte)
		want   []string // エラーの詳細に続く行にあるもの
	}{
		{"写すファイルがない", tagV120, func(f map[string][]byte) { remove(f, "frontend/js/util.js") }, []string{"util.js"}},
		{"差し替えるファイルの元がない", tagV120, func(f map[string][]byte) {
			// 設定の確認にも使う state.js ではなく、別のファイルを差し替える項目で確かめる。
			remove(f, "frontend/js/search.js")
		}, []string{"search.js"}},
		{"書き換える文字列が1つ少ない", tagV120, func(f map[string][]byte) { replaceIn(f, pumlengine, `"vendor/`, `"other/`) }, []string{"pumlengine.js", "2", "3"}},
		{"書き換える文字列が1つ多い", tagV120, func(f map[string][]byte) {
			f[pumlengine] = append(f[pumlengine], "const MORE = \"vendor/more.js\";\n"...)
		}, []string{"pumlengine.js", "4", "3"}},
		{"symbol が1つもない", tagV120, func(f map[string][]byte) {
			f["frontend/index.html"] = []byte("<!DOCTYPE html>\n<html><body><svg></svg></body></html>\n")
		}, []string{"index.html"}},
		{"SemVer として読めないタグ", "release-1", func(map[string][]byte) {}, []string{"release-1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			files := upstreamFiles()
			files["frontend/js/search.js"] = []byte("export function syncHits() {}\n")
			tt.change(files)
			w := newWorld(t, true)
			w.cfg.Plan.Items = append(w.cfg.Plan.Items, Item{
				Kind: KindReplaced, Source: "frontend/js/search.js", Target: "assets/js/search.js", Template: "assets/js/state.js.tmpl",
			})
			w.gh.Publish(tt.tag, files)
			before := readTargets(t, w.repo)
			r := w.sync(tt.tag)
			expectFailure(t, r, 1, stepGenerate, detailCannotBuild)
			detail := strings.Join(detailLines(r.err), "\n")
			for _, want := range tt.want {
				// 数は、ほかの数の一部と取り違えないように、前後が数字や . ではないものだけを認める。
				pattern := regexp.QuoteMeta(want)
				if _, err := strconv.Atoi(want); err == nil {
					pattern = `(^|[^0-9.])` + pattern + `($|[^0-9.])`
				}
				if !regexp.MustCompile(pattern).MatchString(detail) {
					t.Errorf("エラーの詳細に %q がない:\n%s", want, detail)
				}
			}
			expectTree(t, "4つの対象が変わった", readTargets(t, w.repo), before)
		})
	}
}

// T-17: 一覧の版の範囲を、文字列ではなく SemVer の順序で判断することを確かめる。
func TestT17_VersionRangeUsesSemVerOrder(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		item Item
		tag  string
		want bool
	}{
		{"v1.3.0 以上", Item{From: "v1.3.0"}, "v1.2.0", false},
		{"v1.3.0 以上", Item{From: "v1.3.0"}, "v1.2.9", false},
		{"v1.3.0 以上", Item{From: "v1.3.0"}, "v1.3.0-rc.1", false},
		{"v1.3.0 以上", Item{From: "v1.3.0"}, "v1.3.0", true},
		{"v1.3.0 以上", Item{From: "v1.3.0"}, "v1.3.1-rc.1", true},
		{"v1.3.0 以上", Item{From: "v1.3.0"}, "v1.10.0", true},
		{"v1.3.0 以上", Item{From: "v1.3.0"}, "v2.0.0", true},
		{"rc.10 以上", Item{From: "v1.3.0-rc.10"}, "v1.3.0-rc.2", false},
		{"rc.2 以上", Item{From: "v1.3.0-rc.2"}, "v1.3.0-rc.10", true},
	}
	for _, tt := range tests {
		t.Run(tt.name+" に "+tt.tag, func(t *testing.T) {
			got, err := tt.item.AppliesTo(tt.tag)
			if err != nil {
				t.Fatalf("判断できない: %v", err)
			}
			if got != tt.want {
				t.Errorf("使うか = %v, want %v", got, tt.want)
			}
		})
	}
}

// importsOf は、Go のソースの import を、別名を付けて（なければパスだけで）返す。
func importsOf(t testing.TB, name, source string) []string {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), name, source, parser.ImportsOnly)
	if err != nil {
		t.Fatalf("%s を読めない: %v", name, err)
	}
	var list []string
	for _, spec := range file.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			t.Fatal(err)
		}
		if spec.Name != nil {
			path = spec.Name.Name + " " + path
		}
		list = append(list, path)
	}
	slices.Sort(list)
	return list
}

// T-18: どの書き方の import も、生成先の同じパッケージに置き換え、同期元のパスを1つも残さないことを確かめる。
func TestT18_UpstreamImportsAreRewritten(t *testing.T) {
	useGoProxy(t)
	// 検証用の同期元は、1行の import（renderer.go）、括弧の中の import と別名（table.go）を含む。
	files := library(t, syncOnce(t, upstreamFiles()).repo)
	const prefix = "github.com/kznagamori/MarkViewKit/markview/internal/upstream/"
	want := map[string][]string{
		"internal/upstream/renderer/renderer.go": {"example.com/direct", prefix + "localurl"},
		"internal/upstream/renderer/table.go":    {"enc " + prefix + "document", prefix + "ostheme", "strings"},
	}
	checked := 0
	for name, data := range files {
		if !strings.HasSuffix(name, ".go") {
			continue
		}
		checked++
		got := importsOf(t, name, data)
		for _, path := range got {
			if strings.Contains(path, "github.com/kznagamori/go_MarkView/internal/") {
				t.Errorf("%s: 同期元の import %q が残っている", name, path)
			}
		}
		if list, ok := want[name]; ok && !slices.Equal(got, list) {
			t.Errorf("%s の import = %q, want %q", name, got, list)
		}
	}
	if checked < 10 {
		t.Errorf("調べた Go のファイル = %d, want 10 以上", checked)
	}
	for name := range want {
		if _, ok := files[name]; !ok {
			t.Errorf("%s がない", name)
		}
	}
}

// goModFile は、go mod edit -json の出力のうち、使うもの。
type goModFile struct {
	Module    struct{ Path string }
	Go        string
	Toolchain string
	Require   []struct{ Path, Version string }
}

// T-19: 使うパッケージだけを、新しい版があっても、同期元と同じバージョンで残すことを確かめる。
func TestT19_ModuleVersionsMatchUpstream(t *testing.T) {
	useGoProxy(t)
	w := syncOnce(t, upstreamFiles())
	var mod goModFile
	if err := json.Unmarshal([]byte(mustGo(t, w.repo, "mod", "edit", "-json")), &mod); err != nil {
		t.Fatal(err)
	}
	if got, want := mod.Module.Path, "github.com/kznagamori/MarkViewKit"; got != want {
		t.Errorf("module = %q, want %q", got, want)
	}
	if mod.Go != "1.25.0" || mod.Toolchain != "go1.25.7" {
		t.Errorf("go = %q、toolchain = %q, want 1.25.0、go1.25.7", mod.Go, mod.Toolchain)
	}
	got := map[string]string{}
	for _, r := range mod.Require {
		got[r.Path] = r.Version
	}
	want := map[string]string{"example.com/direct": "v1.2.0", "example.com/indirect": "v1.1.0", "example.com/winonly": "v1.0.3"}
	if !maps.Equal(got, want) {
		t.Errorf("go.mod のパッケージ = %v, want %v", got, want)
	}

	// go.sum には、選ばれなかった版の go.mod の行もありうるので、中身のハッシュの行だけを版まで比べる。
	sums := map[string]string{}
	for line := range strings.Lines(readFile(t, w.repo, "go.sum")) {
		fields := strings.Fields(line)
		if len(fields) != 3 {
			t.Fatalf("go.sum の行を読めない: %q", line)
		}
		if fields[0] == "example.com/unused" {
			t.Errorf("go.sum に使わないパッケージがある: %s", line)
		}
		if !strings.HasSuffix(fields[1], "/go.mod") {
			sums[fields[0]] = fields[1]
		}
	}
	if !maps.Equal(sums, want) {
		t.Errorf("go.sum のパッケージ = %v, want %v", sums, want)
	}
}

// withAbsentModule は、配布元にないパッケージを使うように変える。
func withAbsentModule(files map[string][]byte) { require(files, "example.com/absent", "v1.0.0") }

// T-20: 利用アプリで別のバージョンになる設定、Wails への依存、取得できないパッケージを、失敗にすることを確かめる。
func TestT20_UnacceptableDependenciesFail(t *testing.T) {
	useGoProxy(t)
	tests := []struct {
		name        string
		change      func(files map[string][]byte)
		detail, fix string
	}{
		{"replace がある", func(f map[string][]byte) {
			f["go.mod"] = append(f["go.mod"], "\nreplace example.com/direct => example.com/direct v1.3.0\n"...)
		}, detailCannotBuild, "別のリリースのタグを指定するか、生成システムを指定版の構成に合わせて修正してください。"},
		{"Wails を使う", func(f map[string][]byte) {
			replaceIn(f, "go.mod", "\texample.com/unused", "\tgithub.com/wailsapp/wails/v2 v2.15.0\n\texample.com/unused")
			f["internal/localurl/wails.go"] = []byte("package localurl\n\nimport \"github.com/wailsapp/wails/v2/pkg/runtime\"\n\n// Wails は、Wails を使う。\nfunc Wails() string { return runtime.Name() }\n")
		}, detailCannotBuild, "別のリリースのタグを指定するか、生成システムを指定版の構成に合わせて修正してください。"},
		{"配布元にパッケージがない", withAbsentModule, detailPackages, "通信環境を確認し、復旧後に再実行してください。"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			files := upstreamFiles()
			tt.change(files)
			w := newWorld(t, true)
			w.gh.Publish(tagV120, files)
			r := w.sync(tagV120)
			expectFailure(t, r, 1, stepGenerate, tt.detail)
			if got := field(r.err, "対処方法"); got != tt.fix {
				t.Errorf("対処方法 = %q, want %q", got, tt.fix)
			}
		})
	}
}

// sha256Hex は、内容の SHA-256 を、小文字の16進数で返す。
func sha256Hex(data string) string {
	sum := sha256.Sum256([]byte(data))
	return hex.EncodeToString(sum[:])
}

// validWork は、D-14 のすべての条件を満たす生成結果を、手で組み立てる。manifest.json は writeWork が作る。
func validWork() map[string]string {
	upstream := upstreamFiles()
	licenses := "MarkViewKit Third-Party Licenses\n\n検証用\n"
	files := map[string]string{
		"go.mod":                   "module github.com/kznagamori/MarkViewKit\n\ngo 1.25.0\n\nrequire (\n\texample.com/direct v1.2.0\n\texample.com/winonly v1.0.3\n)\n\nrequire example.com/indirect v1.1.0 // indirect\n",
		"go.sum":                   goSum(),
		"THIRD-PARTY-LICENSES.txt": licenses,
	}
	for _, o := range expectedOutputs() {
		data, ok := o.content(upstream)
		if !ok {
			switch o.path {
			case "THIRD-PARTY-LICENSES.txt":
				data = licenses
			case "settings_gen.go":
				data = generatedHeader + "\npackage markview\n\n// ThemeLight は、明るいテーマ。\nconst ThemeLight = \"light\"\n"
			case "upstream_gen.go":
				data = generatedHeader + "\npackage markview\n\nconst upstreamVersion = \"v1.2.0\"\n"
			case "assets/frame.html":
				data = strings.Replace(templateFiles()[o.template], symbolsMark, strings.Join(upstreamSymbols, "\n      "), 1)
			}
		}
		files["markview/"+o.path] = data
	}
	return files
}

// writeWork は、files を .mvksync/work/ に書き、内容に合う manifest.json を加えて、work のパスを返す。
func writeWork(t testing.TB, files map[string]string) string {
	t.Helper()
	known := map[string]output{}
	for _, o := range expectedOutputs() {
		known[o.path] = o
	}
	manifest := Manifest{Upstream: tagV120}
	base := filepath.Join(t.TempDir(), ".mvksync")
	if err := os.MkdirAll(filepath.Join(base, "tmp"), 0o755); err != nil {
		t.Fatal(err)
	}
	work := filepath.Join(base, "work")
	for _, name := range slices.Sorted(maps.Keys(files)) {
		writeFile(t, filepath.Join(work, filepath.FromSlash(name)), []byte(files[name]))
		if path, ok := strings.CutPrefix(name, "markview/"); ok {
			o, ok := known[path]
			if !ok { // 加えたファイルは、同期元から写したものとして扱う
				o = output{kind: "copied", source: path}
			}
			manifest.Files = append(manifest.Files, ManifestFile{Path: path, Kind: Kind(o.kind), Source: o.source, SHA256: sha256Hex(files[name])})
		}
	}
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(work, "markview", "manifest.json"), append(data, '\n'))
	return work
}

// T-21: 壊れた生成結果を、入れ替える前に、D-14 の条件のどれでも見つけることを確かめる。
func TestT21_BrokenOutputIsFoundBeforeSwap(t *testing.T) {
	useGoProxy(t)
	const (
		lib      = "markview/assets/lib/"
		js       = "markview/assets/js/"
		upstream = "markview/internal/upstream/"
		typeErr  = "\n\nvar broken int = \"text\"\n"
	)
	drop := func(name string) func(*testing.T, map[string]string) {
		return func(t *testing.T, f map[string]string) {
			if _, ok := f[name]; !ok {
				t.Fatalf("正しい生成結果に %s がない", name)
			}
			delete(f, name)
		}
	}
	set := func(name, data string) func(*testing.T, map[string]string) {
		return func(_ *testing.T, f map[string]string) { f[name] = data }
	}
	tests := []struct {
		name   string
		change func(*testing.T, map[string]string)
		want   string // エラーにあるファイルの名前など。空なら合格する
	}{
		{"対照: 変更なし", func(*testing.T, map[string]string) {}, ""},
		{"写したファイルに go vet の指摘だけがある", set(upstream+"localurl/vetonly.go", "package localurl\n\nimport \"fmt\"\n\n// Vet は、go vet だけが見つける誤り。\nfunc Vet() string { return fmt.Sprintf(\"%d\", \"text\") }\n"), ""},

		{"export されていない名前を import する", set("markview/assets/frame.js", "import { missingName } from \"./js/copy.js\";\nmissingName();\n"), "missingName"},
		{"import するファイルがない", drop(js + "util.js"), "util.js"},
		{"CSS の url() が指すファイルがない", drop("markview/assets/css/bg.png"), "bg.png"},
		{"Mermaid の分割ファイルがない", drop(lib + "mermaid/chunks/chunk-B.mjs"), "chunk-B.mjs"},
		{"katex.min.css のフォントがない", drop(lib + "katex/fonts/KaTeX_AMS-Regular.woff2"), "KaTeX_AMS-Regular.woff2"},
		{"lazy.js の読み込み先がない", drop(lib + "katex/katex.min.js"), "katex.min.js"},
		{"pumlengine.js の読み込み先がない", drop(lib + "plantuml/plantuml.js"), "plantuml.js"},
		{"wave.js の読み込み先がない", drop(lib + "json5/index.min.js"), "index.min.js"},
		{"WaveDrom の見た目のファイルがない", drop(lib + "wavedrom/skins/narrower.js"), "narrower.js"},

		{"型の誤り", set(upstream+"localurl/broken.go", "package localurl"+typeErr), "broken.go"},
		{"_windows.go だけの型の誤り", set(upstream+"localurl/broken_windows.go", "package localurl"+typeErr), "broken_windows.go"},
		{"_darwin.go だけの型の誤り", set(upstream+"localurl/broken_darwin.go", "package localurl"+typeErr), "broken_darwin.go"},
		{"_linux.go だけの型の誤り", set(upstream+"localurl/broken_linux.go", "package localurl"+typeErr), "broken_linux.go"},
		{"markview/ の直下の go vet の誤り", func(_ *testing.T, f map[string]string) {
			f["markview/markview.go"] = strings.Replace(f["markview/markview.go"], "\t\"embed\"\n", "\t\"embed\"\n\t\"fmt\"\n", 1) +
				"\n// Vet は、go vet だけが見つける誤り。\nfunc Vet() string { return fmt.Sprintf(\"%d\", \"text\") }\n"
		}, "markview.go"},
		{"作成した Go のファイルが CRLF", func(_ *testing.T, f map[string]string) {
			f["markview/settings_gen.go"] = strings.ReplaceAll(f["markview/settings_gen.go"], "\n", "\r\n")
		}, "settings_gen.go"},
		{"vendor という名前のフォルダー", set("markview/assets/vendor/a.txt", "a\n"), "vendor"},
		{"ライセンスファイルが空", func(_ *testing.T, f map[string]string) {
			f["markview/THIRD-PARTY-LICENSES.txt"], f["THIRD-PARTY-LICENSES.txt"] = "", ""
		}, "THIRD-PARTY-LICENSES.txt"},
		{"ライセンスファイルがルートと違う", set("THIRD-PARTY-LICENSES.txt", "別の内容\n"), "THIRD-PARTY-LICENSES.txt"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			files := validWork()
			tt.change(t, files)
			err := CheckGenerated(t.Context(), writeWork(t, files))
			if tt.want == "" {
				if err != nil {
					t.Errorf("問題がないのに失敗した: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("問題を見つけていない")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("エラーに %q がない: %v", tt.want, err)
			}
		})
	}
}

// T-22: 取得したソースの生成スクリプト、go:generate、init 関数を、どれも実行しないことを確かめる。
func TestT22_UpstreamProgramsAreNotExecuted(t *testing.T) {
	useGoProxy(t)
	marks := t.TempDir()
	mark := func(name string) string {
		return fmt.Sprintf("os.WriteFile(%q, []byte(\"実行された\"), 0o644)", filepath.ToSlash(filepath.Join(marks, name)))
	}
	expectMarks := func(what string, want ...string) {
		t.Helper()
		var got []string
		for name := range readTree(t, marks) {
			got = append(got, name)
		}
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("%s: 印のファイル = %q, want %q", what, got, want)
		}
	}
	files := upstreamFiles()
	replaceIn(files, "scripts/genlicenses/main.go", "import \"embed\"\n", "import (\n\t\"embed\"\n\t\"os\"\n)\n")
	replaceIn(files, "scripts/genlicenses/main.go", "func main() { ", "func main() { _ = "+mark("genlicenses")+"; ")
	files["scripts/mark/main.go"] = []byte("package main\n\nimport \"os\"\n\nfunc main() { _ = " + mark("generate") + " }\n")
	files["internal/localurl/localurl.go"] = []byte("// Package localurl は、URL を扱う。\npackage localurl\n\nimport \"os\"\n\n//go:generate go run github.com/kznagamori/go_MarkView/scripts/mark\n\nfunc init() { _ = " +
		mark("init") + " }\n\n// Clean は、URL を整える。\nfunc Clean(s string) string { return s }\n")
	files["scripts/useinit/main.go"] = []byte("package main\n\nimport _ \"github.com/kznagamori/go_MarkView/internal/localurl\"\n\nfunc main() {}\n")

	syncOnce(t, files)
	expectMarks("同期の後")

	// 対照: 同じ処理を直接実行すると、同じ場所に印ができることを確かめる。
	source := t.TempDir()
	writeTree(t, source, files)
	mustGo(t, source, "run", "./scripts/genlicenses")
	mustGo(t, source, "generate", "./internal/localurl")
	mustGo(t, source, "run", "./scripts/useinit")
	expectMarks("対照: 直接実行した後", "generate", "genlicenses", "init")
}

// T-23: 開発者の環境変数、go.work、go env -w で保存した値に、生成結果が左右されないことを確かめる。
func TestT23_DeveloperSettingsDoNotMatter(t *testing.T) {
	useGoProxy(t)
	files := upstreamFiles()
	files["internal/ostheme/extra.go"] = []byte("//go:build extra\n\npackage ostheme\n\nvar broken int = \"text\"\n")
	outputs := map[string]tree{}
	// syncIn は、parent の中のリポジトリで同期し、同じ設定の go コマンドが成功するかを、対照として確かめる。
	syncIn := func(t *testing.T, name, parent string, directlyOK bool) {
		t.Helper()
		repo := filepath.Join(parent, "repo")
		writeTree(t, repo, repoFiles(true))
		w := worldAt(t, repo)
		w.gh.Publish(tagV120, files)
		mustSucceed(t, w.sync(tagV120))
		outputs[name] = readTargets(t, repo)
		if out, err := runGo(repo, "build", "./markview"); (err == nil) != directlyOK {
			t.Errorf("対照: go コマンドを直接実行した結果 = %v, want 成功 %v\n%s", err, directlyOK, out)
		}
	}
	t.Run("設定なし", func(t *testing.T) { syncIn(t, "なし", t.TempDir(), true) })
	t.Run("環境変数と go.work", func(t *testing.T) {
		parent := t.TempDir()
		writeFile(t, filepath.Join(parent, "go.work"), []byte("go 1.26.0\n\nuse ./missing\n"))
		t.Setenv("GOFLAGS", "-tags=extra")
		t.Setenv("CGO_ENABLED", "1")
		t.Setenv("GOOS", "freebsd")
		t.Setenv("GOARCH", "386")
		syncIn(t, "環境変数", parent, false)
	})
	t.Run("go env -w で保存した値", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "env")
		writeFile(t, path, []byte("GOFLAGS=-tags=extra\n"))
		t.Setenv("GOENV", path)
		syncIn(t, "保存", t.TempDir(), false)
	})
	for _, name := range []string{"環境変数", "保存"} {
		if outputs["なし"] == nil || outputs[name] == nil {
			t.Errorf("「%s」の結果を比べられない", name)
			continue
		}
		expectTree(t, "「"+name+"」の4つの対象が、設定のない同期と違う", outputs[name], outputs["なし"])
	}
}

// T-24: manifest.json の一覧、種類、元のパス、SHA-256、タグが、生成したファイルと過不足なく一致することを確かめる。
func TestT24_ManifestMatchesFiles(t *testing.T) {
	useGoProxy(t)
	files := library(t, syncOnce(t, upstreamFiles()).repo)
	manifest := readManifest(t, files["manifest.json"])
	if manifest.Upstream != "v1.2.0" {
		t.Errorf("同期元のタグ = %q, want v1.2.0", manifest.Upstream)
	}
	want := expectedOutputs() // 名前の順
	if len(manifest.Files) != len(want) {
		t.Errorf("ファイルの数 = %d, want %d", len(manifest.Files), len(want))
	}
	var order []string
	got := map[string]ManifestFile{}
	for _, f := range manifest.Files {
		order = append(order, f.Path)
		got[f.Path] = f
		if sum := sha256Hex(files[f.Path]); f.SHA256 != sum {
			t.Errorf("%s の SHA-256 = %q, want %q", f.Path, f.SHA256, sum)
		}
	}
	if !slices.IsSorted(order) {
		t.Errorf("名前の順ではない: %q", order)
	}
	delete(files, "manifest.json")
	if names := slices.Sorted(maps.Keys(files)); !slices.Equal(slices.Sorted(maps.Keys(got)), names) {
		t.Errorf("一覧 = %q, want %q", slices.Sorted(maps.Keys(got)), names)
	}
	for _, o := range want {
		f, ok := got[o.path]
		if !ok {
			t.Errorf("%s が一覧にない", o.path)
			continue
		}
		if string(f.Kind) != o.kind {
			t.Errorf("%s の種類 = %q, want %q", o.path, f.Kind, o.kind)
		}
		// 元のパスが決まっていない作成したファイル（settings_gen.go など）は、元のパスを比べない。
		if (o.source != "" || o.kind != "generated") && f.Source != o.source {
			t.Errorf("%s の元のパス = %q, want %q", o.path, f.Source, o.source)
		}
	}
}

// T-25: 場所、mvksync のバージョン、タイムゾーンが違っても、同じタグからは同じ内容を作ることを確かめる。
func TestT25_OutputIsReproducible(t *testing.T) {
	useGoProxy(t)
	local := time.Local
	t.Cleanup(func() { time.Local = local })
	syncIn := func(repo, version, zone string, offset int) tree {
		t.Helper()
		t.Setenv("TZ", zone)
		time.Local = time.FixedZone(zone, offset)
		writeTree(t, repo, repoFiles(false))
		w := worldAt(t, repo)
		w.cfg.Version = version
		w.gh.Publish(tagV120, upstreamFiles())
		mustSucceed(t, w.sync(tagV120))
		return readTargets(t, repo)
	}
	short := filepath.Join(t.TempDir(), "a")
	long := filepath.Join(t.TempDir(), "another-folder", "with-a-much-longer-name", "repository")
	first := syncIn(short, "v7.7.7-rc.71", "UTC", 0)
	second := syncIn(long, "v88.88.88", "Asia/Tokyo", 9*60*60)
	expectTree(t, "2つの同期の結果が違う", second, first)

	var words []string
	for _, dir := range []string{short, long} {
		quoted := strconv.Quote(dir)
		words = append(words, dir, filepath.ToSlash(dir), quoted[1:len(quoted)-1])
	}
	words = append(words, "7.7.7-rc.71", "88.88.88")
	for name, data := range first {
		for _, word := range words {
			if strings.Contains(data, word) || strings.Contains(second[name], word) {
				t.Errorf("%s に、実行した場所かバージョンの %q がある", name, word)
			}
		}
	}
	if len(first) < len(expectedOutputs()) {
		t.Errorf("比べたファイルとフォルダー = %d, want %d 以上", len(first), len(expectedOutputs()))
	}
}

// readManifest は、manifest.json の内容を読む。
func readManifest(t testing.TB, data string) Manifest {
	t.Helper()
	var m Manifest
	if err := json.Unmarshal([]byte(data), &m); err != nil {
		t.Fatalf("manifest.json を読めない: %v", err)
	}
	return m
}
