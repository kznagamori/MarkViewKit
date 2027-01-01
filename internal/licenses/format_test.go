package licenses_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kznagamori/MarkViewKit/internal/licenses"
)

// licenseDoc は、種類の判定に使う文書を作る。
func licenseDoc(name, text string) licenses.Document {
	return licenses.Document{Name: name, Role: licenses.RoleLicense, Text: []byte(text)}
}

// T-95: 決めた形式と順序で、ライセンスファイルを作る。渡す順序では変わらない。
func TestT95_FormatsLicenseFile(t *testing.T) {
	expected, err := os.ReadFile(filepath.Join("testdata", "format", "expected.txt"))
	if err != nil {
		t.Fatal(err)
	}
	list := []licenses.Software{
		{Group: licenses.GroupBundled, Name: "json5", Version: "2.2.3", License: "MIT",
			Documents: []licenses.Document{licenseDoc("LICENSE.md", "json5 license\n")}},
		{Group: licenses.GroupModule, Name: "example.com/beta", Version: "v2.10.0", License: "ISC",
			Documents: []licenses.Document{licenseDoc("LICENSE", "beta license without a final newline")}},
		{Group: licenses.GroupBundled, Name: "@scope/part", BundledIn: "Mermaid", License: "MIT AND ISC",
			Documents: []licenses.Document{licenseDoc("THIRD_PARTY_NOTICES", "part section\n"), licenseDoc("LICENSE", "part license\n")}},
		{Group: licenses.GroupModule, Name: "example.com/alpha", Version: "v0.0.0-20230729083705-37449abec8cc", License: "BSD-3-Clause AND Apache-2.0",
			Documents: []licenses.Document{
				{Name: "PATENTS", Role: licenses.RolePatents, Text: []byte("alpha patents\n")},
				{Name: "Apache-2.0 (added by MarkViewKit)", Role: licenses.RoleAdded, Text: []byte("added full text\n")},
				licenseDoc("LICENSE", "alpha license\n"),
				{Name: "NOTICE", Role: licenses.RoleNotice, Text: []byte("alpha notice\n")},
				licenseDoc("ATTRIB", "alpha attribution\n"),
			}},
		{Group: licenses.GroupUpstream, Name: "go_MarkView", Version: "v1.2.0", License: "MIT",
			Documents: []licenses.Document{licenseDoc("LICENSE", "go_MarkView license\n")}},
		{Group: licenses.GroupBundled, Name: "Mermaid", Version: "13.0.0", License: "MIT",
			Documents: []licenses.Document{licenseDoc("LICENSE", "Mermaid license\n")}},
		{Group: licenses.GroupModule, Name: "example.com/Zeta", Version: "v1.0.0", License: "MIT",
			Documents: []licenses.Document{licenseDoc("LICENSE", "\ufeffZeta license\r\n\r\n  indented line with trailing spaces  \r\n\ttabbed © line\r\nend\r\n")}},
	}
	reversed := slices.Clone(list)
	slices.Reverse(reversed)
	for i, s := range reversed {
		reversed[i].Documents = slices.Clone(s.Documents)
		slices.Reverse(reversed[i].Documents)
	}
	for _, e := range []struct {
		name string
		list []licenses.Software
	}{{"1回目の順序", list}, {"逆の順序", reversed}} {
		t.Run(e.name, func(t *testing.T) {
			got, err := licenses.Format(e.list)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) == string(expected) {
				return
			}
			g, w := strings.Split(string(got), "\n"), strings.Split(string(expected), "\n")
			for i := range max(len(g), len(w)) {
				switch {
				case i >= len(g):
					t.Fatalf("%d 行目がない, want %q", i+1, w[i])
				case i >= len(w):
					t.Fatalf("%d 行目が余分: %q", i+1, g[i])
				case g[i] != w[i]:
					t.Fatalf("%d 行目 = %q, want %q", i+1, g[i], w[i])
				}
			}
		})
	}
}

// T-96: 同じ文書は最初の部品にだけ載せ、ほかは場所を示す。1文字でも違えば別の文書とする。
func TestT96_SharesIdenticalDocuments(t *testing.T) {
	text := fullText(t, "MIT")
	other := replaceOnce(t, text, "Copyright (c) 2020 Example Org", "Copyright (c) 2021 Example Org")
	for _, e := range []struct {
		name  string
		texts []string // A、B、C の順
		want  []string
	}{
		{"著作権表示の1文字だけが違う", []string{text, text, other}, []string{text, "See: A\n", other}},
		{"改行の種類だけが違う", []string{text, strings.ReplaceAll(text, "\n", "\r\n")}, []string{text, "See: A\n"}},
	} {
		t.Run(e.name, func(t *testing.T) {
			var list []licenses.Software
			for i, text := range e.texts {
				list = append(list, licenses.Software{
					Group: licenses.GroupBundled, Name: string(rune('A' + i)), Version: "1.0.0", License: "MIT",
					Documents: []licenses.Document{licenseDoc("LICENSE", text)},
				})
			}
			data, err := licenses.Format(list)
			if err != nil {
				t.Fatal(err)
			}
			got := parseListing(t, string(data))
			if len(got) != len(e.want) {
				t.Fatalf("ソフトウェア = %d件, want %d件", len(got), len(e.want))
			}
			for i, s := range got {
				if name := string(rune('A' + i)); s.Name != name {
					t.Errorf("%d 番目 = %q, want %q", i+1, s.Name, name)
				}
				if s.Body != e.want[i] {
					t.Errorf("%s の文書 = %q, want %q", s.Name, s.Body, e.want[i])
				}
			}
		})
	}
}
