package markviewtest

import (
	"slices"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"github.com/kznagamori/MarkViewKit/markview"
)

var (
	libInlineMath = libClass("span", "math-inline")
	libBlockMath  = libClass("div", "math-block")
	libCodeBlock  = libClass("div", "code-block")
)

// libLineCase は、行番号の例。本文は3行目から始まる。
type libLineCase struct {
	name, content string
	match         func(*html.Node) bool // 目印を調べる図と数式。nil なら調べない
	lines         []int                 // match に合う要素の行（文書の順）
	images        []int                 // none.png の画像の行（文書の順）
}

// T-58: エラーになりうる箇所のすべてに、その箇所の本文の行番号が付くことを確かめる。
func TestT58_LineNumbers(t *testing.T) {
	f := libNewFiles(t)
	kit := markview.New()
	render := func(t *testing.T, source string) (*html.Node, libView) {
		t.Helper()
		res := libRender(t, kit, markview.Request{Source: source, BaseDir: f.base})
		return libParse(t, res.HTML), libViewOf(res)
	}
	for _, c := range []libLineCase{
		{"Mermaid", "```mermaid\ngraph TD\n```", libHas("data-mermaid"), []int{3}, nil},
		{"PlantUML", "```plantuml\n@startuml\nA -> B\n@enduml\n```", libHas("data-plantuml"), []int{3}, nil},
		{"WaveDrom", "```wavedrom\n{ signal: [] }\n```", libHas("data-wavedrom"), []int{3}, nil},
		{"math のコードブロック", "```math\nx\n```", libBlockMath, []int{3}, nil},
		{"リストの項目の中", "- a\n\n  ```mermaid\n  graph TD\n  ```", libHas("data-mermaid"), []int{5}, nil},
		{"引用の中", "> a\n>\n> ```mermaid\n> graph TD\n> ```", libHas("data-mermaid"), []int{5}, nil},
		{"拒んだ PlantUML", "```plantuml\n@startuml\n!include a.puml\n@enduml\n```", libHas("data-puml-error"), []int{3}, nil},
		{"空の Mermaid", "```mermaid\n```", libCodeBlock, []int{3}, nil},
		{"空の PlantUML", "```plantuml\n```", libCodeBlock, []int{3}, nil},
		{"空の WaveDrom", "```wavedrom\n```", libCodeBlock, []int{3}, nil},
		{"pre の mermaid", "<pre lang=\"mermaid\">\ngraph TD\n</pre>", libHas("data-mermaid"), []int{3}, nil},
		{"pre の math", "<pre lang=\"math\">\nx\n</pre>", libBlockMath, []int{3}, nil},
		{"段落の途中の数式と画像", "1行目\n2行目の $x$ です\n3行目の ![a](none.png) です", libInlineMath, []int{4}, []int{5}},
		{"同じ行の2つの数式", "式 $x$ と $y$ です", libInlineMath, []int{3, 3}, nil},
		{"4行の数式", "$$\nx\ny\n$$", libBlockMath, []int{3}, nil},
		{"表のセルの数式", "<table>\n<tr>\n<td>a</td>\n<td>$x$</td>\n</tr>\n</table>", libInlineMath, []int{6}, nil},
		{"div の中の img", "<div>\n<img src=\"none.png\">\n</div>", nil, nil, []int{4}},
		{"div の中の image", "<div>\n<image src=\"none.png\">\n</div>", nil, nil, []int{4}},
		{"段落の途中の生 HTML", "1行目\n2行目の <span class=\"math-inline\">x</span> です\n3行目の <img src=\"none.png\"> です", libInlineMath, []int{4}, []int{5}},
		{"HTML ブロックの中の数式の要素", "<div>\n<span class=\"math-inline\">x</span>\n</div>", libInlineMath, []int{4}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			source := libAt3(c.content)
			root, v := render(t, source)
			if c.match != nil {
				if got := libLines(root, v.Key, c.match); !slices.Equal(got, c.lines) {
					t.Errorf("行 = %v, want %v（-1 は目印がないもの）\n%s", got, c.lines, libHTML(root))
				}
			}
			if got := libNoticeLines(v.Notices); !slices.Equal(got, c.images) {
				t.Errorf("読めない画像の通知の行 = %v, want %v", got, c.images)
			}
			if len(c.images) == 0 {
				return
			}
			// 読める画像では、<img> に付ける属性を調べる。
			root, v = render(t, strings.ReplaceAll(source, "none.png", "images/a.png"))
			if got := libLines(root, v.Key, libTag("img")); !slices.Equal(got, c.images) {
				t.Errorf("読める画像の行 = %v, want %v（-1 は目印がないもの）\n%s", got, c.images, libHTML(root))
			}
			if len(v.Notices) != 0 {
				t.Errorf("読める画像の通知 = %+v, want なし", v.Notices)
			}
		})
	}
	t.Run("picture", func(t *testing.T) {
		root, v := render(t, libAt3("<picture>\n<source srcset=\"../outside/b.png\">\n<img src=\"images/a.png\">\n</picture>"))
		if got := libNoticeLines(v.Notices); !slices.Equal(got, []int{3}) {
			t.Errorf("通知の行 = %v, want [3]", got)
		}
		if got := libLines(root, v.Key, libTag("img")); !slices.Equal(got, []int{3}) {
			t.Errorf("img の行 = %v, want [3]（-1 は目印がないもの）\n%s", got, libHTML(root))
		}
	})
}

// T-59: Front Matter のある本文でも、渡された本文の行で数えることを確かめる。
func TestT59_LineNumbersWithFrontMatter(t *testing.T) {
	f := libNewFiles(t)
	for _, c := range []struct {
		name, source, github string
		match                func(*html.Node) bool
		lines, images        []int
	}{
		{"YAML の後の画像", "---\na: 1\nb: 2\n---\n\n![a](none.png)\n", "off", nil, nil, []int{6}},
		{"YAML の後の Mermaid", "---\na: 1\nb: 2\n---\n\n```mermaid\ngraph TD\n```\n", "off", libHas("data-mermaid"), []int{6}, nil},
		{"YAML の後の、同じ名前のクラスの中の画像", "---\na: 1\nb: 2\n---\n\n<div class=\"front-matter-body\">\n\n![a](none.png)\n\n</div>\n", "off", nil, nil, []int{8}},
		{"TOML の後の画像", "+++\na = 1\nb = 2\n+++\n\n![a](none.png)\n", "off", nil, nil, []int{6}},
		{"TOML の後の Mermaid", "+++\na = 1\nb = 2\n+++\n\n```mermaid\ngraph TD\n```\n", "off", libHas("data-mermaid"), []int{6}, nil},
		{"TOML の中の数式と画像", "+++\ntitle = \"a $x$ ![i](none.png)\"\n+++\n\n本文\n", "on", libHas("data-math-only-github"), []int{1}, []int{1}},
		{"YAML の中の数式", "---\ntitle: a $x$\n---\n\n本文\n", "on", libHas("data-math-only-github"), []int{1}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			res := libRender(t, markview.New(), markview.Request{Source: c.source, Settings: markview.Settings{GitHubView: c.github}, BaseDir: f.base})
			root, v := libParse(t, res.HTML), libViewOf(res)
			if c.match != nil {
				if got := libLines(root, v.Key, c.match); !slices.Equal(got, c.lines) {
					t.Errorf("行 = %v, want %v（-1 は目印がないもの）\n%s", got, c.lines, res.HTML)
				}
			}
			if got := libNoticeLines(v.Notices); !slices.Equal(got, c.images) {
				t.Errorf("画像の通知の行 = %v, want %v", got, c.images)
			}
		})
	}
}

// T-60: 行番号を足しても、同期元が取り除く属性のない画像を残さないことを確かめる。
func TestT60_EmptyImageStaysRemoved(t *testing.T) {
	render := func(t *testing.T, image string) (*html.Node, libView) {
		t.Helper()
		res := libRender(t, markview.New(), markview.Request{Source: libAt3(image + "\n\n後の段落")})
		return libParse(t, res.HTML), libViewOf(res)
	}
	for _, image := range []string{`<img>`, `<img onerror="alert(1)">`} {
		t.Run(image, func(t *testing.T) {
			root, _ := render(t, image)
			if n := len(libAll(root, func(n *html.Node) bool { return n.Data == "img" || libFrame(n) })); n != 0 {
				t.Errorf("img と枠 = %d 個, want なし\n%s", n, libHTML(root))
			}
			paragraphs := libAll(root, libTag("p"))
			if len(paragraphs) != 1 || libText(paragraphs[0]) != "後の段落" {
				t.Errorf("p = %d 個, want 後の段落の1個だけ\n%s", len(paragraphs), libHTML(root))
			}
		})
	}
	t.Run(`<img alt="a">`, func(t *testing.T) {
		root, v := render(t, `<img alt="a">`)
		if alt, _ := libAttr(libOne(t, root, "img", libTag("img")), "alt"); alt != "a" {
			t.Errorf("alt = %q, want a", alt)
		}
		if got := libLines(root, v.Key, libTag("img")); !slices.Equal(got, []int{3}) {
			t.Errorf("行 = %v, want [3]（-1 は目印がないもの）", got)
		}
	})
}
