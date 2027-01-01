package markviewtest

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/kznagamori/MarkViewKit/internal/moduletest"
	"github.com/kznagamori/MarkViewKit/internal/testenv"
)

// licenseEntry は、THIRD-PARTY-LICENSES.txt に記載された1つのソフトウェア。
type licenseEntry struct {
	Name, Version, License string
	Body                   string // ライセンス文書、または See: の行
}

// licenseFile は、THIRD-PARTY-LICENSES.txt の内容。
type licenseFile struct {
	Summary []licenseEntry          // 一覧（Body は空）
	Texts   map[string]licenseEntry // 全文の部分。キーは名称
}

var licenseHeader = regexp.MustCompile(`(?m)^-{80}\n(.+)\nVersion: (.+)\nLicense: (.+)\n-{80}\n`)

// licenseParse は、ライセンスファイルの一覧と全文を、D-39 の形式に従って読む。
func licenseParse(t testing.TB, text string) licenseFile {
	t.Helper()
	_, rest, ok := strings.Cut(text, "\nSummary\n=======\n")
	summary, texts, ok2 := strings.Cut(rest, "\n\nLicense texts\n=============\n")
	if !ok || !ok2 {
		t.Fatal("ライセンスファイルに、一覧か全文の見出しがない")
	}
	f := licenseFile{Texts: map[string]licenseEntry{}}
	lines := strings.Split(summary, "\n")
	version, license := strings.Index(lines[0], "Version"), strings.Index(lines[0], "License")
	if !strings.HasPrefix(lines[0], "Name ") || version < 0 || license < version {
		t.Fatalf("一覧の見出しの行が違う: %q", lines[0])
	}
	for _, line := range lines[1:] {
		if len(line) <= license {
			t.Fatalf("一覧の行が短い: %q", line)
		}
		f.Summary = append(f.Summary, licenseEntry{
			Name: strings.TrimRight(line[:version], " "), Version: strings.TrimRight(line[version:license], " "), License: line[license:],
		})
	}
	at := licenseHeader.FindAllStringSubmatchIndex(texts, -1)
	for i, m := range at {
		end := len(texts)
		if i+1 < len(at) {
			end = at[i+1][0]
		}
		e := licenseEntry{texts[m[2]:m[3]], texts[m[4]:m[5]], texts[m[6]:m[7]], texts[m[1]:end]}
		if _, ok := f.Texts[e.Name]; ok {
			t.Errorf("%s の記載が2つある", e.Name)
		}
		f.Texts[e.Name] = e
	}
	if len(f.Summary) == 0 || len(f.Texts) == 0 {
		t.Fatalf("記載がない: 一覧 %d件、全文 %d件", len(f.Summary), len(f.Texts))
	}
	return f
}

func licenseReadFile(t testing.TB) licenseFile {
	t.Helper()
	return licenseParse(t, string(aboutRead(t, testenv.Root(t), "THIRD-PARTY-LICENSES.txt")))
}

var licenseSee = regexp.MustCompile(`(?m)^See: (.+)$`)

// full は、name の文書に、See: の行が示す先の文書を加えたものを返す。
func (f licenseFile) full(t testing.TB, name string) string {
	t.Helper()
	body := f.Texts[name].Body
	text := body
	for _, m := range licenseSee.FindAllStringSubmatch(body, -1) {
		if target, ok := f.Texts[m[1]]; ok {
			text += "\n" + target.Body
		} else if strings.TrimSpace(body) == m[0] {
			t.Errorf("%s の See: の示す先 %q がない", name, m[1])
		}
	}
	return text
}

// licensePhrases は、全文にだけそろう文。文字と数字だけの小文字の語を、空白1つで並べて比べる。
var licensePhrases = map[string][]string{
	"MIT": {
		"permission is hereby granted free of charge to any person obtaining a copy",
		"the above copyright notice and this permission notice",
		"provided as is without warranty of any kind",
	},
	"BSD-2-Clause": {
		"redistribution and use in source and binary forms with or without modification are permitted",
		"redistributions in binary form must reproduce the above copyright notice",
		"even if advised of the possibility of such damage",
	},
	"BSD-3-Clause": {
		"redistribution and use in source and binary forms with or without modification are permitted",
		"redistributions in binary form must reproduce the above copyright notice",
		"neither the name",
		"even if advised of the possibility of such damage",
	},
	"Apache-2.0": {
		"terms and conditions for use reproduction and distribution",
		"1 definitions",
		"9 accepting warranty or additional liability",
		"end of terms and conditions",
	},
	"ISC": {
		"permission to use copy modify and",
		"distribute this software for any purpose with or without fee is hereby granted",
		"the author disclaims all warranties",
	},
	"OFL-1.1": {
		"preamble",
		"permission conditions",
		"no modified version of the font software may use the reserved font name",
		"this license becomes null and void",
		"the font software is provided as is",
	},
	"EPL-2.0": {"eclipse public license", "1 definitions", "3 requirements", "7 general"},
}

var licenseWord = regexp.MustCompile(`[a-z0-9]+`)

// licenseCheckFull は、text に license の全文があることを確かめる。
func licenseCheckFull(t testing.TB, name, text, license string) {
	t.Helper()
	phrases, ok := licensePhrases[license]
	if !ok {
		t.Errorf("%s の種類 %q は、許容する7種類ではない", name, license)
		return
	}
	words := strings.Join(licenseWord.FindAllString(strings.ToLower(text), -1), " ")
	for _, p := range phrases {
		if !strings.Contains(words, p) {
			t.Errorf("%s に %s の全文がない（%q がない）", name, license, p)
		}
	}
}

// licenseHasLine は、text に want と同じ行があるかを返す。
func licenseHasLine(text, want string) bool {
	return slices.Contains(strings.Split(text, "\n"), want)
}

// licenseModulePath は、Go のモジュールのパスの形（最初の区切りがドメイン名）に合う名称。
var licenseModulePath = regexp.MustCompile(`^[a-z0-9-]+(\.[a-z0-9-]+)+/\S+$`)

// licenseModules は、一覧にある Go のパッケージの名称と版を返す。
func (f licenseFile) licenseModules() map[string]string {
	modules := map[string]string{}
	for _, e := range f.Summary {
		if licenseModulePath.MatchString(e.Name) {
			modules[e.Name] = e.Version
		}
	}
	return modules
}

// licenseDiff は、記載と実際の依存関係の違いを、名前の順に返す。
func licenseDiff(listed, actual map[string]string) []string {
	var diff []string
	for name, version := range actual {
		if got, ok := listed[name]; !ok {
			diff = append(diff, fmt.Sprintf("%s %s の記載がない", name, version))
		} else if got != version {
			diff = append(diff, fmt.Sprintf("%s の記載の版 = %s, want %s", name, got, version))
		}
	}
	for name, version := range listed {
		if _, ok := actual[name]; !ok {
			diff = append(diff, fmt.Sprintf("使っていない %s %s の記載がある", name, version))
		}
	}
	slices.Sort(diff)
	return diff
}

// T-97: 記載した Go のパッケージの名称と版が、3つの OS の依存関係の和集合と一致する。
func TestT97_ListedModulesMatchDependencies(t *testing.T) {
	t.Parallel()
	listed := licenseReadFile(t).licenseModules()
	root := testenv.Root(t)
	env := moduletest.Env(t, root)
	actual := map[string]string{}
	for _, goos := range []string{"windows", "darwin", "linux"} {
		out := moduletest.Go(t, root, append(slices.Clone(env), "GOOS="+goos, "CGO_ENABLED=0"),
			"list", "-deps", "-f", "{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}{{end}}{{end}}", "./markview")
		for line := range strings.Lines(out) {
			if name, version, ok := strings.Cut(strings.TrimSpace(line), " "); ok {
				actual[name] = version
			}
		}
	}
	if len(actual) == 0 {
		t.Fatal("生成ライブラリが使う Go のパッケージが1つもない")
	}
	for _, d := range licenseDiff(listed, actual) {
		t.Error(d)
	}
	for _, modules := range []map[string]string{listed, actual} {
		for name := range modules {
			if strings.HasPrefix(name, "github.com/wailsapp/") {
				t.Errorf("Wails のパッケージがある: %s", name)
			}
		}
	}

	// 対照: 記載の1つの版を変えると、同じ検査で、その違いだけが見つかる。
	name := slices.Min(slices.Collect(maps.Keys(actual)))
	changed := maps.Clone(actual)
	changed[name] = "v0.0.1-changed"
	want := []string{fmt.Sprintf("%s の記載の版 = v0.0.1-changed, want %s", name, actual[name])}
	if diff := licenseDiff(changed, actual); !slices.Equal(diff, want) {
		t.Errorf("対照: 違い = %q, want %q", diff, want)
	}
}

// T-98: 記載した部品が、同梱のファイルと過不足なく一致し、どれにも全文がある。
func TestT98_ListedPartsMatchBundledFiles(t *testing.T) {
	root := testenv.Root(t)
	text := string(aboutRead(t, root, "THIRD-PARTY-LICENSES.txt"))
	if text != string(aboutRead(t, root, "markview/THIRD-PARTY-LICENSES.txt")) {
		t.Error("ルートと markview/ の THIRD-PARTY-LICENSES.txt が違う")
	}
	f := licenseParse(t, text)

	var vendor []struct{ Name, Version, BundledIn string }
	if err := json.Unmarshal(aboutRead(t, root, "markview/assets/lib/vendor.json"), &vendor); err != nil {
		t.Fatalf("vendor.json を読めない: %v", err)
	}
	if len(vendor) == 0 {
		t.Fatal("vendor.json に部品がない")
	}
	listed := map[string]string{}
	for _, e := range f.Summary {
		listed[e.Name] = e.Version
	}
	known := map[string]bool{"KaTeX fonts": true}
	for _, v := range vendor {
		known[v.Name] = true
		want := v.Version
		if want == "" {
			want = "bundled in " + v.BundledIn
		}
		if got, ok := listed[v.Name]; !ok {
			t.Errorf("vendor.json の %s の記載がない", v.Name)
		} else if got != want {
			t.Errorf("%s の記載の版 = %q, want %q", v.Name, got, want)
		}
	}
	for _, name := range []string{"go_MarkView", "Mermaid", "KaTeX", "PlantUML", "WaveDrom", "JSON5", "github-markdown-css", "Octicons"} {
		known[name] = true
		if _, ok := listed[name]; !ok {
			t.Errorf("%s の記載がない", name)
		}
	}
	modules := f.licenseModules()
	for name := range listed {
		if _, module := modules[name]; !known[name] && !module {
			t.Errorf("同梱のファイルにも Go のパッケージにも当たらない記載がある: %s", name)
		}
	}

	// Apache-2.0 のテーマは著作権表示と全文を載せ、MIT のテーマは別の部品にしない（Q-110）。
	const themes = "PlantUML themes (Apache-2.0)"
	if !regexp.MustCompile(`(?im)^.*(copyright|\(c\)|©).*future-architect`).MatchString(f.Texts[themes].Body) {
		t.Errorf("%s に future-architect の著作権表示がない", themes)
	}
	licenseCheckFull(t, themes, f.full(t, themes), "Apache-2.0")
	for name := range listed {
		if name != themes && strings.Contains(strings.ToLower(name), "theme") {
			t.Errorf("テーマを別の部品として載せている: %s", name)
		}
	}

	for _, e := range f.Summary {
		section, ok := f.Texts[e.Name]
		if !ok {
			t.Errorf("一覧にある %s の全文の部分がない", e.Name)
			continue
		}
		if section.Version != e.Version || section.License != e.License {
			t.Errorf("%s の版と種類が、一覧（%q、%q）と全文の部分（%q、%q）で違う", e.Name, e.Version, e.License, section.Version, section.License)
		}
		full := f.full(t, e.Name)
		for _, license := range strings.Split(e.License, " AND ") {
			licenseCheckFull(t, e.Name, full, license)
		}
	}
	if len(f.Texts) != len(f.Summary) {
		t.Errorf("全文の部分 = %d件, want %d件（一覧と同じ）", len(f.Texts), len(f.Summary))
	}
}

// T-99: KaTeX のフォントと、MathJax と TeX フォントの、全文と著作権表示がそろっている。
func TestT99_FontLicensesAreComplete(t *testing.T) {
	f := licenseReadFile(t)

	const fonts = "KaTeX fonts"
	if _, ok := f.Texts[fonts]; !ok {
		t.Errorf("%s の節がない", fonts)
	}
	full := f.full(t, fonts)
	licenseCheckFull(t, fonts, full, "MIT")
	licenseCheckFull(t, fonts, full, "OFL-1.1")
	body := f.Texts[fonts].Body
	for _, line := range []string{"Copyright (c) 2009-2010 Design Science, Inc.", "Copyright (c) 2014-2018 Khan Academy"} {
		if !licenseHasLine(body, line) {
			t.Errorf("%s に %q の行がない", fonts, line)
		}
	}
	// 同期元 v1.2.0 の、フォントの名前の表の値。
	want := []string{
		"KaTeX_AMS", "KaTeX_Caligraphic", "KaTeX_Fraktur", "KaTeX_Main", "KaTeX_Math", "KaTeX_SansSerif",
		"KaTeX_Script", "KaTeX_Size1", "KaTeX_Size2", "KaTeX_Size3", "KaTeX_Size4", "KaTeX_Typewriter",
	}
	var got []string
	for _, m := range regexp.MustCompile(`with Reserved Font Name (KaTeX_\w+)`).FindAllStringSubmatch(body, -1) {
		got = append(got, m[1])
	}
	slices.Sort(got)
	if got = slices.Compact(got); !slices.Equal(got, want) {
		t.Errorf("%s の予約されたフォント名 = %q, want %q", fonts, got, want)
	}

	const mathjax = "@mathjax/src and @mathjax/mathjax-tex-font"
	if _, ok := f.Texts[mathjax]; !ok {
		t.Errorf("%s の節がない", mathjax)
	}
	if !regexp.MustCompile(`(?im)copyright.*The MathJax Consortium`).MatchString(f.Texts[mathjax].Body) {
		t.Errorf("%s に The MathJax Consortium の著作権表示がない", mathjax)
	}
	licenseCheckFull(t, mathjax, f.full(t, mathjax), "Apache-2.0")
}
