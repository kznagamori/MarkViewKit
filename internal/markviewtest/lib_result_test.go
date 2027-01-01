package markviewtest

import (
	"encoding/base64"
	"encoding/json"
	"net/url"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"github.com/kznagamori/MarkViewKit/markview"
)

// T-49: 基準フォルダーの誤りを、種類に応じて扱うことを確かめる。相対パスは、実行したフォルダーから解決できてもエラーにする。
func TestT49_BaseDirErrors(t *testing.T) {
	f := libNewFiles(t)
	// どの相対パスも、実行したフォルダーから解決すると、画像のあるフォルダーになる。
	f.write(t, "docs/a.png", libPNG(t, 7))
	f.write(t, "work/docs/a.png", libPNG(t, 8))
	t.Chdir(f.path("work"))
	kit := markview.New()
	source := libAt3(libMarkdownImage("a.png"))

	// 対照: 同じ本文は、絶対パスなら変換できる。
	libWantLoaded(t, kit, libRender(t, kit, markview.Request{Source: source, BaseDir: f.path("docs")}), f.read(t, "docs/a.png"))

	for _, dir := range []string{"docs", "./docs", "../docs"} {
		t.Run("相対パス "+dir, func(t *testing.T) {
			res, err := kit.Render(markview.Request{Source: source, Settings: markview.Settings{Theme: "light"}, BaseDir: dir})
			if err == nil {
				t.Error("エラーが返らない")
			}
			if res != nil {
				t.Errorf("結果 = %+v, want nil", res)
			}
		})
	}
	for _, c := range []struct{ name, dir string }{{"ない絶対パス", f.path("none")}, {"空", ""}} {
		t.Run(c.name, func(t *testing.T) {
			res := libRender(t, kit, markview.Request{Source: source, BaseDir: c.dir})
			if h := libOne(t, libParse(t, res.HTML), "h1", libTag("h1")); libText(h) != "見出し" {
				t.Errorf("見出し = %q, want 見出し", libText(h))
			}
			libWantDenied(t, res, libUnreadable, "a.png")
		})
	}
}

// T-50: 結果に、重ならない識別子と、JSON に変換できる値が入ることを確かめる。
func TestT50_ResultIsJSON(t *testing.T) {
	kit := markview.New()
	f := libNewFiles(t)
	// View の一覧の中のキーも確かめるため、読めない画像を含める。
	req := markview.Request{Source: libAt3("a & b <b>c</b>\n\n" + libMarkdownImage("none.png")), BaseDir: f.base}

	t.Run("ID", func(t *testing.T) {
		seen := map[string]bool{}
		for range 1000 {
			id := libRender(t, kit, req).ID
			if !libKeyPattern.MatchString(id) {
				t.Fatalf("ID = %q, want 16桁の16進数", id)
			}
			if seen[id] {
				t.Fatalf("ID %q が重なった", id)
			}
			seen[id] = true
		}
	})

	res := libRender(t, kit, req)
	if n := len(libViewOf(res).Notices); n != 1 {
		t.Fatalf("通知 = %d 件, want 1件", n)
	}
	data, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	var top map[string]any
	if err := json.Unmarshal(data, &top); err != nil {
		t.Fatal(err)
	}
	t.Run("JSON のキー", func(t *testing.T) {
		var keys []string
		for k := range top {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		if want := []string{"html", "id", "view"}; !slices.Equal(keys, want) {
			t.Errorf("キー = %q, want %q", keys, want)
		}
		if view, ok := top["view"].(map[string]any); !ok || len(view) == 0 {
			t.Fatalf("view = %v, want 中身のあるオブジェクト", top["view"])
		}
		var walk func(path string, v any)
		walk = func(path string, v any) {
			switch v := v.(type) {
			case map[string]any:
				for k, c := range v {
					if k == "" || k[0] < 'a' || k[0] > 'z' {
						t.Errorf("%s の中のキー %q が小文字で始まらない", path, k)
					}
					walk(path+"."+k, c)
				}
			case []any:
				for _, c := range v {
					walk(path+"[]", c)
				}
			}
		}
		walk("view", top["view"])
	})
	t.Run("OS の種類", func(t *testing.T) {
		if got := libViewOf(res).Platform; got != libPlatform {
			t.Errorf("OS の種類 = %q, want %q", got, libPlatform)
		}
	})
	t.Run("JSON から戻した html", func(t *testing.T) {
		if top["html"] != res.HTML || res.HTML == "" {
			t.Errorf("html = %q, want %q", top["html"], res.HTML)
		}
	})
}

// T-51: GFM の記法を、同期元と同じ構造の HTML に変換することを確かめる。
func TestT51_GFMStructure(t *testing.T) {
	kit := markview.New()
	parse := func(t *testing.T, source string) *html.Node {
		t.Helper()
		return libParse(t, libRender(t, kit, markview.Request{Source: source}).HTML)
	}
	t.Run("表", func(t *testing.T) {
		table := libOne(t, parse(t, "| a | b | c |\n| :-- | :-: | --: |\n| 1 | 2 | 3 |\n"), "table", libTag("table"))
		for tag, texts := range map[string][]string{"th": {"a", "b", "c"}, "td": {"1", "2", "3"}} {
			cells := libAll(table, libTag(tag))
			if len(cells) != 3 {
				t.Fatalf("%s = %d 個, want 3個\n%s", tag, len(cells), libHTML(table))
			}
			for i, align := range []string{"left", "center", "right"} {
				if got, _ := libAttr(cells[i], "align"); got != align || libText(cells[i]) != texts[i] {
					t.Errorf("%s の %d 列目 = %q（align=%q）, want %q（align=%q）", tag, i+1, libText(cells[i]), got, texts[i], align)
				}
			}
		}
	})
	t.Run("タスクリスト", func(t *testing.T) {
		boxes := libAll(parse(t, "- [x] a\n- [ ] b\n"), libTag("input"))
		if len(boxes) != 2 {
			t.Fatalf("input = %d 個, want 2個", len(boxes))
		}
		for i, checked := range []bool{true, false} {
			kind, _ := libAttr(boxes[i], "type")
			if kind != "checkbox" || !libHas("disabled")(boxes[i]) || libHas("checked")(boxes[i]) != checked {
				t.Errorf("%d つ目 = %v, want disabled の checkbox、checked = %v", i+1, boxes[i].Attr, checked)
			}
		}
	})
	t.Run("取り消し線", func(t *testing.T) {
		if got := libText(libOne(t, parse(t, "~~a~~\n"), "del", libTag("del"))); got != "a" {
			t.Errorf("del の中 = %q, want a", got)
		}
	})
	t.Run("見出しの id", func(t *testing.T) {
		if got, _ := libAttr(libOne(t, parse(t, "# 概要\n"), "h1", libTag("h1")), "id"); got != "user-content-概要" {
			t.Errorf("id = %q, want user-content-概要", got)
		}
	})
	t.Run("Alert", func(t *testing.T) {
		root := parse(t, "> [!NOTE]\n> 本文\n")
		alert := libOne(t, root, "markdown-alert の要素", func(n *html.Node) bool {
			v, _ := libAttr(n, "class")
			return slices.Contains(strings.Fields(v), "markdown-alert")
		})
		if !strings.Contains(libText(alert), "本文") {
			t.Errorf("Alert の中 = %q, want 本文を含む", libText(alert))
		}
	})
	t.Run("脚注", func(t *testing.T) {
		root := parse(t, "a[^1]\n\n[^1]: b\n")
		follow := func(from *html.Node, what string) *html.Node {
			t.Helper()
			link := libOne(t, from, what, libTag("a"))
			href, _ := libAttr(link, "href")
			if !strings.HasPrefix(href, "#") || len(href) < 2 {
				t.Fatalf("%sの href = %q, want ページ内のリンク", what, href)
			}
			return libOne(t, root, what+"の移動先 "+href, func(n *html.Node) bool { id, _ := libAttr(n, "id"); return id == href[1:] })
		}
		ref := libOne(t, root, "sup", libTag("sup"))
		note := follow(ref, "脚注への移動のリンク")
		if !strings.Contains(libText(note), "b") {
			t.Errorf("脚注の中 = %q, want b を含む", libText(note))
		}
		if back := follow(note, "戻りのリンク"); back != ref && !slices.Contains(libAll(ref, func(*html.Node) bool { return true }), back) {
			t.Errorf("戻りのリンクの移動先 = <%s>, want 脚注の番号", back.Data)
		}
	})
	t.Run("コードの色付け", func(t *testing.T) {
		const code = "package main\n\n// a < b\nfunc main() { println(\"x\") }"
		pre := libOne(t, parse(t, "```go\n"+code+"\n```\n"), "pre", libTag("pre"))
		if got := strings.TrimSuffix(libText(pre), "\n"); got != code {
			t.Errorf("コードの文字 = %q, want %q", got, code)
		}
		colored := libAll(pre, func(n *html.Node) bool {
			class, _ := libAttr(n, "class")
			return n.Data == "span" && libText(n) == "package" && class != "" && class != "line" && class != "cl"
		})
		if len(colored) == 0 {
			t.Errorf("package に色付けの span がない\n%s", libHTML(pre))
		}
	})
	t.Run("tt", func(t *testing.T) {
		if got := libText(libOne(t, parse(t, "a <tt>b</tt>\n"), "tt", libTag("tt"))); got != "b" {
			t.Errorf("tt の中 = %q, want b", got)
		}
	})
}

// T-52: BOM と改行の種類が違っても同じ結果になり、不正なバイトを U+FFFD に置き換えることを確かめる。
func TestT52_EncodingAndNewlines(t *testing.T) {
	kit := markview.New()
	f := libNewFiles(t)
	lines := []string{"---", "title: 題", "---", "段落", libMarkdownImage("none.png")}
	join := func(ends ...string) string {
		var b strings.Builder
		for i, line := range lines {
			b.WriteString(line + ends[i%len(ends)])
		}
		return b.String()
	}
	// convert は、Front Matter と画像の行を確かめ、鍵を除いた HTML を返す。
	convert := func(t *testing.T, source string) string {
		t.Helper()
		res := libRender(t, kit, markview.Request{Source: source, BaseDir: f.base})
		root, v := libParse(t, res.HTML), libViewOf(res)
		libOne(t, root, "Front Matter", libClass("div", "front-matter"))
		if got := libNoticeLines(v.Notices); !slices.Equal(got, []int{5}) {
			t.Errorf("画像の行 = %v, want [5]", got)
		}
		if !strings.Contains(res.HTML, v.Key) {
			t.Fatalf("HTML に鍵がない\n%s", res.HTML)
		}
		return strings.ReplaceAll(res.HTML, v.Key, "KEY")
	}
	want := convert(t, join("\n"))
	for _, c := range []struct{ name, source string }{
		{"CRLF", join("\r\n")},
		{"CR だけ", join("\r")},
		{"3種類の混在", join("\r\n", "\r", "\n")},
		{"先頭に BOM", "\uFEFF" + join("\n")},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := convert(t, c.source); got != want {
				t.Errorf("HTML が LF の場合と違う\n got  %s\n want %s", got, want)
			}
		})
	}
	t.Run("不正なバイト", func(t *testing.T) {
		root := libParse(t, libRender(t, kit, markview.Request{Source: "前\xff後\n"}).HTML)
		if got := strings.TrimSpace(libText(root)); got != "前\uFFFD後" {
			t.Errorf("文字 = %q, want %q", got, "前\uFFFD後")
		}
	})
}

// libActive は、スクリプトとスタイルに当たる要素と属性を返す。
func libActive(root *html.Node) []string {
	var out []string
	for _, n := range libAll(root, func(*html.Node) bool { return true }) {
		if slices.Contains([]string{"script", "style", "link"}, n.Data) {
			out = append(out, "<"+n.Data+">")
		}
		for _, a := range n.Attr {
			if a.Key == "style" || strings.HasPrefix(a.Key, "on") {
				out = append(out, n.Data+"["+a.Key+"]")
			}
		}
	}
	return out
}

// libCheckActiveDetector は、対照として、libActive が決まった HTML から見つけられることを確かめる。
func libCheckActiveDetector(t *testing.T) {
	t.Helper()
	root := libParse(t, `<link rel="a"><style>b</style><script>c</script><p style="d" onclick="e">f</p>`)
	if got, want := libActive(root), []string{"<link>", "<style>", "<script>", "p[style]", "p[onclick]"}; !slices.Equal(got, want) {
		t.Fatalf("対照: 見つけたもの = %q, want %q", got, want)
	}
}

// T-53: 本文の HTML に、CSS と JavaScript を埋め込まないことを確かめる。
func TestT53_NoEmbeddedStyleOrScript(t *testing.T) {
	libCheckActiveDetector(t)
	const source = "# 見出し\n\n```go\npackage main\n```\n\n" +
		"```mermaid\ngraph TD\nA-->B\n```\n\n```plantuml\n@startuml\nA -> B\n@enduml\n```\n\n" +
		"```wavedrom\n{ signal: [{ name: \"a\", wave: \"p.\" }] }\n```\n\n" +
		"文の $x$ と式\n\n$$\ny\n$$\n\n| a | b |\n| --- | :-: |\n| 1 | 2 |\n"
	for _, github := range []string{"off", "on"} {
		t.Run("GitHub view "+github, func(t *testing.T) {
			res := libRender(t, markview.New(), markview.Request{Source: source, Settings: markview.Settings{GitHubView: github}})
			root := libParse(t, res.HTML)
			if got := libActive(root); len(got) != 0 {
				t.Errorf("CSS か JavaScript がある: %q", got)
			}
			for what, match := range map[string]func(*html.Node) bool{
				"見出し":         libTag("h1"),
				"コードブロック":     libClass("div", "code-block"),
				"色付けしたコード":    func(n *html.Node) bool { return n.Data == "pre" && strings.Contains(libText(n), "package main") },
				"Mermaid の図":  libHas("data-mermaid"),
				"PlantUML の図": libHas("data-plantuml"),
				"WaveDrom の図": libHas("data-wavedrom"),
				"行内の数式":       libClass("span", "math-inline"),
				"独立した数式":      libClass("div", "math-block"),
				"表":           libTag("table"),
			} {
				if len(libAll(root, match)) == 0 {
					t.Errorf("対照: %sがない\n%s", what, res.HTML)
				}
			}
		})
	}
}

// T-54: 危険な要素、属性、URL を取り除き、安全な要素は残すことを確かめる。
func TestT54_RemovesDangerousContent(t *testing.T) {
	libCheckActiveDetector(t)
	f := libNewFiles(t)
	kit := markview.New()
	parse := func(t *testing.T, source string) *html.Node {
		t.Helper()
		return libParse(t, libRender(t, kit, markview.Request{Source: source, BaseDir: f.base}).HTML)
	}
	for _, c := range []struct{ tag, source string }{
		{"script", "<script>alert(1)</script>"},
		{"style", "<style>body { display: none }</style>"},
		{"iframe", `<iframe src="https://example.com/"></iframe>`},
		{"object", `<object data="a.swf">x</object>`},
		{"embed", `<embed src="a.swf">`},
		{"form", `<form action="https://example.com/"><b>x</b></form>`},
		{"base", `<base href="https://example.com/">`},
		{"meta", `<meta http-equiv="refresh" content="0;url=https://example.com/">`},
		{"svg", `<svg width="9"><circle r="1"></circle></svg>`},
	} {
		t.Run("要素 "+c.tag, func(t *testing.T) {
			// 対照: 同じ調べ方で、本文に書いた要素を見つけられる。
			libOne(t, libParse(t, c.source), "対照: "+c.tag, libTag(c.tag))
			if root := parse(t, c.source+"\n\n後の段落\n"); len(libAll(root, libTag(c.tag))) != 0 {
				t.Errorf("%s の要素がある\n%s", c.tag, libHTML(root))
			} else if !strings.Contains(libText(root), "後の段落") {
				t.Errorf("後の段落がない\n%s", libHTML(root))
			}
		})
	}
	for _, c := range []struct{ name, source string }{
		{"img の onerror", `<img src="a.png" onerror="alert(1)">`},
		{"読める img の onerror", `<img src="images/a.png" onerror="alert(1)">`},
		{"div の onclick", `<div onclick="alert(1)">x</div>`},
		{"div の style", `<div style="position:fixed">x</div>`},
	} {
		t.Run("属性 "+c.name, func(t *testing.T) {
			root := parse(t, c.source+"\n")
			if got := libActive(root); len(got) != 0 {
				t.Errorf("危険な属性がある: %q", got)
			}
			if len(libAll(root, func(n *html.Node) bool { return n.Data == "img" || n.Data == "div" || libFrame(n) })) == 0 {
				t.Errorf("要素そのものがない\n%s", libHTML(root))
			}
		})
	}
	for _, c := range []struct{ name, source string }{
		{"javascript:", `<a href="javascript:alert(1)">x</a>`},
		{"大文字を混ぜた javascript:", `<a href="JaVaScRiPt:alert(1)">x</a>`},
		{"Markdown の javascript:", `[x](javascript:alert(1))`},
		{"vbscript:", `<a href="vbscript:msgbox(1)">x</a>`},
	} {
		t.Run("リンク "+c.name, func(t *testing.T) {
			root := parse(t, c.source+"\n\n[対照](https://example.com/)\n")
			var hrefs []string
			for _, n := range libAll(root, libHas("href")) {
				v, _ := libAttr(n, "href")
				hrefs = append(hrefs, v)
			}
			if want := []string{"https://example.com/"}; !slices.Equal(hrefs, want) {
				t.Errorf("href = %q, want 対照の %q だけ", hrefs, want)
			}
			if !strings.Contains(libText(root), "x") {
				t.Errorf("リンクの文字がない\n%s", libHTML(root))
			}
		})
	}
	t.Run("data: の SVG", func(t *testing.T) {
		svg := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`))
		png := "data:image/png;base64," + base64.StdEncoding.EncodeToString(libPNG(t, 1))
		root := parse(t, "![a]("+svg+")\n\n![対照]("+png+")\n")
		var data []string
		for _, n := range libAll(root, func(*html.Node) bool { return true }) {
			for _, a := range n.Attr {
				if strings.HasPrefix(strings.ToLower(a.Val), "data:") {
					data = append(data, a.Val)
				}
			}
		}
		if !slices.Equal(data, []string{png}) {
			t.Errorf("data: の URL = %q, want 対照の PNG だけ", data)
		}
	})
	t.Run("枠の代替テキスト", func(t *testing.T) {
		root := parse(t, `<img src="none.png" alt="&quot;&gt;&lt;script&gt;alert(1)&lt;/script&gt;">`+"\n")
		if got, want := libText(libOne(t, root, "枠", libFrame)), `"><script>alert(1)</script>`; got != want {
			t.Errorf("枠の文字 = %q, want %q", got, want)
		}
		if len(libAll(root, libTag("script"))) != 0 {
			t.Errorf("script の要素がある\n%s", libHTML(root))
		}
	})
	t.Run("対照: 安全な要素は残る", func(t *testing.T) {
		root := parse(t, "<b>太字</b> <kbd>Ctrl</kbd>\n\n<details><summary>題</summary>中</details>\n")
		for _, tag := range []string{"b", "kbd", "details"} {
			libOne(t, root, tag, libTag(tag))
		}
	})
}

// T-55: 本文に書かれた内部用の目印を信用しないことを確かめる。
func TestT55_ForgedMarksAreIgnored(t *testing.T) {
	const forged = "0123456789abcdef"
	f := libNewFiles(t)
	kit := markview.New()
	render := func(t *testing.T, source string) (*html.Node, libView) {
		t.Helper()
		res := libRender(t, kit, markview.Request{Source: source, BaseDir: f.base})
		return libParse(t, res.HTML), libViewOf(res)
	}
	// keys は、属性 attr の値の鍵の部分を返す。
	keys := func(root *html.Node, attr string) []string {
		var out []string
		for _, n := range libAll(root, libHas(attr)) {
			v, _ := libAttr(n, attr)
			key, _, _ := strings.Cut(v, ":")
			out = append(out, key)
		}
		return out
	}
	t.Run("段落の行の目印", func(t *testing.T) {
		root, v := render(t, `<p data-mvk-line="`+forged+`:99">x</p>`+"\n\n$y$\n")
		if v.Key == forged {
			t.Fatal("View の鍵が、本文に書いた値と同じである")
		}
		if got := libLines(root, v.Key, libHas("data-mvk-line")); slices.Contains(got, 99) {
			t.Errorf("View の鍵に合う行 = %v, want 99 を含まない", got)
		}
		// 対照: 本当の目印は、同じ調べ方で見つかる。
		if got := libLines(root, v.Key, libClass("span", "math-inline")); !slices.Equal(got, []int{3}) {
			t.Errorf("対照: 数式の行 = %v, want [3]", got)
		}
	})
	t.Run("画像と数式の行の目印", func(t *testing.T) {
		root, v := render(t, libAt3(`<img src="none.png" data-mvk-line="`+forged+`:99">`+"\n\n"+
			`文 <span class="math-inline" data-mvk-line="`+forged+`:99">x</span>`))
		if got := libNoticeLines(v.Notices); !slices.Equal(got, []int{3}) {
			t.Errorf("通知の行 = %v, want [3]", got)
		}
		if got := libLines(root, v.Key, libClass("span", "math-inline")); !slices.Equal(got, []int{5}) {
			t.Errorf("数式の行 = %v, want [5]", got)
		}
		for _, n := range libAll(root, libHas("data-mvk-line")) {
			if got, _ := libAttr(n, "data-mvk-line"); strings.HasSuffix(got, ":99") {
				t.Errorf("99 を持つ目印がある: %q", got)
			}
		}
	})
	t.Run("リンク先の目印", func(t *testing.T) {
		root, v := render(t, `<a href="a.md" data-link="`+forged+`:evil">x</a>`+"\n")
		if got, _ := libAttr(libOne(t, root, "a", libTag("a")), "data-link"); got != v.Key+":a.md" {
			t.Errorf("data-link = %q, want %q", got, v.Key+":a.md")
		}
	})
	t.Run("図のブロックの形", func(t *testing.T) {
		root, v := render(t, `<div class="code-block" data-lang="mermaid" data-mermaid="1" data-ref="`+forged+
			`:mermaid:0" data-source="graph TD"><pre class="mermaid-source">graph TD</pre></div>`+
			"\n\n```mermaid\ngraph LR\n```\n")
		genuine := 0
		for _, key := range keys(root, "data-ref") {
			if key == v.Key {
				genuine++
			}
		}
		// 対照を兼ねて、本物のコードブロックの1つだけが、View の鍵を持つ。
		if genuine != 1 {
			t.Errorf("View の鍵を持つ data-ref = %d 個, want 本物の1個\n%s", genuine, libHTML(root))
		}
	})
	t.Run("/__local/ の画像", func(t *testing.T) {
		abs := f.path("outside/b.png")
		src := "/__local/" + url.PathEscape(filepath.ToSlash(abs))
		for _, outside := range []bool{false, true} {
			res := libRender(t, kit, markview.Request{Source: libAt3(libMarkdownImage(src)), BaseDir: f.base, AllowOutsideImages: outside})
			libWantFrame(t, res)
		}
		// 対照: 許可があり、絶対パスで書けば、同じ画像を取得できる。
		libCheckImage(t, kit, markview.Request{BaseDir: f.base, AllowOutsideImages: true}, libSlashText(abs), "", f.read(t, "outside/b.png"))
	})
	t.Run("署名のない画像の URL", func(t *testing.T) {
		content := base64.RawURLEncoding.EncodeToString([]byte(`["images/a.png","",true]`))
		src := "/__markview/image/" + content + "." + strings.Repeat("0123456789abcdef", 4)
		libWantFrame(t, libRender(t, kit, markview.Request{Source: libAt3(libHTMLImage(src)), BaseDir: f.base}))
	})
	t.Run("変換ごとに鍵が違う", func(t *testing.T) {
		_, first := render(t, "本文\n")
		_, second := render(t, "本文\n")
		if first.Key == second.Key {
			t.Errorf("2回の変換の鍵が、どちらも %q である", first.Key)
		}
	})
}

// T-56: 本文に含まれる図と数式の種類だけを「ある」とし、図のブロックに鍵と元の定義を付けることを確かめる。
func TestT56_NeedsOnlyUsedParts(t *testing.T) {
	type needs struct{ Mermaid, PlantUML, WaveDrom, Math bool }
	const (
		mermaid  = "graph TD\nA[\"<b> & 'x'\"] --> B"
		plantuml = "@startuml\nA -> B : \"a\" <b>\n@enduml"
		wavedrom = "{ signal: [{ name: \"a\", wave: \"p.\" }] }"
	)
	for _, c := range []struct {
		name, source string
		want         needs
		attr, kind   string // 図のブロックの属性と、data-ref の種類
		definition   string
	}{
		{"段落だけ", "段落\n", needs{}, "", "", ""},
		{"Mermaid", "```mermaid\n" + mermaid + "\n```\n", needs{Mermaid: true}, "data-mermaid", "mermaid", mermaid},
		{"PlantUML", "```plantuml\n" + plantuml + "\n```\n", needs{PlantUML: true}, "data-plantuml", "plantuml", plantuml},
		{"WaveDrom", "```wavedrom\n" + wavedrom + "\n```\n", needs{WaveDrom: true}, "data-wavedrom", "wavedrom", wavedrom},
		{"行内の数式", "文 $x$ 文\n", needs{Math: true}, "", "", ""},
		{"pre の lang", "<pre lang=\"mermaid\">\ngraph TD\n</pre>\n", needs{Mermaid: true}, "data-mermaid", "mermaid", "graph TD"},
		{"表のセルの数式", "<table>\n<tr>\n<td>$x$</td>\n</tr>\n</table>\n", needs{Math: true}, "", "", ""},
		{"text のコードブロック", "```text\n$x$\ngraph TD\n```\n", needs{}, "", "", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			res := libRender(t, markview.New(), markview.Request{Source: c.source})
			v := libViewOf(res)
			if got := (needs{v.Mermaid, v.PlantUML, v.WaveDrom, v.Math}); got != c.want {
				t.Errorf("「ある」もの = %+v, want %+v", got, c.want)
			}
			if c.attr == "" {
				return
			}
			block := libOne(t, libParse(t, res.HTML), "図のブロック", libHas(c.attr))
			if ref, _ := libAttr(block, "data-ref"); !strings.HasPrefix(ref, v.Key+":"+c.kind+":") {
				t.Errorf("data-ref = %q, want %q で始まる", ref, v.Key+":"+c.kind+":")
			}
			if got, _ := libAttr(block, "data-source"); got != c.definition {
				t.Errorf("data-source = %q, want %q", got, c.definition)
			}
		})
	}
}

// T-57: PlantUML の取り込みの指定だけを拒み、元の定義を残すことを確かめる。
func TestT57_PlantUMLIncludeIsRejected(t *testing.T) {
	for _, c := range []struct {
		line     string
		rejected bool
	}{
		{"!include https://example.com/a.puml", true},
		{"!includeurl https://example.com/a.puml", true},
		{"!includesub a.puml!PART", true},
		{"!import a.zip", true},
		{"!INCLUDE a.puml", true},
		{"  !include a.puml", true},
		{"!theme plain from https://example.com", true},
		{"!theme plain", false},
		{"note: !include とは", false},
		{"' !include a.puml", false},
	} {
		t.Run(c.line, func(t *testing.T) {
			definition := "@startuml\n" + c.line + "\nA -> B\n@enduml"
			res := libRender(t, markview.New(), markview.Request{Source: "```plantuml\n" + definition + "\n```\n"})
			block := libOne(t, libParse(t, res.HTML), "図のブロック", libClass("div", "code-block"))
			reason, hasReason := libAttr(block, "data-puml-error")
			drawn := libHas("data-plantuml")(block)
			if c.rejected && (reason != "include" || drawn) {
				t.Errorf("data-puml-error = %q, data-plantuml = %v, want include と、なし", reason, drawn)
			}
			if !c.rejected && (hasReason || !drawn) {
				t.Errorf("data-puml-error = %q, data-plantuml = %v, want なしと、あり", reason, drawn)
			}
			if got, _ := libAttr(block, "data-source"); got != definition {
				t.Errorf("data-source = %q, want %q", got, definition)
			}
		})
	}
}

// T-61: 本文に書かれたとおりのリンク先を、目印に残すことを確かめる。
func TestT61_LinkKeepsWrittenTarget(t *testing.T) {
	const encoded = "%E6%97%A5%E6%9C%AC%E8%AA%9E.md" // 日本語.md
	for _, c := range []struct {
		name, source, github, href, written string
	}{
		{"Markdown の日本語", "[文書](日本語.md)\n", "off", encoded, "日本語.md"},
		{"生 HTML の日本語", "<a href=\"日本語.md\">文書</a>\n", "off", encoded, "日本語.md"},
		{"外部の URL", "[サイト](https://example.com/?a=1&b=2)\n", "off", "https://example.com/?a=1&b=2", "https://example.com/?a=1&b=2"},
		{"符号化済み", "[文書](a%20b.md)\n", "off", "a%20b.md", "a%20b.md"},
		{"www だけ", "www.example.com\n", "off", "http://www.example.com", "www.example.com"},
		{"メールアドレス", "user@example.com\n", "off", "mailto:user@example.com", "user@example.com"},
		{"TOML の Front Matter", "+++\ntitle = \"[文書](日本語.md)\"\n+++\n\n本文\n", "on", encoded, "日本語.md"},
	} {
		t.Run(c.name, func(t *testing.T) {
			res := libRender(t, markview.New(), markview.Request{Source: c.source, Settings: markview.Settings{GitHubView: c.github}})
			link := libOne(t, libParse(t, res.HTML), "a", libTag("a"))
			if got, _ := libAttr(link, "href"); got != c.href {
				t.Errorf("href = %q, want %q", got, c.href)
			}
			if got, want := libFirst(libAttr(link, "data-link")), libViewOf(res).Key+":"+c.written; got != want {
				t.Errorf("data-link = %q, want %q", got, want)
			}
		})
	}
	t.Run("javascript:", func(t *testing.T) {
		res := libRender(t, markview.New(), markview.Request{Source: "<a href=\"javascript:alert(1)\">x</a>\n"})
		if got := libAll(libParse(t, res.HTML), libHas("href")); len(got) != 0 {
			t.Errorf("href を持つ要素 = %d 個, want なし\n%s", len(got), res.HTML)
		}
	})
}

// libFirst は、2つの戻り値の1つ目を返す。
func libFirst(v string, _ bool) string { return v }

var libFrameURLPattern = regexp.MustCompile(`^/__markview/a/([^/?]+)/frame\.html\?images=(self|external)$`)
