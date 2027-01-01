package licenses_test

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/kznagamori/MarkViewKit/internal/licenses"
)

// vendorItem は、vendor.json の1項目。
type vendorItem struct {
	Name      string `json:"name"`
	Version   string `json:"version"`
	SPDX      string `json:"spdx"`
	License   string `json:"license"`
	Source    string `json:"source"`
	Fetched   string `json:"fetched"`
	BundledIn string `json:"bundledIn,omitempty"`
}

// noticesPart は、THIRD_PARTY_NOTICES の1つの節を作る。
func noticesPart(name, text string) string {
	return name + "\n" + strings.Repeat("-", len(name)) + "\n\n" + text + "\n"
}

const noticesTitle = "Third-party notices for example\n===============================\n\nThis package bundles the following software.\n\n"

// vendorFixture は、同梱のファイル（frontend/vendor/）の、正しい構成を作る。
func vendorFixture(t testing.TB) (files map[string]string, items []vendorItem) {
	t.Helper()
	mit := fullText(t, "MIT")
	files = map[string]string{
		"mermaid/mermaid-max.esm.min.mjs": "import \"./chunks/part.mjs\";\nexport default {};\n",
		"mermaid/chunks/part.mjs":         "export {};\n",
		"mermaid/LICENSE":                 mit,
		"mermaid/licenses/gamma-ISC.txt":  fullText(t, "ISC"),
		"mermaid/THIRD_PARTY_NOTICES":     noticesTitle + noticesPart("@scope/alpha", mit) + noticesPart("beta", fullText(t, "BSD-3-Clause")),
		"katex/LICENSE":                   mit,
		"katex/katex.min.js":              "window.katex = {};\n",
		"katex/katex.min.css":             "@font-face { font-family: Example; src: url(fonts/KaTeX_Example-Regular.ttf) format(\"truetype\"); }\n",
		"katex/fonts/KaTeX_Example-Regular.ttf": string(fontFile(t,
			fontName{id: 0, text: "Copyright (c) 2020 Font Org"},
			fontName{id: 13, text: "Copyright (c) 2020, Font Org,\nwith Reserved Font Name KaTeX_Example.\n\nThis Font Software is licensed under the SIL Open Font License, Version 1.1."})),
	}
	items = []vendorItem{
		{Name: "Mermaid", Version: "13.0.0", SPDX: "MIT", License: "mermaid/LICENSE"},
		{Name: "@scope/alpha", SPDX: "MIT", License: "mermaid/THIRD_PARTY_NOTICES", BundledIn: "Mermaid"},
		{Name: "beta", Version: "1.5.0", SPDX: "BSD-3-Clause", License: "mermaid/THIRD_PARTY_NOTICES", BundledIn: "Mermaid"},
		{Name: "gamma", SPDX: "ISC", License: "mermaid/licenses/gamma-ISC.txt", BundledIn: "Mermaid"},
		{Name: "KaTeX", Version: "0.19.6", SPDX: "MIT", License: "katex/LICENSE"},
	}
	return files, items
}

// vendorJSON は、vendor.json の内容を作る。
func vendorJSON(t testing.TB, items []vendorItem) string {
	t.Helper()
	for i := range items {
		items[i].Source, items[i].Fetched = "https://example.com/package.tgz", "2026-12-31"
	}
	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return string(data) + "\n"
}

// mapFS は、パスと内容から fs.FS を作る。
func mapFS(files map[string]string) fstest.MapFS {
	fsys := fstest.MapFS{}
	for name, text := range files {
		fsys[name] = &fstest.MapFile{Data: []byte(text)}
	}
	return fsys
}

// T-90: 正しい構成では部品をすべて読み、記載の漏れや食い違いがあれば失敗して名前を示す。
func TestT90_FindsUnlistedBundledParts(t *testing.T) {
	t.Run("対照: 正しい構成", func(t *testing.T) {
		files, items := vendorFixture(t)
		files["vendor.json"] = vendorJSON(t, items)
		list, problems, err := licenses.ScanBundled(mapFS(files), nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range problems {
			t.Errorf("問題になる: %s", problemText(&p))
		}
		got := map[string]string{}
		for _, s := range list {
			if s.Name == "KaTeX fonts" {
				continue // フォントは vendor.json の項目ではない（T-93、T-99）
			}
			if _, ok := got[s.Name]; ok {
				t.Errorf("%s が2回ある", s.Name)
			}
			got[s.Name] = strings.Join([]string{s.Version, s.BundledIn, s.License}, "|")
			if len(s.Documents) == 0 {
				t.Errorf("%s に文書がない", s.Name)
			}
		}
		want := map[string]string{
			"Mermaid": "13.0.0||MIT", "@scope/alpha": "|Mermaid|MIT", "beta": "1.5.0|Mermaid|BSD-3-Clause",
			"gamma": "|Mermaid|ISC", "KaTeX": "0.19.6||MIT",
		}
		if !maps.Equal(got, want) {
			t.Errorf("部品（版|含まれている先|種類）= %q, want %q", got, want)
		}
	})

	for _, e := range []struct {
		name   string
		change func(t *testing.T, files map[string]string, items *[]vendorItem)
		want   string // 表示する名前（大文字と小文字は区別しない）
	}{
		{"直下のファイル", func(t *testing.T, files map[string]string, _ *[]vendorItem) {
			files["extra-file.txt"] = "extra\n"
		}, "extra-file.txt"},
		{"項目のないフォルダー", func(t *testing.T, files map[string]string, _ *[]vendorItem) {
			files["extrapart/extra.js"] = "window.extra = {};\n"
		}, "extrapart"},
		{"1つのフォルダーに bundledIn のない項目が2件", func(t *testing.T, _ map[string]string, items *[]vendorItem) {
			*items = append(*items, vendorItem{Name: "Another", Version: "1.0.0", SPDX: "MIT", License: "mermaid/LICENSE"})
		}, "mermaid"},
		{"参照されない LICENSE-extra", func(t *testing.T, files map[string]string, _ *[]vendorItem) {
			files["mermaid/LICENSE-extra"] = fullText(t, "MIT")
		}, "LICENSE-extra"},
		{"文書の削除", func(t *testing.T, files map[string]string, _ *[]vendorItem) {
			delete(files, "mermaid/licenses/gamma-ISC.txt")
		}, "gamma"},
		{"THIRD_PARTY_NOTICES だけにある節", func(t *testing.T, files map[string]string, _ *[]vendorItem) {
			files["mermaid/THIRD_PARTY_NOTICES"] += noticesPart("delta-part", fullText(t, "MIT"))
		}, "delta-part"},
		{"THIRD_PARTY_NOTICES の節の削除", func(t *testing.T, files map[string]string, _ *[]vendorItem) {
			files["mermaid/THIRD_PARTY_NOTICES"] = noticesTitle + noticesPart("beta", fullText(t, "BSD-3-Clause"))
		}, "@scope/alpha"},
		{"文書と違う種類", func(t *testing.T, _ map[string]string, items *[]vendorItem) {
			i := slices.IndexFunc(*items, func(v vendorItem) bool { return v.Name == "gamma" })
			(*items)[i].SPDX = "MIT"
		}, "gamma"},
	} {
		t.Run(e.name, func(t *testing.T) {
			files, items := vendorFixture(t)
			e.change(t, files, &items)
			files["vendor.json"] = vendorJSON(t, items)
			_, problems, err := licenses.ScanBundled(mapFS(files), nil)
			if err == nil && len(problems) == 0 {
				t.Fatal("失敗しない")
			}
			var text strings.Builder
			if err != nil {
				text.WriteString(err.Error() + "\n")
			}
			for _, p := range problems {
				text.WriteString(problemText(&p) + "\n")
			}
			if !strings.Contains(strings.ToLower(text.String()), strings.ToLower(e.want)) {
				t.Errorf("表示に %q がない:\n%s", e.want, text.String())
			}
		})
	}
}

// T-91: THIRD_PARTY_NOTICES を部品の節ごとに分ける。題と、長さの違う - の行は、見出しとみなさない。
func TestT91_SplitsNoticesIntoSections(t *testing.T) {
	a := "part-a\n------\n\npart-a is used under the MIT License:\n\n" + fullText(t, "MIT") + "\n"
	b := "@scope/part-b\n-------------\n\nHistory\n---\n\n" + fullText(t, "BSD-3-Clause") + "\n\n"
	c := "part c / second\n---------------\n\nCopyright 2020 Example Org\n\n  SPDX-License-Identifier: Apache-2.0\n"
	sections, err := licenses.ParseNotices([]byte(noticesTitle + a + b + c))
	if err != nil {
		t.Fatal(err)
	}
	want := []struct{ name, text, license string }{
		{"part-a", a, "MIT"},
		{"@scope/part-b", b, "BSD-3-Clause"},
		{"part c / second", c, "Apache-2.0"},
	}
	var names []string
	for _, s := range sections {
		names = append(names, s.Name)
	}
	if len(sections) != len(want) {
		t.Fatalf("部品 = %q, want 3つ", names)
	}
	for i, w := range want {
		s := sections[i]
		if s.Name != w.name {
			t.Errorf("%d 番目の部品 = %q, want %q", i+1, s.Name, w.name)
		}
		if string(s.Text) != w.text {
			t.Errorf("%s の文書が原文と違う:\ngot:\n%q\nwant:\n%q", w.name, s.Text, w.text)
		}
		if got, ok := licenses.Detect(s.Text); !ok || got != w.license {
			t.Errorf("%s の種類 = %q（特定 %v）, want %q", w.name, got, ok, w.license)
		}
	}
}

// entriesSource は、同期元の scripts/genlicenses/main.go をまねたソースを作る。
func entriesSource(literals string) string {
	return `package main

type entry struct {
	name    string
	version string
	kind    string
	text    string
}

type vendorEntry struct{ Name, Version, SPDX string }

func collect(vendors []vendorEntry, gmc, octicons string) []entry {
	var out []entry
	for _, v := range vendors {
		out = append(out, entry{name: v.Name, version: v.Version, kind: v.SPDX})
	}
	return append(out,
` + literals + `	)
}

func main() {}
`
}

const (
	entryCSS      = "\t\tentry{name: \"github-markdown-css\", version: \"5.1.7\", kind: \"MIT\", text: gmc},\n"
	entryOcticons = "\t\tentry{name: \"Octicons\", version: \"19.4.2\", kind: \"MIT\", text: octicons},\n"
)

// T-92: 同期元のプログラムに名称を直接書いた部品を、構文解析で読む。2件と過不足があれば失敗する。
func TestT92_ReadsHardCodedEntries(t *testing.T) {
	const (
		mainPath = "scripts/genlicenses/main.go"
		cssPath  = "scripts/genlicenses/texts/github-markdown-css.txt"
		octPath  = "scripts/genlicenses/texts/octicons.txt"
	)
	source := func(literals string) map[string]string {
		return map[string]string{
			mainPath: entriesSource(literals),
			cssPath:  "github-markdown-css license\n",
			octPath:  "octicons license\n",
		}
	}
	t.Run("2件", func(t *testing.T) {
		entries, err := licenses.ReadEntries(mapFS(source(entryCSS + entryOcticons)))
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]string{}
		for _, e := range entries {
			got[e.Name] = e.Version + "|" + string(e.Text)
		}
		want := map[string]string{
			"github-markdown-css": "5.1.7|github-markdown-css license\n",
			"Octicons":            "19.4.2|octicons license\n",
		}
		if len(entries) != 2 || !maps.Equal(got, want) {
			t.Errorf("部品 = %q（%d件）, want %q", got, len(entries), want)
		}
	})

	withoutText := source(entryCSS + entryOcticons)
	delete(withoutText, octPath)
	broken := source(entryCSS + entryOcticons)
	broken[mainPath] = strings.Replace(broken[mainPath], "func main() {}", "func main( {", 1)
	third := source(entryCSS + entryOcticons + "\t\tentry{name: \"Extra Icons\", version: \"1.0.0\", kind: \"MIT\", text: octicons},\n")
	third["scripts/genlicenses/texts/extra icons.txt"] = "extra icons license\n"
	for _, e := range []struct {
		name  string
		files map[string]string
		want  string // 表示する名前（大文字と小文字は区別しない）
	}{
		{"3件目がある", third, "Extra Icons"},
		{"1件しかない", source(entryCSS), "Octicons"},
		{"octicons.txt がない", withoutText, "octicons"},
		{"構文の誤り", broken, "main.go"},
	} {
		t.Run(e.name, func(t *testing.T) {
			entries, err := licenses.ReadEntries(mapFS(e.files))
			if err == nil {
				t.Fatalf("失敗しない: %d件", len(entries))
			}
			if !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(e.want)) {
				t.Errorf("表示に %q がない: %v", e.want, err)
			}
		})
	}
}

// T-93: フォントの名前の表から著作権表示を読み、重複を除いて、ファイル名の順に並べる。
func TestT93_ReadsCopyrightFromFonts(t *testing.T) {
	const plainLicense = "This Font Software is licensed under the SIL Open Font License, Version 1.1."
	font := func(notice string) []byte {
		return fontFile(t, fontName{id: 0, text: notice}, fontName{id: 13, text: plainLicense})
	}
	check := func(t *testing.T, fonts fstest.MapFS, names, want []string) {
		t.Helper()
		got, err := licenses.FontNotices(fonts, names)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got, want) {
			t.Errorf("著作権表示（渡す順 %q）= %q, want %q", names, got, want)
		}
	}

	t.Run("重複と順序", func(t *testing.T) {
		fonts := fstest.MapFS{
			"A-Regular.ttf": {Data: font("Copyright (c) 2020 Zeta Org")},
			"B-Regular.ttf": {Data: font("Copyright (c) 2021 Alpha Org")},
			"C-Regular.ttf": {Data: font("Copyright (c) 2020 Zeta Org")},
		}
		want := []string{"Copyright (c) 2020 Zeta Org", "Copyright (c) 2021 Alpha Org"}
		check(t, fonts, []string{"A-Regular.ttf", "B-Regular.ttf", "C-Regular.ttf"}, want)
		check(t, fonts, []string{"C-Regular.ttf", "B-Regular.ttf", "A-Regular.ttf"}, want)
	})
	t.Run("Reserved Font Name の段落", func(t *testing.T) {
		const first = "Copyright (c) 2020, Example Org (<www.example.com>),\nwith Reserved Font Name Example"
		check(t, fstest.MapFS{"Example.ttf": {Data: fontFile(t,
			fontName{id: 0, text: "Copyright (c) 2020 Example Org"},
			fontName{id: 13, text: first + "\n\n" + plainLicense + "\n\nThis license is available with a FAQ."},
		)}}, []string{"Example.ttf"}, []string{"Copyright (c) 2020 Example Org", first})
	})
	for _, e := range []struct {
		name string
		mac  bool
	}{{"UTF-16 の名前（Windows 用）", false}, {"1バイトの名前（Macintosh 用）", true}} {
		t.Run(e.name, func(t *testing.T) {
			const notice = "Copyright © 2020 Café Fonts"
			check(t, fstest.MapFS{"Example.ttf": {Data: fontFile(t,
				fontName{mac: e.mac, id: 0, text: notice}, fontName{mac: e.mac, id: 13, text: plainLicense},
			)}}, []string{"Example.ttf"}, []string{notice})
		})
	}

	good := font("Copyright (c) 2020 Example Org")
	for _, e := range []struct {
		name string
		data []byte
	}{
		{"ID 0 がない", fontFile(t, fontName{id: 13, text: plainLicense})},
		{"途中で切れている", good[:len(good)/2]},
	} {
		t.Run(e.name, func(t *testing.T) {
			got, err := licenses.FontNotices(fstest.MapFS{
				"Good.ttf": {Data: good}, "Wrong-Bold.ttf": {Data: e.data},
			}, []string{"Good.ttf", "Wrong-Bold.ttf"})
			if err == nil {
				t.Fatalf("失敗しない: %q", got)
			}
			if !strings.Contains(err.Error(), "Wrong-Bold.ttf") {
				t.Errorf("表示にファイルの名前がない: %v", err)
			}
		})
	}
}
