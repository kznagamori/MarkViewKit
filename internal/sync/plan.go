package sync

import (
	"io/fs"
	"maps"
	"slices"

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
	for _, name := range []string{"markview.go", "settings.go", "about.go", "assets.go", "serve.go", "imageplace.go", "imagehtml.go", "imageserve.go",
		"imagename_windows.go", "imagename_other.go"} {
		add(name)
	}
	for _, name := range []string{"renderer", "localurl", "mdfile", "applog", "ostheme"} {
		take(KindCopied, "internal/"+name+"/*", goTarget+name)
	}
	take(KindCopied, "internal/document/encoding.go", goTarget+"document/encoding.go")
	// 書き換えるファイル。フォルダーの項目の「写す」と区別するために書く。import パスだけを置き換えるものは、書き換える箇所がない。
	goRewrites := rendererRewrites()
	for _, name := range slices.Sorted(maps.Keys(goRewrites)) {
		take(KindRewritten, "internal/renderer/"+name+".go", goTarget+"renderer/"+name+".go", goRewrites[name]...)
	}
	for _, name := range []string{"mvk_lines.go", "mvk_links.go"} {
		add(goTarget + "renderer/" + name)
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

// rendererRewrites は、同期元の renderer の書き換えるファイル（拡張子を除いた名前）と、書き換える箇所を返す。
func rendererRewrites() map[string][]Rewrite {
	// 図のブロックを書き出す関数に、開始行番号の引数を加える（D-23）。
	const lineParam = "ref, line string, "
	blockLine := Rewrite{"lineAttr(block), ", "lineAttr(block), mvkLine(block), ", 1}
	writeLine := Rewrite{"	writeDiagramLine(w, line)\n", "	writeDiagramLine(w, line)\n	mvkWriteDiagramLine(w, mvk)\n", 1}
	return map[string][]Rewrite{
		"frontmatteryaml": nil,
		"highlight":       nil,
		"imagefile":       nil,
		"locate":          nil,
		"visible":         nil,

		// 画像の URL を、本文に書かれたままの文字を符号化した目印にする。ファイルには触れない（D-24）
		"imageurl": {
			{"	\"os\"\n", "", 1},
			{"	path := ResolveRef(src, baseDir)\n	u := localurl.Encode(path)\n\n" +
				"	if fi, err := os.Stat(path); err == nil {\n		u += \"?v=\" + localurl.Version(fi)\n	}\n\n	return u\n",
				"	// MarkViewKit では、書かれたままの URL を目印にする。場所の判定と版は、サニタイズの後に決める\n" +
					"	return localurl.Prefix + url.PathEscape(src)\n", 1},
		},

		"renderer": {
			{"policy:    Policy(),", "policy:    mvkPolicy(),", 1},
			{"util.Prioritized(codeAttrTransformer{}, 85),\n", "util.Prioritized(codeAttrTransformer{}, 85),\n" +
				"					// 開始行番号の目印（MarkViewKit が加えた）。ほかの変換の後の木に付ける\n" +
				"					util.Prioritized(mvkLineTransformer{}, 1001),\n", 1},
			{"	TextRefs bool\n}", "	TextRefs bool\n\n	mvk *mvkLines // 行の数え方（MarkViewKit が加えた）。Render が決める\n}", 1},
			{"	baseDir, refKey := opts.BaseDir, opts.RefKey\n", "	baseDir, refKey := opts.BaseDir, opts.RefKey\n	opts.mvk = &mvkLines{key: refKey}\n", 1},
			{"mathHTML(converted, mark, refKey)", "mathHTML(converted, mark, refKey, opts.mvk)", 1},
			{"converted = beforeSanitize(converted, links, refKey)", "converted = beforeSanitize(mvkMarkLinks(converted, refKey), links, refKey)", 1},
			{"r.policy.SanitizeBytes(converted)", "mvkDropEmptyImages(r.policy.SanitizeBytes(converted))", 1},
		},
		"math": {
			{"	writeGitHubMathAttrs(w, m)\n", "	writeGitHubMathAttrs(w, m)\n	mvkWriteLine(w, mvkLine(m))\n", 1},
			{"	writeLineAttr(w, lineAttr(n))", "	mvkWriteLine(w, mvkLine(n))\n	writeLineAttr(w, lineAttr(n))", 1},
		},
		"mathhtml": {
			{"mark htmlMark, key string) ([]byte, bool)", "mark htmlMark, key string, lines *mvkLines) ([]byte, bool)", 1},
			{"			writeMathInline(w, m, tex)\n", "			lines.mark(m, converted, r.span.Start+from, mark)\n			writeMathInline(w, m, tex)\n", 1},
		},
		"mermaid": {
			blockLine,
			{lineParam + "locked bool", "ref, line, mvk string, locked bool", 1},
			writeLine,
		},
		"plantuml": {
			blockLine,
			{lineParam + "rejected, locked bool", "ref, line, mvk string, rejected, locked bool", 1},
			writeLine,
		},
		"wavedrom":     {blockLine},
		"mermaidfile":  {{"kind, 0), line, false)", `kind, 0), line, "", false)`, 1}},
		"plantumlfile": {{`"plantuml", i), line, rejected, false)`, `"plantuml", i), line, "", rejected, false)`, 1}},
		"prelang": {
			{"		lang, ok := preLang(z.Token())\n", "		tok := z.Token()\n		lang, ok := preLang(tok)\n", 1},
			{"out.Write(renumberPreLang(block, counts))", "out.Write(opts.mvk.preLang(renumberPreLang(block, counts), tok, lang, converted[start:pos], out.Len()))", 1},
		},
		"lines": {
			{"SecureWrite(w, filterRawHTML(raw))", "SecureWrite(w, mvkMarkRaw(filterRawHTML(raw), mvkLine(n)))", 1},
		},
		"rawfilter": {
			{"w.Write(filterRawHTML(raw))", "w.Write(mvkMarkRaw(filterRawHTML(raw), mvkLine(n)))", 1},
		},
		"frontmatter": {
			{"markGitHubOnlyMath(renderFrontMatterBody(md, fm), refKey)", "markGitHubOnlyMath(mvkMarkBody(renderFrontMatterBody(md, fm, refKey), refKey), refKey)", 1},
		},
		"frontmattergh": {
			{"			shortcodeExtension{plain: plain},\n		),\n", "			shortcodeExtension{plain: plain},\n		),\n" +
				"		goldmark.WithParserOptions(parser.WithASTTransformers(util.Prioritized(mvkBodyTransformer{}, 1001))),\n", 1},
			{"fm *frontMatter) []byte {\n	if md == nil", "fm *frontMatter, key string) []byte {\n	if md == nil", 1},
			{"	pc.Set(githubLinksKey, true)\n", "	pc.Set(githubLinksKey, true)\n	pc.Set(mvkBodyKeyKey, key)\n", 1},
		},
		"frontmattermath": {
			{"+ `\"` + display + `>`)", "+ `\"` + display + ` ` + mvkLineAttr + `=\"` + key + `:1\">`)", 1},
		},
	}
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
