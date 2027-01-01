package licenses_test

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/kznagamori/MarkViewKit/internal/licenses"
)

// T-86: 種類の判定に使う文書と、載せるだけの文書を分け、決めた順に選ぶ。
func TestT86_SelectsLicenseDocuments(t *testing.T) {
	mit, isc := fullText(t, "MIT"), fullText(t, "ISC")
	bsd, apache := fullText(t, "BSD-3-Clause"), fullText(t, "Apache-2.0")
	const gplNotice = "Example\nCopyright 2020 Example Org\n\nSome tools are available under the GNU General Public License, version 3 (GPL).\n"
	const patents = "Additional IP Rights Grant (Patents)\n\nExample Org hereby grants a patent license.\n"
	roles := map[string]licenses.Role{
		"LICENSE": licenses.RoleLicense, "LICENCE.md": licenses.RoleLicense, "COPYING": licenses.RoleLicense,
		"ATTRIB": licenses.RoleLicense, "NOTICE": licenses.RoleNotice, "PATENTS": licenses.RolePatents,
	}
	for _, e := range []struct {
		name    string
		files   map[string]string
		license string // 空なら文書がない
		docs    []string
	}{
		{"LICENSE", map[string]string{"LICENSE": mit}, "MIT", []string{"LICENSE"}},
		{"GPL の語を含む NOTICE", map[string]string{"LICENSE": apache, "NOTICE": gplNotice}, "Apache-2.0", []string{"LICENSE", "NOTICE"}},
		{"ATTRIB のライセンス", map[string]string{"LICENSE": mit, "ATTRIB": bsd}, "MIT AND BSD-3-Clause", []string{"ATTRIB", "LICENSE"}},
		{"LICENCE.md", map[string]string{"LICENCE.md": isc}, "ISC", []string{"LICENCE.md"}},
		{"COPYING", map[string]string{"COPYING": isc}, "ISC", []string{"COPYING"}},
		{"PATENTS", map[string]string{"LICENSE": bsd, "PATENTS": patents}, "BSD-3-Clause", []string{"LICENSE", "PATENTS"}},
		{"4つの文書", map[string]string{"PATENTS": patents, "NOTICE": gplNotice, "LICENSE": bsd, "ATTRIB": apache},
			"BSD-3-Clause AND Apache-2.0", []string{"ATTRIB", "LICENSE", "NOTICE", "PATENTS"}},
		{"NOTICE だけ", map[string]string{"NOTICE": gplNotice}, "", nil},
		{"docs/LICENSE だけ", map[string]string{"docs/LICENSE": mit}, "", nil},
	} {
		t.Run(e.name, func(t *testing.T) {
			root := fstest.MapFS{
				"README.md": {Data: []byte("# Example\n")},
				"main.go":   {Data: []byte("package example\n")},
			}
			for name, text := range e.files {
				root[name] = &fstest.MapFile{Data: []byte(text)}
			}
			docs, err := licenses.SelectDocuments(root)
			if err != nil {
				t.Fatal(err)
			}
			if got := documentNames(docs); !slices.Equal(got, e.docs) {
				t.Fatalf("載せる文書 = %q, want %q", got, e.docs)
			}
			for _, d := range docs {
				if d.Role != roles[d.Name] {
					t.Errorf("%s の役割 = %d, want %d", d.Name, d.Role, roles[d.Name])
				}
				if string(d.Text) != e.files[d.Name] {
					t.Errorf("%s の内容が原文と違う:\n%s", d.Name, d.Text)
				}
			}

			got, p := licenses.Resolve(licenses.Software{
				Group: licenses.GroupModule, Name: "example.com/part", Version: "v1.0.0", Documents: docs,
			}, "", nil)
			if e.license == "" {
				if p == nil {
					t.Fatalf("文書がないのに、問題にならない（種類 %q）", got.License)
				}
				if p.Name != "example.com/part" || p.Version != "v1.0.0" || p.Disallowed || p.License != "" || p.Reason == "" {
					t.Errorf("問題 = %+v, want 名称、版、理由があり、種類がない", *p)
				}
				return
			}
			if p != nil {
				t.Fatalf("問題になる: %s", problemText(p))
			}
			if got.License != e.license {
				t.Errorf("種類 = %q, want %q", got.License, e.license)
			}
			if names := documentNames(got.Documents); !slices.Equal(names, e.docs) {
				t.Errorf("種類を決めた後の文書 = %q, want %q", names, e.docs)
			}
		})
	}
}

// T-88: 補足は、確かめた版と同じ場合だけ使う。足りない Apache-2.0 の全文は、補ったと分かる名前で加える。
func TestT88_UsesSupplementOnlyForCheckedVersion(t *testing.T) {
	const unknown = "Copyright 2020 Example Org\n\nYou can use this software as described on our web site.\n"
	added := licenses.Document{Name: "ISC (added by MarkViewKit)", Role: licenses.RoleAdded, Text: []byte(fullText(t, "ISC"))}
	moduleSupplement := licenses.Supplement{
		Name: "example.com/unknown", Version: "v1.0.0", License: "ISC",
		Documents: []licenses.Document{added}, CheckedAt: "https://example.com/unknown",
	}
	partSupplement := licenses.Supplement{
		Name: "part", ContainerVersion: "2.0.0", License: "ISC",
		Documents: []licenses.Document{added}, CheckedAt: "https://example.com/part",
	}
	docs := []licenses.Document{{Name: "LICENSE", Role: licenses.RoleLicense, Text: []byte(unknown)}}
	module := func(version string) licenses.Software {
		return licenses.Software{Group: licenses.GroupModule, Name: "example.com/unknown", Version: version, Documents: slices.Clone(docs)}
	}
	part := licenses.Software{Group: licenses.GroupBundled, Name: "part", BundledIn: "Container", Documents: docs}

	for _, e := range []struct {
		name        string
		software    licenses.Software
		container   string
		supplement  licenses.Supplement
		wantVersion string // 問題として表示する版。空なら補足を使う
	}{
		{"確かめた版", module("v1.0.0"), "", moduleSupplement, ""},
		{"違う版", module("v1.1.0"), "", moduleSupplement, "v1.1.0"},
		{"含んでいるソフトウェアが確かめた版", part, "2.0.0", partSupplement, ""},
		{"含んでいるソフトウェアが違う版", part, "2.1.0", partSupplement, "bundled in Container"},
	} {
		t.Run(e.name, func(t *testing.T) {
			got, p := licenses.Resolve(e.software, e.container, []licenses.Supplement{e.supplement})
			if e.wantVersion != "" {
				if p == nil {
					t.Fatalf("問題にならない（種類 %q）", got.License)
				}
				if p.Name != e.software.Name || p.Version != e.wantVersion || p.Disallowed || p.License != "" || p.Reason == "" {
					t.Errorf("問題 = %+v, want 名称 %q、版 %q と理由があり、種類がない", *p, e.software.Name, e.wantVersion)
				}
				return
			}
			if p != nil {
				t.Fatalf("問題になる: %s", problemText(p))
			}
			if got.Name != e.software.Name || got.License != "ISC" {
				t.Errorf("名称と種類 = %q、%q, want %q、%q", got.Name, got.License, e.software.Name, "ISC")
			}
			i := slices.IndexFunc(got.Documents, func(d licenses.Document) bool { return d.Name == added.Name })
			if i < 0 {
				t.Fatalf("補足の文書がない: %q", documentNames(got.Documents))
			}
			if d := got.Documents[i]; d.Role != licenses.RoleAdded || string(d.Text) != string(added.Text) {
				t.Errorf("補足の文書 = 役割 %d\n%s", d.Role, d.Text)
			}
		})
	}

	// 条文の本体だけを、空白の違いを除いて比べる。
	terms := func(text string) string {
		_, rest, ok := strings.Cut(text, "TERMS AND CONDITIONS FOR USE, REPRODUCTION, AND DISTRIBUTION")
		body, _, end := strings.Cut(rest, "END OF TERMS AND CONDITIONS")
		if !ok || !end {
			return ""
		}
		return strings.Join(strings.Fields(body), " ")
	}
	want := terms(fullText(t, "Apache-2.0"))
	if want == "" {
		t.Fatal("準備の誤り: Apache-2.0 の全文に、条文の本体がない")
	}
	apache := func(text string) licenses.Software {
		return licenses.Software{
			Group: licenses.GroupModule, Name: "example.com/apache", Version: "v1.0.0",
			Documents: []licenses.Document{{Name: "LICENSE", Role: licenses.RoleLicense, Text: []byte(text)}},
		}
	}
	t.Run("Apache-2.0 の全文がない", func(t *testing.T) {
		got, p := licenses.Resolve(apache(apacheNotice), "", nil)
		if p != nil {
			t.Fatalf("問題になる: %s", problemText(p))
		}
		if got.License != "Apache-2.0" {
			t.Errorf("種類 = %q, want %q", got.License, "Apache-2.0")
		}
		if names, want := documentNames(got.Documents), []string{"LICENSE", "Apache-2.0 (added by MarkViewKit)"}; !slices.Equal(names, want) {
			t.Fatalf("文書 = %q, want %q", names, want)
		}
		if string(got.Documents[0].Text) != apacheNotice {
			t.Errorf("元の文書が変わった:\n%s", got.Documents[0].Text)
		}
		if d := got.Documents[1]; d.Role != licenses.RoleAdded || terms(string(d.Text)) != want {
			t.Errorf("補った文書（役割 %d）が、Apache-2.0 の全文ではない:\n%s", d.Role, d.Text)
		}
	})
	t.Run("対照: Apache-2.0 の全文がある", func(t *testing.T) {
		got, p := licenses.Resolve(apache("Copyright 2020 Example Org\n\n"+fullText(t, "Apache-2.0")), "", nil)
		if p != nil {
			t.Fatalf("問題になる: %s", problemText(p))
		}
		if names, want := documentNames(got.Documents), []string{"LICENSE"}; !slices.Equal(names, want) {
			t.Errorf("文書 = %q, want %q", names, want)
		}
	})
}
