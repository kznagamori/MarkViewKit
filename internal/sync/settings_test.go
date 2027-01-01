package sync

import (
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// expectSupported は、設定の確認を通り、次の段階まで進んだことを確かめる。
// 写すファイルを1つ除いた同期元で、そのファイルがないという失敗になることで調べる（go コマンドを使わない）。
func expectSupported(t testing.TB, r result) {
	t.Helper()
	expectFailure(t, r, 1, stepGenerate, detailCannotBuild)
	if !strings.Contains(r.out, "[4/7] ライブラリの生成\n") || !strings.Contains(strings.Join(detailLines(r.err), "\n"), "pumlengine.js") {
		t.Errorf("次の段階の失敗ではない: %s", r)
	}
}

// syncSettings は、config.go と state.js を変えた同期元で同期し、4つの対象が変わらないことも確かめる。
func syncSettings(t testing.TB, change func(files map[string][]byte)) result {
	t.Helper()
	files := upstreamFiles()
	remove(files, "frontend/js/pumlengine.js")
	change(files)
	w := newWorld(t, true)
	w.gh.Publish(tagV120, files)
	before := readTargets(t, w.repo)
	r := w.sync(tagV120)
	expectTree(t, "4つの対象が変わった", readTargets(t, w.repo), before)
	return r
}

// T-11: 3つの条件のどれかを満たさない設定を、すべて集めて表示し、中止することを確かめる。
func TestT11_MissingSettingsAreListedTogether(t *testing.T) {
	t.Parallel()
	diagram := []string{"mermaidTheme", "mermaidColor", "plantumlTheme", "plantumlColor", "wavedromTheme"}
	tests := []struct {
		name   string
		change func(s *settingsSource)
		want   []string // 空なら対応している
	}{
		{"なし", func(*settingsSource) {}, nil},
		{"theme のすべて", func(s *settingsSource) { s.drop("theme") }, []string{"テーマ"}},
		{"3項目のすべて", func(s *settingsSource) { s.drop("gitHubView", "frontMatter").drop(diagram...) }, []string{"GitHub view", "Diagram Style", "Front Matter"}},
		{"frontMatter の JSON タグだけ", func(s *settingsSource) { s.find("frontMatter").tag = "" }, []string{"Front Matter"}},
		{"state.js の gitHubView だけ", func(s *settingsSource) { s.find("gitHubView").state = "" }, []string{"GitHub view"}},
		{"wavedromTheme のすべて", func(s *settingsSource) { s.drop("wavedromTheme") }, []string{"Diagram Style（WaveDrom の見た目）"}},
		{"wavedromTheme と mermaidColor のすべて", func(s *settingsSource) { s.drop("wavedromTheme", "mermaidColor") }, []string{"Diagram Style（Mermaid の色、WaveDrom の見た目）"}},
		{"4項目のすべて", func(s *settingsSource) { s.drop("theme", "gitHubView", "frontMatter").drop(diagram...) }, []string{"テーマ", "GitHub view", "Diagram Style", "Front Matter"}},
		{"Default() の GitHubView の記載だけ", func(s *settingsSource) { s.find("gitHubView").value = "" }, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := syncSettings(t, func(files map[string][]byte) {
				s := newSettings()
				tt.change(s)
				s.put(files)
			})
			if tt.want == nil {
				expectSupported(t, r)
				return
			}
			expectFailure(t, r, 1, stepSettings, detailSettings)
			if got := bullets(r.err); !slices.Equal(got, tt.want) {
				t.Errorf("表示した不足 = %q, want %q", got, tt.want)
			}
		})
	}
}

// T-12: state の一番外側のキーだけを読み、コメント、文字列、入れ子、別のオブジェクトにある同じ名前と取り違えないことを確かめる。
func TestT12_StateKeysAreReadOnlyFromTopLevel(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name            string
		inside, outside string
		supported       bool
	}{
		{name: "行のコメント", inside: "  // gitHubView: false\n"},
		{name: "範囲のコメント", inside: "  /* gitHubView: false, */\n"},
		{name: "文字列の値", inside: "  note: \"gitHubView: false\",\n"},
		{name: "テンプレート文字列", inside: "  note: `\n  gitHubView: false,\n  ${\"gitHubView\"}: false,\n`,\n"},
		{name: "入れ子のオブジェクト", inside: "  panel: { gitHubView: false },\n"},
		{name: "別のオブジェクト", outside: "\nexport const other = { gitHubView: false };\n"},
		{name: "対照: 引用符付きのキー", inside: "  \"gitHubView\": false,\n", supported: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := syncSettings(t, func(files map[string][]byte) {
				s := newSettings()
				s.find("gitHubView").state = ""
				s.put(files)
				files["frontend/js/state.js"] = s.stateWith(tt.inside, tt.outside)
			})
			if tt.supported {
				expectSupported(t, r)
				return
			}
			expectFailure(t, r, 1, stepSettings, detailSettings)
			if got, want := bullets(r.err), []string{"GitHub view"}; !slices.Equal(got, want) {
				t.Errorf("表示した不足 = %q, want %q", got, want)
			}
		})
	}
}

// generatedSettings は、settings_gen.go から、使える値の定数（D-20 の名前）と、項目ごとの既定値を読む。
// 既定値は、名前が default で始まる変数、定数、関数の中の「項目名: 値」か、default<項目名> の値とする。
func generatedSettings(t testing.TB, path string) (values map[string][]string, defaults map[string]string) {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("settings_gen.go を読めない: %v", err)
	}
	constants := map[string]string{}
	literal := func(e ast.Expr) (string, bool) {
		switch e := e.(type) {
		case *ast.BasicLit:
			if e.Kind == token.STRING {
				v, err := strconv.Unquote(e.Value)
				return v, err == nil
			}
		case *ast.Ident:
			v, ok := constants[e.Name]
			return v, ok
		}
		return "", false
	}
	isDefault := regexp.MustCompile(`^[dD]efault`).MatchString
	var defaultNodes []ast.Node
	named := map[string]ast.Expr{}
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if isDefault(d.Name.Name) {
				defaultNodes = append(defaultNodes, d)
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				v, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for i, name := range v.Names {
					if i >= len(v.Values) {
						continue
					}
					if isDefault(name.Name) {
						named[name.Name[len("default"):]] = v.Values[i]
						defaultNodes = append(defaultNodes, v.Values[i])
					} else if s, ok := literal(v.Values[i]); ok && d.Tok == token.CONST {
						constants[name.Name] = s
					}
				}
			}
		}
	}
	values, defaults = map[string][]string{}, map[string]string{}
	items := []string{"Theme", "GitHubView", "MermaidStyle", "MermaidColor", "PlantUMLStyle", "PlantUMLColor", "WaveDromStyle", "FrontMatter"}
	for _, name := range slices.Sorted(maps.Keys(constants)) {
		for _, item := range items {
			if strings.HasPrefix(name, item) {
				values[item] = append(values[item], constants[name])
			}
		}
	}
	for item, e := range named {
		if v, ok := literal(e); ok && slices.Contains(items, item) {
			defaults[item] = v
		}
	}
	for _, node := range defaultNodes {
		ast.Inspect(node, func(n ast.Node) bool {
			if kv, ok := n.(*ast.KeyValueExpr); ok {
				key, isIdent := kv.Key.(*ast.Ident)
				name := ""
				if isIdent {
					name = key.Name
				} else if v, ok := literal(kv.Key); ok {
					name = v
				}
				if v, ok := literal(kv.Value); ok && slices.Contains(items, name) {
					defaults[name] = v
				}
			}
			return true
		})
	}
	for _, list := range values {
		slices.Sort(list)
	}
	return values, defaults
}

// T-13: 使える値と既定値を、MarkViewKit に固定で書かず、同期元から読み取ることを確かめる。
func TestT13_ValuesAndDefaultsComeFromUpstream(t *testing.T) {
	useGoProxy(t)
	s := newSettings()
	for name, extra := range map[string]string{
		"mermaidThemes": "extra1", "diagramColors": "extra2", "plantumlThemes": "extra3", "wavedromThemes": "extra4",
	} {
		s.vars[name] += `, "` + extra + `"`
	}
	theme, frontMatter := s.find("theme"), s.find("frontMatter")
	theme.normalize = strings.Replace(theme.normalize, `c.Theme != "dark"`, `c.Theme != "dark" && c.Theme != "extra5"`, 1)
	frontMatter.normalize = strings.Replace(frontMatter.normalize, `"source"`, `"source", "extra6"`, 1)
	frontMatter.value = `"table"`
	w := newWorld(t, true)
	w.gh.Publish(tagV120, s.put(upstreamFiles()))
	mustSucceed(t, w.sync(tagV120))

	values, defaults := generatedSettings(t, filepath.Join(w.repo, "markview", "settings_gen.go"))
	want := map[string][]string{
		"Theme":         {"dark", "extra5", "light"},
		"GitHubView":    {"off", "on"},
		"MermaidStyle":  {"classic", "default", "extra1", "github", "mono"},
		"MermaidColor":  {"amber", "emerald", "extra2", "indigo", "midnight", "none", "rose"},
		"PlantUMLStyle": {"classic", "default", "extra3", "mono"},
		"PlantUMLColor": {"amber", "emerald", "extra2", "indigo", "midnight", "none", "rose"},
		"WaveDromStyle": {"default", "extra4", "mono"},
		"FrontMatter":   {"extra6", "hidden", "source", "table"},
	}
	for item, list := range want {
		if !slices.Equal(values[item], list) {
			t.Errorf("%s の使える値 = %q, want %q", item, values[item], list)
		}
	}
	if got := defaults["FrontMatter"]; got != "table" {
		t.Errorf("FrontMatter の既定値 = %q, want \"table\"", got)
	}
}

// T-14: 設定の構造を読めない版を「設定に対応していない」と案内せず、生成の失敗とすることを確かめる。
func TestT14_UnreadableSettingsFailGeneration(t *testing.T) {
	t.Parallel()
	const configGo, stateJS = "internal/config/config.go", "frontend/js/state.js"
	settings := func(change func(s *settingsSource)) func(map[string][]byte) {
		return func(files map[string][]byte) {
			s := newSettings()
			change(s)
			s.put(files)
		}
	}
	tests := []struct {
		name   string
		change func(files map[string][]byte)
	}{
		{"config.go がない", func(f map[string][]byte) { remove(f, configGo) }},
		{"Config がない", func(f map[string][]byte) {
			replaceIn(f, configGo, "type Config struct", "type Options struct")
		}},
		{"Default() がない", func(f map[string][]byte) { replaceIn(f, configGo, "func Default()", "func Initial()") }},
		{"state.js に state がない", func(f map[string][]byte) {
			replaceIn(f, stateJS, "export const state =", "export const status =")
		}},
		{"config.go が正しい構文ではない", func(f map[string][]byte) { replaceIn(f, configGo, "type Config struct {", "type Config struct {{") }},
		{"mermaidThemes がない", settings(func(s *settingsSource) { delete(s.vars, "mermaidThemes") })},
		{"Normalize() がない", func(f map[string][]byte) { replaceIn(f, configGo, ") Normalize()", ") Tidy()") }},
		{"GitHubView が string", settings(func(s *settingsSource) {
			s.find("gitHubView").typ, s.find("gitHubView").value = "string", `"off"`
		})},
		{"FrontMatter の既定値が使える値にない", settings(func(s *settingsSource) { s.find("frontMatter").value = `"other"` })},
		{"FrontMatter の既定値の記載がない", settings(func(s *settingsSource) { s.find("frontMatter").value = "" })},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			files := upstreamFiles()
			tt.change(files)
			w := newWorld(t, true)
			w.gh.Publish(tagV120, files)
			before := readTargets(t, w.repo)
			r := w.sync(tagV120)
			expectFailure(t, r, 1, stepGenerate, detailCannotBuild)
			expectTree(t, "4つの対象が変わった", readTargets(t, w.repo), before)
		})
	}
}
