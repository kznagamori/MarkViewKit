package sync

import (
	"io/fs"

	"github.com/kznagamori/MarkViewKit/internal/template"
)

// Kind は、生成したファイルの種類（D-12、D-17）。manifest.json にも、この値を書く。
type Kind string

// ファイルの種類。
const (
	KindCopied    Kind = "copied"    // 写した
	KindRewritten Kind = "rewritten" // 写して、書き換えた
	KindReplaced  Kind = "replaced"  // 差し替えた
	KindAdded     Kind = "added"     // 加えた
	KindGenerated Kind = "generated" // 作成した
)

// Plan は、取り込みの一覧（D-12）。
type Plan struct {
	Items []Item
}

// Item は、取り込みの一覧の1項目。
type Item struct {
	Kind     Kind
	Source   string // 同期元のパス（/ 区切り）。加える項目では空。最後が /* や /*.go なら直下の当てはまるファイル、/** なら下のすべて
	Target   string // markview/ からの相対パス。Source が * を含む場合はフォルダー
	Template string // 差し替える項目、加える項目、frame.html のひな形の、Templates の中のパス

	Rewrites []Rewrite // 書き換える箇所

	From   string // この版以上で使う（空なら制限なし）
	Before string // この版より前で使う（空なら制限なし）
}

// Rewrite は、書き換える箇所。見つかった数が Count と違えば失敗とする。
// import パスの置き換えは、どの Go のファイルにも行うので、ここには書かない。
type Rewrite struct {
	Old   string
	New   string
	Count int
}

// AppliesTo は、tag の版でこの項目を使うかを返す。SemVer として読めないタグはエラーとする。
func (it Item) AppliesTo(tag string) (bool, error) {
	version, err := parseSemver(tag)
	if err != nil {
		return false, err
	}
	for _, limit := range []struct {
		tag   string
		after bool // この版以上で使う
	}{{it.From, true}, {it.Before, false}} {
		if limit.tag == "" {
			continue
		}
		edge, err := parseSemver(limit.tag)
		if err != nil {
			return false, err
		}
		if (version.compare(edge) >= 0) != limit.after {
			return false, nil
		}
	}
	return true, nil
}

// DefaultPlan は、go_MarkView の取り込みの一覧を返す（D-12）。
func DefaultPlan() Plan {
	var items []Item
	add := func(target string) { // MarkViewKit だけにあるファイル
		items = append(items, Item{Kind: KindAdded, Target: target, Template: target + ".tmpl"})
	}
	take := func(kind Kind, source, target string, rewrites ...Rewrite) {
		items = append(items, Item{Kind: kind, Source: source, Target: target, Rewrites: rewrites})
	}

	// Go のファイル
	for _, name := range []string{"markview.go", "settings.go", "about.go", "assets.go"} {
		add(name)
	}
	for _, name := range []string{"renderer", "localurl", "mdfile", "applog", "ostheme"} {
		take(KindCopied, "internal/"+name+"/*", goTarget+name)
	}
	take(KindCopied, "internal/document/encoding.go", goTarget+"document/encoding.go")
	// import パスを置き換えるファイル。フォルダーの項目の「写す」と区別するために書く。
	for _, name := range []string{"frontmatter", "frontmatteryaml", "highlight", "imagefile", "imageurl", "locate", "renderer", "visible"} {
		take(KindRewritten, "internal/renderer/"+name+".go", goTarget+"renderer/"+name+".go")
	}
	// macOS のテーマは、加えたファイルで判定する（D-21）。
	take(KindRewritten, "internal/ostheme/ostheme_other.go", goTarget+"ostheme/ostheme_other.go",
		Rewrite{"//go:build !windows\n", "//go:build !windows && !darwin\n", 1})
	add(goTarget + "ostheme/mvk_darwin.go")

	// 画面側のファイル
	items = append(items, Item{Kind: KindGenerated, Source: "frontend/index.html", Target: "assets/frame.html", Template: "assets/frame.html.tmpl"})
	for _, name := range []string{"frame.css", "frame.js", "markview.js", "js/mermaidlimit.js"} {
		add("assets/" + name)
	}
	for _, name := range []string{"tokens", "base", "components", "markdown", "chroma", "github"} {
		take(KindCopied, "frontend/css/"+name+".css", "assets/css/"+name+".css")
	}
	take(KindCopied, "frontend/vendor/**", "assets/lib")
	for _, name := range []string{
		"drawing", "puml", "pumlstyle", "waveskin", "mermaidstyle", "diagramfix", "diagramcolors", "linkcolor", "linkring",
		"ghlabels", "decorate", "picturetheme", "imagewait", "frontmatter", "githublinks", "githubmath", "util", "refs",
		"strings", "readpos", "imageframe",
	} {
		take(KindCopied, "frontend/js/"+name+".js", "assets/js/"+name+".js")
	}
	rewrite := func(name string, rewrites ...Rewrite) {
		take(KindRewritten, "frontend/js/"+name+".js", "assets/js/"+name+".js", rewrites...)
	}
	rewrite("lazy",
		Rewrite{`const MERMAID_JS = "../vendor/mermaid/mermaid-max.esm.min.mjs";`, `const MERMAID_JS = "./mermaidlimit.js";`, 1},
		Rewrite{`"vendor/katex/`, `"lib/katex/`, 2})
	rewrite("pumlengine", Rewrite{`"vendor/plantuml/`, `"lib/plantuml/`, 3})
	rewrite("wave", Rewrite{`"vendor/`, `"lib/`, 2}, Rewrite{"`vendor/", "`lib/", 1})
	rewrite("copy", Rewrite{"\nfunction wrapRawCode(root) {", "\nexport function wrapRawCode(root) {", 1})
	for _, name := range []string{"state", "media", "search", "linenumbers", "toolbar", "api", "status"} {
		target := "assets/js/" + name + ".js"
		items = append(items, Item{Kind: KindReplaced, Source: "frontend/js/" + name + ".js", Target: target, Template: target + ".tmpl"})
	}
	return Plan{Items: items}
}

// goTarget は、同期元の Go のコードを置く場所。
const goTarget = "internal/upstream/"

// DefaultTemplates は、internal/template/ のひな形を返す。
func DefaultTemplates() fs.FS { return template.Files }

// Manifest は、markview/manifest.json の内容（D-17）。
type Manifest struct {
	Upstream string         `json:"upstream"` // 同期元のタグ
	Files    []ManifestFile `json:"files"`    // 名前の順
}

// ManifestFile は、生成したファイルの1つ。
type ManifestFile struct {
	Path   string `json:"path"`             // markview/ からの相対パス（/ 区切り）
	Kind   Kind   `json:"kind"`             //
	Source string `json:"source,omitempty"` // 同期元のパス
	SHA256 string `json:"sha256"`           // 小文字の16進数
}
