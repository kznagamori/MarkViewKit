package licenses_test

// このファイルは、ライセンスの走査のテスト（T-84〜T-96）で共有する準備を持つ。

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/kznagamori/MarkViewKit/internal/licenses"
)

// fullText は、testdata/texts/ にある、ライセンスの全文を返す。
func fullText(t testing.TB, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "texts", name+".txt"))
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}

// replaceOnce は、text の中に1つだけある old を new に変える。
func replaceOnce(t testing.TB, text, old, new string) string {
	t.Helper()
	if n := strings.Count(text, old); n != 1 {
		t.Fatalf("準備の誤り: %q が %d 個ある", old, n)
	}
	return strings.Replace(text, old, new, 1)
}

// apacheNotice は、全文のない、Apache-2.0 の短い告知文。
const apacheNotice = `Copyright 2020 Example Org

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
`

// problemText は、問題の内容を、失敗の表示のために1行にする。
func problemText(p *licenses.Problem) string {
	if p == nil {
		return "（問題なし）"
	}
	return strings.Join([]string{p.Name, p.Version, p.License, p.Reason}, " | ")
}

// documentNames は、文書の名前を順に返す。
func documentNames(docs []licenses.Document) []string {
	names := []string{}
	for _, d := range docs {
		names = append(names, d.Name)
	}
	return names
}

// ---- THIRD-PARTY-LICENSES.txt の読み取り ----

// listed は、ライセンスファイルに記載された1つのソフトウェア。
type listed struct {
	Name, Version, License string
	Body                   string // 区切りの行の後から、次のソフトウェアの前の空行の手前まで
}

var listedHeader = regexp.MustCompile(`(?m)^-{80}\n(.+)\nVersion: (.+)\nLicense: (.+)\n-{80}\n`)

// parseListing は、ライセンスファイルの全文の部分を、ソフトウェアごとに分ける。
func parseListing(t testing.TB, text string) []listed {
	t.Helper()
	at := listedHeader.FindAllStringSubmatchIndex(text, -1)
	if len(at) == 0 {
		t.Fatalf("ソフトウェアの記載が1つもない:\n%s", text)
	}
	var list []listed
	for i, m := range at {
		body := text[m[1]:]
		if i+1 < len(at) {
			next, ok := strings.CutSuffix(text[m[1]:at[i+1][0]], "\n\n")
			if !ok {
				t.Errorf("%s の後に空行がない", text[m[2]:m[3]])
			}
			body = next + "\n"
		}
		list = append(list, listed{text[m[2]:m[3]], text[m[4]:m[5]], text[m[6]:m[7]], body})
	}
	return list
}

// ---- フォント ----

// fontName は、フォントの名前の表の1項目。
type fontName struct {
	mac  bool // true なら Macintosh 用（Mac OS Roman）、false なら Windows 用（UTF-16）
	id   uint16
	text string
}

// macRoman は、テストで使う、ASCII ではない文字の Mac OS Roman の番号。
var macRoman = map[rune]byte{'©': 0xA9, 'é': 0x8E}

// fontFile は、名前の表だけを持つ .ttf を作る。names は id の順に並べておく。
func fontFile(t testing.TB, names ...fontName) []byte {
	t.Helper()
	be := binary.BigEndian
	var records, storage []byte
	for _, n := range names {
		var data []byte
		platform, encoding, language := uint16(3), uint16(1), uint16(0x0409)
		if n.mac {
			platform, encoding, language = 1, 0, 0
			for _, r := range n.text {
				b, ok := macRoman[r]
				switch {
				case r < 0x80:
					b = byte(r)
				case !ok:
					t.Fatalf("準備の誤り: %q の番号がない", r)
				}
				data = append(data, b)
			}
		} else {
			for _, u := range utf16.Encode([]rune(n.text)) {
				data = be.AppendUint16(data, u)
			}
		}
		for _, v := range []uint16{platform, encoding, language, n.id, uint16(len(data)), uint16(len(storage))} {
			records = be.AppendUint16(records, v)
		}
		storage = append(storage, data...)
	}
	var table []byte
	for _, v := range []uint16{0, uint16(len(names)), uint16(6 + len(records))} {
		table = be.AppendUint16(table, v)
	}
	table = append(append(table, records...), storage...)
	length := len(table)
	for len(table)%4 != 0 {
		table = append(table, 0)
	}
	var sum uint32
	for i := 0; i < len(table); i += 4 {
		sum += be.Uint32(table[i:])
	}

	font := be.AppendUint32(nil, 0x00010000)
	for _, v := range []uint16{1, 16, 0, 0} { // 表の数と、二分探索のための値
		font = be.AppendUint16(font, v)
	}
	font = append(font, "name"...)
	for _, v := range []uint32{sum, 28, uint32(length)} {
		font = be.AppendUint32(font, v)
	}
	return append(font, table...)
}
