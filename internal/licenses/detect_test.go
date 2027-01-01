package licenses_test

import (
	"strings"
	"testing"

	"github.com/kznagamori/MarkViewKit/internal/licenses"
)

// 改行の位置、大文字と小文字、引用符、行頭の記号を変えた文書を作る。
func disguise(text, prefix string, width int, letters func(string) string, quotes *strings.Replacer) string {
	var b strings.Builder
	for i, paragraph := range strings.Split(strings.TrimSpace(text), "\n\n") {
		if i > 0 {
			b.WriteString(strings.TrimRight(prefix, " ") + "\n")
		}
		line := ""
		for _, word := range strings.Fields(paragraph) {
			if line != "" && len(line)+1+len(word) > width {
				b.WriteString(prefix + line + "\n")
				line = ""
			}
			line = strings.TrimSpace(line + " " + word)
		}
		b.WriteString(prefix + line + "\n")
	}
	return quotes.Replace(letters(b.String()))
}

// T-84: 文書から、ライセンスの種類を決める。許容しないものと、特定できないものも見分ける。
func TestT84_DetectsLicenseFromText(t *testing.T) {
	mit := fullText(t, "MIT")
	bsd := fullText(t, "BSD-3-Clause")
	noWarranty, _, ok := strings.Cut(mit, "THE SOFTWARE IS PROVIDED")
	if !ok {
		t.Fatal("準備の誤り: MIT の全文に、保証をしないことの段落がない")
	}

	type example struct{ name, text, want string }
	var examples []example
	for _, name := range []string{"MIT", "BSD-2-Clause", "BSD-3-Clause", "Apache-2.0", "ISC", "OFL-1.1", "EPL-2.0"} {
		examples = append(examples, example{name + " の全文", fullText(t, name), name})
	}
	examples = append(examples,
		example{"MIT の書き方の違い（//）", disguise(mit, "// ", 50, strings.ToUpper,
			strings.NewReplacer(`"SOFTWARE"`, "“SOFTWARE”", `"AS IS"`, "“AS IS”")), "MIT"},
		example{"MIT の書き方の違い（*）", "/*\n" + disguise(mit, " * ", 90, strings.ToLower,
			strings.NewReplacer(`"`, `'`)) + " */\n", "MIT"},
		example{"第3条が Google Inc. の BSD", replaceOnce(t, bsd, "Neither the name of the copyright holder nor", "Neither the name of Google Inc. nor"), "BSD-3-Clause"},
		example{"第3条が個人名の BSD", replaceOnce(t, bsd, "Neither the name of the copyright holder nor", "Neither the name of Jane Q. Example nor"), "BSD-3-Clause"},
		example{"Apache-2.0 の短い告知文", apacheNotice, "Apache-2.0"},
		example{"SPDX の ISC と MIT の全文", "SPDX-License-Identifier: ISC\n\n" + mit, "ISC"},
		example{"MIT と BSD-3-Clause の全文", mit + "\n" + bsd, "MIT AND BSD-3-Clause"},
		example{"GPL を副次的なライセンスとする EPL-2.0", replaceOnce(t, fullText(t, "EPL-2.0"),
			"{name license(s), version(s), and exceptions or additional permissions here}",
			"GNU General Public License, version 3 or later"), "EPL-2.0"},
	)
	for _, e := range examples {
		t.Run(e.name, func(t *testing.T) {
			got, ok := licenses.Detect([]byte(e.text))
			if !ok || got != e.want {
				t.Errorf("種類 = %q（特定 %v）, want %q", got, ok, e.want)
			}
		})
	}

	t.Run("GPL-3.0 の全文", func(t *testing.T) {
		got, ok := licenses.Detect([]byte(fullText(t, "GPL-3.0")))
		if !ok || got != "GPL-3.0" {
			t.Fatalf("種類 = %q（特定 %v）, want %q", got, ok, "GPL-3.0")
		}
		if recorded, allowed := licenses.Evaluate(got); allowed {
			t.Errorf("GPL-3.0 を許容し、%q と記載する", recorded)
		}
	})
	for _, name := range []string{"LGPL-3.0", "MPL-2.0"} {
		t.Run(name+" の全文", func(t *testing.T) {
			got, ok := licenses.Detect([]byte(fullText(t, name)))
			if !ok {
				return // 特定できないものとして扱ってもよい
			}
			if recorded, allowed := licenses.Evaluate(got); allowed {
				t.Errorf("種類 = %q を許容し、%q と記載する", got, recorded)
			}
		})
	}
	for _, e := range []struct{ name, text string }{
		{"保証をしないことの段落がない MIT", noWarranty},
		{"空の文書", ""},
		{"All rights reserved. だけ", "All rights reserved.\n"},
	} {
		t.Run(e.name, func(t *testing.T) {
			if got, ok := licenses.Detect([]byte(e.text)); ok {
				t.Errorf("種類 = %q, want 特定できない", got)
			}
		})
	}
}

// T-85: AND はすべてが許容する種類の場合だけ許容し、OR は最初に現れる許容する種類を選ぶ。
func TestT85_EvaluatesLicenseExpression(t *testing.T) {
	for _, e := range []struct {
		expr, want string // want が空なら許容しない
	}{
		{"MIT AND BSD-3-Clause", "MIT AND BSD-3-Clause"},
		{"MIT AND GPL-3.0-only", ""},
		{"EPL-2.0 OR GPL-3.0-or-later", "EPL-2.0"},
		{"GPL-3.0-or-later OR EPL-2.0", "EPL-2.0"},
		{"MIT OR Apache-2.0", "MIT"},
		{"Apache-2.0 OR MIT", "Apache-2.0"},
		{"GPL-2.0-only OR GPL-3.0-only", ""},
	} {
		t.Run(e.expr, func(t *testing.T) {
			recorded, allowed := licenses.Evaluate(e.expr)
			if allowed != (e.want != "") {
				t.Fatalf("許容 = %v（記載 %q）, want %v", allowed, recorded, e.want != "")
			}
			if allowed && recorded != e.want {
				t.Errorf("記載する種類 = %q, want %q", recorded, e.want)
			}
		})
	}
}

// T-87: 著作権表示の行を、条文の説明や記入用のひな形と区別する。
func TestT87_FindsCopyrightNotice(t *testing.T) {
	for _, e := range []struct {
		line string
		want bool
	}{
		{"Copyright (c) 2020 Example", true},
		{"© Example", true},
		{"(c) 2020 Example", true},
		{"Copyright Example Authors", true},
		{"Portions are Copyright 2019 Example.", true},
		{"The above copyright notice and this permission notice shall be included", false},
		{"(c) You must retain, in the Source form of any Derivative Works", false},
		{"2. Grant of Copyright License. Subject to the terms and conditions of", false},
		{"AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER", false},
		{"Copyright [yyyy] [name of copyright owner]", false},
	} {
		t.Run(e.line, func(t *testing.T) {
			text := "Example License\n\n" + e.line + "\n\nEnd of the document.\n"
			if got := licenses.HasCopyright([]byte(text)); got != e.want {
				t.Errorf("著作権表示 = %v, want %v: %q", got, e.want, e.line)
			}
		})
	}

	// 著作権表示のないソフトウェアは、補足がなければ問題になる。表示があれば問題にならない（対照）。
	mit := fullText(t, "MIT")
	const notice = "Copyright (c) 2020 Example Org"
	without := replaceOnce(t, mit, notice+"\n\n", "")
	software := func(text string) licenses.Software {
		return licenses.Software{
			Group: licenses.GroupModule, Name: "example.com/part", Version: "v1.0.0",
			Documents: []licenses.Document{{Name: "LICENSE", Role: licenses.RoleLicense, Text: []byte(text)}},
		}
	}
	supplement := licenses.Supplement{
		Name: "example.com/part", Version: "v1.0.0",
		Copyright: "Copyright 2021 Supplemented Author", CheckedAt: "https://example.com/part",
	}
	t.Run("著作権表示のあるソフトウェア", func(t *testing.T) {
		if _, p := licenses.Resolve(software(mit), "", nil); p != nil {
			t.Errorf("問題になる: %s", problemText(p))
		}
	})
	t.Run("著作権表示のないソフトウェア", func(t *testing.T) {
		_, p := licenses.Resolve(software(without), "", nil)
		if p == nil {
			t.Fatal("問題にならない")
		}
		if p.Name != "example.com/part" || p.Version != "v1.0.0" || p.Disallowed || p.Reason == "" {
			t.Errorf("問題 = %+v, want 名称、版、理由があり、許容しないライセンスではない", *p)
		}
	})
	t.Run("著作権表示を補足したソフトウェア", func(t *testing.T) {
		got, p := licenses.Resolve(software(without), "", []licenses.Supplement{supplement})
		if p != nil {
			t.Fatalf("問題になる: %s", problemText(p))
		}
		var all strings.Builder
		for _, d := range got.Documents {
			all.Write(d.Text)
		}
		if !strings.Contains(all.String(), supplement.Copyright) {
			t.Errorf("載せる文書に、補足した著作権表示がない:\n%s", all.String())
		}
	})
}
