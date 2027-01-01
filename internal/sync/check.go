package sync

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// 生成結果の中のパス（/ 区切り）。
const (
	assetsPath   = TargetLibrary + "/assets"
	assetLibPath = assetsPath + "/lib"
	mermaidPath  = assetLibPath + "/mermaid"
	manifestPath = TargetLibrary + "/manifest.json"
)

// wavedromSkins は、wave.js が名前を実行時に組み立てて読む、WaveDrom の見た目のファイル。
var wavedromSkins = []string{"dark", "lowkey", "narrow", "narrower", "narrowerer"}

// CheckGenerated は、入れ替える前の生成結果（work フォルダー）を確かめる（D-14 の 2〜7）。
// 見つけた問題をまとめて返す。時間のかかる Go の確認は、ファイルに問題がない場合だけ行う。
func CheckGenerated(ctx context.Context, work string) error {
	c := &outputCheck{
		work:     work,
		files:    map[string]bool{},
		dirs:     map[string]bool{},
		modules:  map[string]*jsModule{},
		reported: map[string]bool{},
	}
	for _, check := range []func(context.Context) error{
		c.list, c.checkScripts, c.checkMermaid, c.checkStyles, c.checkText,
	} {
		if err := check(ctx); err != nil {
			return err
		}
	}
	if len(c.problems) == 0 {
		if err := c.checkGo(ctx); err != nil {
			return err
		}
	}
	return errors.Join(c.problems...)
}

// outputCheck は、生成結果のファイルの一覧と、見つけた問題を持つ。パスは work からの相対パス（/ 区切り）。
type outputCheck struct {
	work     string
	names    []string // ファイル。名前の順
	files    map[string]bool
	dirs     map[string]bool
	modules  map[string]*jsModule // 読めた JavaScript。lib/ の中は含まない
	problems []error
	reported map[string]bool
}

// report は、name のファイルの問題を記録する。同じ問題は1回だけ記録する。
func (c *outputCheck) report(name, format string, args ...any) {
	text := name + ": " + fmt.Sprintf(format, args...)
	if !c.reported[text] {
		c.reported[text] = true
		c.problems = append(c.problems, errors.New(text))
	}
}

// read は、name のファイルを読む。読めなければ問題として記録し、false を返す。
func (c *outputCheck) read(name string) ([]byte, bool) {
	data, err := os.ReadFile(filepath.Join(c.work, filepath.FromSlash(name)))
	if err != nil {
		c.report(name, "読めません: %v", err)
		return nil, false
	}
	return data, true
}

// list は、ファイルの一覧を作る。vendor という名前のフォルダーも調べる。
// os.Stat で調べると、Windows では大文字と小文字の違いを見落とすため、一覧と比べる。
func (c *outputCheck) list(ctx context.Context) error {
	return filepath.WalkDir(c.work, func(full string, d fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(c.work, full)
		if err != nil {
			return err
		}
		name := filepath.ToSlash(rel)
		if !d.IsDir() {
			c.names = append(c.names, name)
			c.files[name] = true
			return nil
		}
		c.dirs[name] = true
		if d.Name() == "vendor" && strings.HasPrefix(name, TargetLibrary+"/") {
			c.report(name, "vendor という名前のフォルダーは、利用アプリに取り込まれません")
		}
		return nil
	})
}

// refer は、from のファイルに書かれた、dir からの相対パス ref の先があるかを調べ、そのパスを返す。
// assets/ の外を指す場合は、空を返す。
func (c *outputCheck) refer(from, dir, ref string) string {
	file := ref
	if i := strings.IndexAny(file, "?#"); i >= 0 {
		file = file[:i]
	}
	if s, err := url.PathUnescape(file); err == nil {
		file = s
	}
	target := path.Join(dir, file)
	if target != assetsPath && !strings.HasPrefix(target, assetsPath+"/") {
		c.report(from, "参照する %q が assets/ の外を指しています", ref)
		return ""
	}
	known := c.files
	if strings.HasSuffix(file, "/") {
		known = c.dirs
	}
	if !known[target] {
		c.report(from, "参照する %q の先の %s がありません", ref, target)
	}
	return target
}

// isRelativeRef は、ref が ./ か ../ で始まるかを返す。
func isRelativeRef(ref string) bool {
	return strings.HasPrefix(ref, "./") || strings.HasPrefix(ref, "../")
}

// isScript は、name が JavaScript のファイルかを返す。
func isScript(name string) bool {
	return slices.Contains([]string{".js", ".mjs"}, path.Ext(name))
}

// checkScripts は、lib/ を除く JavaScript の、読み込み先と、import と export の名前を調べる。
func (c *outputCheck) checkScripts(ctx context.Context) error {
	for _, name := range c.names {
		if !isScript(name) || !strings.HasPrefix(name, assetsPath+"/") || strings.HasPrefix(name, assetLibPath+"/") {
			continue
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		data, ok := c.read(name)
		if !ok {
			continue
		}
		m, err := readJSModule(string(data))
		if err != nil {
			c.report(name, "JavaScript を読めません: %v", err)
			continue
		}
		c.modules[name] = m
		for i, imp := range m.imports {
			if !isRelativeRef(imp.ref) {
				c.report(name, "import する %q が相対パスではありません", imp.ref)
				continue
			}
			m.imports[i].target = c.refer(name, path.Dir(name), imp.ref)
		}
		for _, s := range m.texts {
			file := s
			if i := strings.IndexAny(file, "?#"); i >= 0 {
				file = file[:i]
			}
			switch {
			case strings.HasPrefix(s, "lib/"):
				c.refer(name, assetsPath, s)
			case isRelativeRef(s) && slices.Contains([]string{".js", ".mjs", ".css", ".json"}, path.Ext(file)):
				c.refer(name, path.Dir(name), s)
			}
		}
	}
	for _, name := range c.names {
		m := c.modules[name]
		if m == nil {
			continue
		}
		for _, imp := range m.imports {
			for _, want := range imp.names {
				if !c.mayExport(imp.target, want, map[string]bool{}) {
					c.report(name, "import する %s を、%s が export していません", want, imp.target)
				}
			}
		}
	}
	if wave := assetsPath + "/js/wave.js"; c.files[wave] {
		for _, skin := range wavedromSkins {
			c.refer(wave, assetsPath, "lib/wavedrom/skins/"+skin+".js")
		}
	}
	return nil
}

// mayExport は、file が name を export しているかを返す。
// lib/ の中など、中身を読んでいないファイルは、export しているものとして扱う。
func (c *outputCheck) mayExport(file, name string, seen map[string]bool) bool {
	m := c.modules[file]
	if m == nil || m.exports[name] {
		return true
	}
	// export * は、default を含まない。
	if seen[file] || name == "default" {
		return false
	}
	seen[file] = true
	return slices.ContainsFunc(m.imports, func(imp jsImport) bool {
		return imp.star && c.mayExport(imp.target, name, seen)
	})
}

// mermaidRef は、from か import の直後にある読み込み先。
// Mermaid は、import(p("chunks/x.mjs")) のように、関数で mermaid/ からの相対パスを URL に変える形も使う。
var mermaidRef = regexp.MustCompile(`^\s*(?:\(\s*([\w$.]+\(\s*)?)?["'\x60]([^"'\x60\\\s]+)["'\x60]`)

// checkMermaid は、Mermaid の分割ファイルの読み込み先を調べる。
// 圧縮されていて大きいので、字句に分けず、from と import の直後だけを読む。
func (c *outputCheck) checkMermaid(ctx context.Context) error {
	const reach = 300 // 読み込み先を探す長さ
	for _, name := range c.names {
		if !isScript(name) || !strings.HasPrefix(name, mermaidPath+"/") {
			continue
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		data, ok := c.read(name)
		if !ok {
			continue
		}
		src := string(data)
		for _, word := range []string{"from", "import"} {
			for pos := 0; ; {
				i := strings.Index(src[pos:], word)
				if i < 0 {
					break
				}
				start := pos + i
				pos = start + len(word)
				if start > 0 && isWordByte(src[start-1]) {
					continue
				}
				m := mermaidRef.FindStringSubmatch(src[pos:min(pos+reach, len(src))])
				switch {
				case m == nil:
				case m[1] == "" && isRelativeRef(m[2]):
					c.refer(name, path.Dir(name), m[2])
				case m[1] != "" && isScript(m[2]) && !strings.Contains(m[2], ":"):
					c.refer(name, mermaidPath, m[2])
				}
			}
		}
	}
	return nil
}

// isWordByte は、b の直後の語が、識別子の途中かプロパティの名前になるかを返す。
func isWordByte(b byte) bool {
	return 'a' <= b && b <= 'z' || 'A' <= b && b <= 'Z' || '0' <= b && b <= '9' || b == '_' || b == '$' || b == '.'
}

// cssRef は、CSS のコメント、@import の文字列、url()、ほかの文字列。
// コメントと文字列も読むのは、その中の url() を参照と取り違えないため。
var cssRef = regexp.MustCompile(`(?is)/\*.*?(?:\*/|$)` +
	`|@import\s*(?:"([^"]*)"|'([^']*)')` +
	`|\burl\(\s*(?:"([^"]*)"|'([^']*)'|([^"'()\s]*))\s*\)` +
	`|"(?:[^"\\]|\\.)*"|'(?:[^'\\]|\\.)*'`)

// checkStyles は、CSS が参照するファイルを調べる。
func (c *outputCheck) checkStyles(ctx context.Context) error {
	for _, name := range c.names {
		if path.Ext(name) != ".css" || !strings.HasPrefix(name, assetsPath+"/") ||
			strings.HasPrefix(name, assetLibPath+"/") && path.Base(name) != "katex.min.css" {
			continue
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		data, ok := c.read(name)
		if !ok {
			continue
		}
		for _, m := range cssRef.FindAllStringSubmatch(string(data), -1) {
			ref := strings.TrimSpace(strings.Join(m[1:], "")) // 一致するのは、どれか1つだけ
			if ref != "" && !isOutsideURL(ref) {
				c.refer(name, path.Dir(name), ref)
			}
		}
	}
	return nil
}

// isOutsideURL は、ref が、同梱のファイルを指さない URL かを返す。
func isOutsideURL(ref string) bool {
	ref = strings.ToLower(ref)
	return slices.ContainsFunc([]string{"data:", "http:", "https:", "#", "/"}, func(prefix string) bool {
		return strings.HasPrefix(ref, prefix)
	})
}

// checkText は、作成したファイルの改行と、ライセンスファイルを調べる。
func (c *outputCheck) checkText(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	names := []string{manifestPath, TargetGoMod, TargetGoSum, TargetLicenses}
	if data, ok := c.read(manifestPath); ok {
		var manifest Manifest
		if err := json.Unmarshal(data, &manifest); err != nil {
			c.report(manifestPath, "読めません: %v", err)
		}
		for _, f := range manifest.Files {
			if f.Kind == KindAdded || f.Kind == KindReplaced || f.Kind == KindGenerated {
				names = append(names, path.Join(TargetLibrary, f.Path))
			}
		}
	}
	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return err
		}
		if data, ok := c.read(name); ok && bytes.ContainsRune(data, '\r') {
			c.report(name, "改行が LF ではありません")
		}
	}

	library := path.Join(TargetLibrary, TargetLicenses)
	data, ok := c.read(library)
	if !ok {
		return nil
	}
	if len(bytes.TrimSpace(data)) == 0 {
		c.report(library, "空です")
	}
	if root, ok := c.read(TargetLicenses); ok && !bytes.Equal(data, root) {
		c.report(library, "ルートの %s と内容が違います", TargetLicenses)
	}
	return nil
}

// checkGo は、対象の OS ごとに、ビルドと静的解析を行う。
func (c *outputCheck) checkGo(ctx context.Context) error {
	g := goCommand{dir: c.work, temp: filepath.Join(filepath.Dir(c.work), goTempDir)}
	for _, goos := range targetSystems {
		for _, args := range [][]string{{"build", "./..."}, {"vet", "./" + TargetLibrary}} {
			_, err := g.run(ctx, goos, args...)
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err != nil {
				c.problems = append(c.problems, fmt.Errorf("%s 向けの %w", goos, err))
				break // ビルドできなければ、静的解析も同じ理由で失敗する
			}
		}
	}
	return nil
}

// jsModule は、JavaScript のファイルの、ほかのファイルとの関係。
type jsModule struct {
	imports []jsImport
	exports map[string]bool
	texts   []string // 文字列の中身
}

// jsImport は、読み込み先の1つ。from の付いた export と、文字列を渡す動的な import() も含む。
type jsImport struct {
	ref    string   // 書かれた読み込み先
	names  []string // 取り込む名前
	star   bool     // export * from
	target string   // 読み込み先のファイル。分からなければ空
}

// readJSModule は、JavaScript の import、export、文字列を読む。
func readJSModule(src string) (*jsModule, error) {
	tokens, err := scanJS(src)
	if err != nil {
		return nil, err
	}
	r := &jsReader{src: src, tokens: tokens, module: &jsModule{exports: map[string]bool{}}}
	if err := r.readStatements(); err != nil {
		return nil, err
	}
	for i, t := range tokens {
		text, ok := plainText(t)
		if !ok {
			continue
		}
		r.module.texts = append(r.module.texts, text)
		if i >= 2 && i+1 < len(tokens) && tokens[i-1].is("(") && tokens[i-2].is("import") && !r.isProperty(i-2) &&
			(tokens[i+1].is(")") || tokens[i+1].is(",")) {
			r.module.imports = append(r.module.imports, jsImport{ref: text})
		}
	}
	return r.module, nil
}

// plainText は、文字列か、${ } のないテンプレート文字列の中身を返す。
func plainText(t jsToken) (string, bool) {
	if t.kind == jsTemplate && !strings.Contains(t.text, "${") && !strings.Contains(t.text, `\`) {
		return t.text[1 : len(t.text)-1], true
	}
	return t.stringValue()
}

// jsReader は、import と export の文を読む。
type jsReader struct {
	src    string
	tokens []jsToken
	pos    int // 次に読む字句
	module *jsModule
}

// peek は、次の字句を返す。終わりでは、どの文字とも一致しない字句を返す。
func (r *jsReader) peek() jsToken {
	if r.pos < len(r.tokens) {
		return r.tokens[r.pos]
	}
	return jsToken{kind: jsPunct, pos: len(r.src)}
}

// accept は、次の字句が text なら読み進める。
func (r *jsReader) accept(text string) bool {
	if !r.peek().is(text) {
		return false
	}
	r.pos++
	return true
}

// unexpected は、次の字句を読めないエラーを作る。
func (r *jsReader) unexpected() error {
	t := r.peek()
	return fmt.Errorf("%d行目の import か export の %q を読めません", jsLine(r.src, t.pos), t.text)
}

// isProperty は、i 番目の字句が、a.import のようなプロパティの名前かを返す。
func (r *jsReader) isProperty(i int) bool {
	return i > 0 && (r.tokens[i-1].is(".") || r.tokens[i-1].is("?."))
}

// readStatements は、ファイルの一番外側にある import と export の文を読む。
func (r *jsReader) readStatements() error {
	depth := 0
	for r.pos < len(r.tokens) {
		t := r.peek()
		statement := depth == 0 && !r.isProperty(r.pos)
		r.pos++
		var err error
		switch {
		case statement && t.is("import"):
			// import() と import.meta は、文ではない。
			if next := r.peek(); !next.is("(") && !next.is(".") {
				err = r.readImport()
			}
		case statement && t.is("export"):
			err = r.readExport()
		default:
			depth += bracketDepth(t)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// readImport は、import の後を読む。
func (r *jsReader) readImport() error {
	if r.peek().kind == jsString {
		return r.readFrom(jsImport{})
	}
	var imp jsImport
	more := true
	if r.peek().kind == jsWord {
		r.pos++
		imp.names = []string{"default"}
		more = r.accept(",")
	}
	if more {
		switch {
		case r.accept("*"):
			if !r.accept("as") || r.peek().kind != jsWord {
				return r.unexpected()
			}
			r.pos++
		case r.accept("{"):
			names, _, err := r.readNames()
			if err != nil {
				return err
			}
			imp.names = append(imp.names, names...)
		default:
			return r.unexpected()
		}
	}
	if !r.accept("from") {
		return r.unexpected()
	}
	return r.readFrom(imp)
}

// readFrom は、読み込み先の文字列を読み、imp に入れて記録する。
func (r *jsReader) readFrom(imp jsImport) error {
	ref, ok := r.peek().stringValue()
	if !ok {
		return r.unexpected()
	}
	r.pos++
	imp.ref = ref
	r.module.imports = append(r.module.imports, imp)
	return nil
}

// readNames は、{ の後の「a as b」の並びを } まで読み、as の前と後の名前を返す。
func (r *jsReader) readNames() (before, after []string, err error) {
	for !r.accept("}") {
		name, err := r.readName()
		if err != nil {
			return nil, nil, err
		}
		before = append(before, name)
		if r.accept("as") {
			if name, err = r.readName(); err != nil {
				return nil, nil, err
			}
		}
		after = append(after, name)
		if !r.accept(",") && !r.peek().is("}") {
			return nil, nil, r.unexpected()
		}
	}
	return before, after, nil
}

// readName は、import か export の名前を1つ読む。文字列の名前も使える。
func (r *jsReader) readName() (string, error) {
	t := r.peek()
	name, ok := t.stringValue()
	if t.kind == jsWord {
		name, ok = t.text, true
	}
	if !ok {
		return "", r.unexpected()
	}
	r.pos++
	return name, nil
}

// readExport は、export の後を読む。関数とクラスは、名前まで読む。
func (r *jsReader) readExport() error {
	switch {
	case r.accept("default"):
		r.module.exports["default"] = true
		return nil
	case r.accept("*"):
		imp := jsImport{star: true}
		if r.accept("as") {
			name, err := r.readName()
			if err != nil {
				return err
			}
			r.module.exports[name] = true
			imp.star = false
		}
		if !r.accept("from") {
			return r.unexpected()
		}
		return r.readFrom(imp)
	case r.accept("{"):
		before, after, err := r.readNames()
		if err != nil {
			return err
		}
		for _, name := range after {
			r.module.exports[name] = true
		}
		if r.accept("from") {
			return r.readFrom(jsImport{names: before})
		}
		return nil
	case r.accept("const"), r.accept("let"), r.accept("var"):
		return r.readVariables()
	case r.accept("class"):
	default:
		r.accept("async")
		if !r.accept("function") {
			return r.unexpected()
		}
		r.accept("*")
	}
	if r.peek().kind != jsWord {
		return r.unexpected()
	}
	return r.readBinding()
}

// readVariables は、const、let、var の後の宣言をすべて読む。
func (r *jsReader) readVariables() error {
	for {
		if err := r.readBinding(); err != nil {
			return err
		}
		if r.accept("=") {
			r.skipValue(true)
		}
		if !r.accept(",") {
			return nil
		}
	}
}

// readBinding は、宣言する名前か、分割代入の1つを読み、宣言した名前を export に加える。
func (r *jsReader) readBinding() error {
	switch t := r.peek(); {
	case t.kind == jsWord:
		r.pos++
		r.module.exports[t.text] = true
		return nil
	case r.accept("{"):
		return r.readPattern("}", r.readProperty)
	case r.accept("["):
		return r.readPattern("]", func() error {
			if r.peek().is(",") { // 飛ばした要素
				return nil
			}
			r.accept("...")
			return r.readBinding()
		})
	}
	return r.unexpected()
}

// readPattern は、分割代入の中を、end まで読む。element は、要素を1つ読む。
func (r *jsReader) readPattern(end string, element func() error) error {
	for !r.accept(end) {
		if err := element(); err != nil {
			return err
		}
		if r.accept("=") {
			r.skipValue(false)
		}
		if !r.accept(",") && !r.peek().is(end) {
			return r.unexpected()
		}
	}
	return nil
}

// readProperty は、オブジェクトの分割代入の要素を1つ読む。
func (r *jsReader) readProperty() error {
	if r.accept("...") {
		return r.readBinding()
	}
	key := r.peek()
	switch {
	case r.accept("["): // 計算されたキー
		r.skipValue(false)
		if !r.accept("]") {
			return r.unexpected()
		}
	case key.kind == jsWord, key.kind == jsString:
		r.pos++
	default:
		return r.unexpected()
	}
	if r.accept(":") {
		return r.readBinding()
	}
	if key.kind != jsWord {
		return r.unexpected()
	}
	r.module.exports[key.text] = true
	return nil
}

// skipValue は、値の式を、次の , か ; か閉じ括弧の前まで読み飛ばす。
// statement なら、セミコロンを省いた文の終わりでも止まる。
func (r *jsReader) skipValue(statement bool) {
	depth := 0
	for ; r.pos < len(r.tokens); r.pos++ {
		t := r.peek()
		if depth == 0 && (t.is(",") || t.is(";") || bracketDepth(t) < 0 || statement && r.startsStatement()) {
			return
		}
		depth += bracketDepth(t)
	}
}

// startsStatement は、次の字句が、セミコロンを省いた文の次の文の始まりかを返す。
// 改行の前で式が終わり、後の字句が式の続きにならない場合に、文が終わる。
func (r *jsReader) startsStatement() bool {
	last, next := r.tokens[r.pos-1], r.peek()
	if !strings.ContainsAny(r.src[last.pos+len(last.text):next.pos], "\r\n") {
		return false
	}
	// 式の終わりの直後の / は、割り算になる。
	if regexpAllowed(r.tokens[:r.pos]) || slices.ContainsFunc([]string{"async", "class", "function"}, last.is) {
		return false
	}
	switch next.kind {
	case jsWord:
		return !slices.ContainsFunc([]string{"extends", "in", "instanceof"}, next.is)
	case jsPunct:
		return slices.ContainsFunc([]string{"!", "~", "++", "--"}, next.is)
	}
	return next.kind != jsTemplate
}
