package sync

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// 表示設定を読む、同期元のファイル。
const (
	upstreamConfigGo = "internal/config/config.go"
	upstreamStateJS  = "frontend/js/state.js"
)

// displaySetting は、表示設定の1項目。
type displaySetting struct {
	name   string
	values []displayValue
}

// displayValue は、表示設定の項目に含まれる値の1つ。
type displayValue struct {
	key  string // JSON と state.js のキー
	name string // F-01 の表の名前。項目に値が1つだけなら空
	list string // 使える値を持つ変数。空なら Normalize() の比較から読む
}

// displaySettings は、表示設定の4項目。順序は F-01 の表に合わせる。
var displaySettings = []displaySetting{
	{"テーマ", []displayValue{{key: "theme"}}},
	{"GitHub view", []displayValue{{key: "gitHubView"}}},
	{"Diagram Style", []displayValue{
		{"mermaidTheme", "Mermaid の見た目", "mermaidThemes"},
		{"mermaidColor", "Mermaid の色", "diagramColors"},
		{"plantumlTheme", "PlantUML の見た目", "plantumlThemes"},
		{"plantumlColor", "PlantUML の色", "diagramColors"},
		{"wavedromTheme", "WaveDrom の見た目", "wavedromThemes"},
	}},
	{"Front Matter", []displayValue{{key: "frontMatter"}}},
}

// configSource は、4項目すべてに対応していることを確かめた、同期元の config.go。
type configSource struct {
	file     *ast.File
	fields   map[string]configField // JSON のキーごとのフィールド
	defaults *ast.FuncDecl          // Default()
}

// configField は、Config のフィールド。
type configField struct {
	name string
	typ  string // 型の名前。名前だけの型でなければ空
}

// upstreamSettings は、同期元から読んだ、使える値と既定値。
// キーは JSON のキー、値は同期元の書き方のままで、gitHubView だけは "true" と "false" とする。
type upstreamSettings struct {
	values   map[string][]string
	defaults map[string]string
}

// checkSettings は、同期元が表示設定の4項目に対応していることを確かめる（D-11）。
// source は同期元のルート。コンパイルも実行もしない。
func checkSettings(source fs.FS) (*configSource, error) {
	c, err := readConfigGo(source)
	if err != nil {
		return nil, failUpstream(fmt.Errorf("%s: %w", upstreamConfigGo, err))
	}
	state, err := readStateKeys(source)
	if err != nil {
		return nil, failUpstream(fmt.Errorf("%s: %w", upstreamStateJS, err))
	}
	var missing []string
	for _, item := range displaySettings {
		var names []string
		for _, v := range item.values {
			if _, ok := c.fields[v.key]; !ok || !state[v.key] {
				names = append(names, v.name)
			}
		}
		switch len(names) {
		case 0:
		case len(item.values):
			missing = append(missing, item.name)
		default:
			missing = append(missing, item.name+"（"+strings.Join(names, "、")+"）")
		}
	}
	if missing != nil {
		return nil, failSettings(missing)
	}
	return c, nil
}

// readConfigGo は、config.go を構文解析し、Config と Default() を探す。
func readConfigGo(source fs.FS) (*configSource, error) {
	data, err := fs.ReadFile(source, upstreamConfigGo)
	if err != nil {
		return nil, fmt.Errorf("ファイルを読めません: %w", err)
	}
	file, err := parser.ParseFile(token.NewFileSet(), "", data, parser.SkipObjectResolution)
	if err != nil {
		return nil, fmt.Errorf("構文の誤りがあります: %w", err)
	}
	c := &configSource{file: file}
	if c.fields = configFields(file); c.fields == nil {
		return nil, errors.New("構造体 Config がありません")
	}
	if c.defaults = c.function("Default", false); c.defaults == nil {
		return nil, errors.New("関数 Default() がありません")
	}
	return c, nil
}

// configFields は、構造体 Config の、JSON のタグを持つフィールドを返す。Config がなければ nil を返す。
func configFields(file *ast.File) map[string]configField {
	for _, decl := range file.Decls {
		d, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, spec := range d.Specs {
			t, ok := spec.(*ast.TypeSpec)
			if !ok || t.Name.Name != "Config" {
				continue
			}
			s, ok := t.Type.(*ast.StructType)
			if !ok {
				return nil
			}
			fields := map[string]configField{}
			for _, f := range s.Fields.List {
				if f.Tag == nil || len(f.Names) != 1 {
					continue
				}
				tag, err := strconv.Unquote(f.Tag.Value)
				if err != nil {
					continue
				}
				key, _, _ := strings.Cut(reflect.StructTag(tag).Get("json"), ",")
				typ := ""
				if id, ok := f.Type.(*ast.Ident); ok {
					typ = id.Name
				}
				fields[key] = configField{f.Names[0].Name, typ}
			}
			return fields
		}
	}
	return nil
}

// function は、本体のある関数 name を返す。method なら Config のメソッドを探す。なければ nil を返す。
func (c *configSource) function(name string, method bool) *ast.FuncDecl {
	for _, decl := range c.file.Decls {
		f, ok := decl.(*ast.FuncDecl)
		if !ok || f.Name.Name != name || f.Body == nil || (f.Recv != nil) != method {
			continue
		}
		if method {
			typ := f.Recv.List[0].Type
			if star, ok := typ.(*ast.StarExpr); ok {
				typ = star.X
			}
			if !isIdent(typ, "Config") {
				continue
			}
		}
		return f
	}
	return nil
}

// read は、使える値と既定値を読む。
func (c *configSource) read() (*upstreamSettings, error) {
	s, err := c.readSettings()
	if err != nil {
		return nil, failUpstream(fmt.Errorf("%s: %w", upstreamConfigGo, err))
	}
	return s, nil
}

func (c *configSource) readSettings() (*upstreamSettings, error) {
	literals, err := c.defaultLiterals()
	if err != nil {
		return nil, err
	}
	s := &upstreamSettings{values: map[string][]string{}, defaults: map[string]string{}}
	for _, item := range displaySettings {
		for _, v := range item.values {
			field := c.fields[v.key]
			want := "string"
			if v.key == "gitHubView" {
				want = "bool"
			}
			if field.typ != want {
				return nil, fmt.Errorf("構造体 Config の %s の型が %s ではありません", field.name, want)
			}
			value, err := defaultValue(literals[field.name], want)
			if err != nil {
				return nil, fmt.Errorf("関数 Default() の %s の既定値を読めません: %w", field.name, err)
			}
			var values []string
			switch {
			case want == "bool":
				values = []string{"true", "false"}
			case v.list != "":
				values, err = c.listValues(v.list)
			default:
				values, err = c.comparedValues(field.name)
			}
			if err != nil {
				return nil, fmt.Errorf("%s の使える値を読めません: %w", field.name, err)
			}
			// テーマの空文字は、OS の設定に従うことを示す。
			if !slices.Contains(values, value) && !(v.key == "theme" && value == "") {
				return nil, fmt.Errorf("関数 Default() の %s の既定値 %q が、使える値にありません", field.name, value)
			}
			s.values[v.key], s.defaults[v.key] = values, value
		}
	}
	return s, nil
}

// defaultLiterals は、Default() が返す Config の複合リテラルから、フィールドごとの値の式を読む。
// return が2つ以上あると、どれが既定値かを決められないため、読めないものとする。
func (c *configSource) defaultLiterals() (map[string]ast.Expr, error) {
	var returns []*ast.ReturnStmt
	ast.Inspect(c.defaults.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			returns = append(returns, n)
		}
		return true
	})
	if len(returns) != 1 || len(returns[0].Results) != 1 {
		return nil, errors.New("関数 Default() が返す値を読めません")
	}
	lit, ok := ast.Unparen(returns[0].Results[0]).(*ast.CompositeLit)
	if !ok || !isIdent(lit.Type, "Config") {
		return nil, errors.New("関数 Default() が Config の値を直接返していません")
	}
	values := map[string]ast.Expr{}
	for _, e := range lit.Elts {
		kv, ok := e.(*ast.KeyValueExpr)
		if !ok {
			return nil, errors.New("関数 Default() が返す Config に、フィールドの名前がありません")
		}
		if key, ok := kv.Key.(*ast.Ident); ok {
			values[key.Name] = kv.Value
		}
	}
	return values, nil
}

// defaultValue は、既定値の式を読む。省略されていれば（nil）、型 typ のゼロ値とする。
func defaultValue(e ast.Expr, typ string) (string, error) {
	if typ == "bool" {
		switch {
		case e == nil || isIdent(e, "false"):
			return "false", nil
		case isIdent(e, "true"):
			return "true", nil
		}
		return "", errors.New("true でも false でもありません")
	}
	if e == nil {
		return "", nil
	}
	return goString(e)
}

// listValues は、パッケージの変数 name の []string の複合リテラルから、値を読む。
func (c *configSource) listValues(name string) ([]string, error) {
	for _, decl := range c.file.Decls {
		d, ok := decl.(*ast.GenDecl)
		if !ok || d.Tok != token.VAR {
			continue
		}
		for _, spec := range d.Specs {
			v := spec.(*ast.ValueSpec)
			i := slices.IndexFunc(v.Names, func(id *ast.Ident) bool { return id.Name == name })
			if i < 0 {
				continue
			}
			if len(v.Values) != len(v.Names) {
				return nil, fmt.Errorf("変数 %s の値がありません", name)
			}
			lit, ok := v.Values[i].(*ast.CompositeLit)
			if !ok {
				return nil, fmt.Errorf("変数 %s が []string の一覧ではありません", name)
			}
			typ, ok := lit.Type.(*ast.ArrayType)
			if !ok || typ.Len != nil || !isIdent(typ.Elt, "string") {
				return nil, fmt.Errorf("変数 %s が []string の一覧ではありません", name)
			}
			var values []string
			for _, e := range lit.Elts {
				s, err := goString(e)
				if err != nil {
					return nil, fmt.Errorf("変数 %s: %w", name, err)
				}
				values = append(values, s)
			}
			if len(values) == 0 {
				return nil, fmt.Errorf("変数 %s に値がありません", name)
			}
			return values, nil
		}
	}
	return nil, fmt.Errorf("変数 %s がありません", name)
}

// comparedValues は、Normalize() の中で、レシーバーのフィールド field と比べている文字列を、出てきた順に集める。
func (c *configSource) comparedValues(field string) ([]string, error) {
	f := c.function("Normalize", true)
	if f == nil {
		return nil, errors.New("構造体 Config のメソッド Normalize() がありません")
	}
	if len(f.Recv.List[0].Names) != 1 {
		return nil, errors.New("メソッド Normalize() のレシーバーに名前がありません")
	}
	receiver := f.Recv.List[0].Names[0].Name
	isField := func(e ast.Expr) bool {
		s, ok := ast.Unparen(e).(*ast.SelectorExpr)
		return ok && s.Sel.Name == field && isIdent(s.X, receiver)
	}
	var values []string
	var failed error
	add := func(e ast.Expr) {
		s, err := goString(e)
		if err != nil {
			failed = errors.Join(failed, fmt.Errorf("メソッド Normalize() の比較: %w", err))
		} else if !slices.Contains(values, s) {
			values = append(values, s)
		}
	}
	ast.Inspect(f.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.BinaryExpr:
			if n.Op != token.EQL && n.Op != token.NEQ {
				break
			}
			if isField(n.X) {
				add(n.Y)
			} else if isField(n.Y) {
				add(n.X)
			}
		case *ast.SwitchStmt:
			if n.Tag == nil || !isField(n.Tag) {
				break
			}
			for _, clause := range n.Body.List {
				for _, e := range clause.(*ast.CaseClause).List {
					add(e)
				}
			}
		}
		return true
	})
	if failed != nil {
		return nil, failed
	}
	if len(values) == 0 {
		return nil, errors.New("メソッド Normalize() に、文字列との比較がありません")
	}
	return values, nil
}

// goString は、文字列リテラルの値を返す。
func goString(e ast.Expr) (string, error) {
	lit, ok := ast.Unparen(e).(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", errors.New("文字列リテラルではない値があります")
	}
	return strconv.Unquote(lit.Value)
}

// isIdent は、e が名前 name だけの式かを返す。
func isIdent(e ast.Expr, name string) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == name
}

// readStateKeys は、state.js の state に代入しているオブジェクトの、一番外側のキーを読む。
func readStateKeys(source fs.FS) (map[string]bool, error) {
	data, err := fs.ReadFile(source, upstreamStateJS)
	if err != nil {
		return nil, fmt.Errorf("ファイルを読めません: %w", err)
	}
	src := string(data)
	tokens, err := scanJS(src)
	if err != nil {
		return nil, fmt.Errorf("JavaScript として読めません: %w", err)
	}
	body := stateBody(tokens)
	if body == nil {
		return nil, errors.New("state の宣言がありません")
	}
	keys, rest := objectKeys(body)
	if keys == nil {
		if len(rest) == 0 {
			return nil, errors.New("state のオブジェクトが閉じていません")
		}
		return nil, fmt.Errorf("state のキーを読めません（%d行目の %s）", jsLine(src, rest[0].pos), rest[0].text)
	}
	return keys, nil
}

// bracketDepth は、字句 t による、括弧の深さの変化を返す。
func bracketDepth(t jsToken) int {
	switch {
	case t.is("{"), t.is("("), t.is("["):
		return 1
	case t.is("}"), t.is(")"), t.is("]"):
		return -1
	}
	return 0
}

// stateBody は、ファイルの一番外側で宣言している state のオブジェクトの、{ より後の字句を返す。なければ nil を返す。
func stateBody(tokens []jsToken) []jsToken {
	depth := 0
	for i, t := range tokens {
		if depth == 0 && i > 0 && i+2 < len(tokens) && t.is("state") && tokens[i+1].is("=") && tokens[i+2].is("{") &&
			slices.ContainsFunc([]string{"const", "let", "var", ","}, tokens[i-1].is) {
			return tokens[i+3:]
		}
		depth += bracketDepth(t)
	}
	return nil
}

// objectKeys は、オブジェクトの { より後の字句から、一番外側のキーを読む。
// 計算されたキーとスプレッドは、名前が分からないため飛ばす。
// 読めない場合は、キーの代わりに nil と、読めない箇所からの字句を返す。途中で終わっていれば、その字句は空になる。
func objectKeys(tokens []jsToken) (keys map[string]bool, rest []jsToken) {
	keys = map[string]bool{}
	for len(tokens) > 0 {
		// get、set、async、* は、後に名前が続く場合だけ、キーではなくメソッドの印になる。
		for len(tokens) > 1 && (tokens[0].is("*") || tokens[0].is("get") || tokens[0].is("set") || tokens[0].is("async")) &&
			!endsKey(tokens[1]) {
			tokens = tokens[1:]
		}
		t := tokens[0]
		switch {
		case t.is("}"):
			return keys, nil
		case t.is("["), t.is("..."):
		case t.kind == jsWord, t.kind == jsString:
			if len(tokens) > 1 && !endsKey(tokens[1]) {
				return nil, tokens[1:]
			}
			name, ok := t.stringValue()
			if t.kind == jsWord {
				name, ok = t.text, true
			}
			if ok {
				keys[name] = true
			}
		default:
			return nil, tokens
		}
		// 次のキーの前まで進む。
		depth, i := 0, 0
		for ; i < len(tokens); i++ {
			if depth == 0 && (tokens[i].is(",") || tokens[i].is("}")) {
				break
			}
			if depth += bracketDepth(tokens[i]); depth < 0 {
				return nil, tokens[i:]
			}
		}
		if i < len(tokens) && tokens[i].is(",") {
			i++
		}
		tokens = tokens[i:]
	}
	return nil, nil
}

// endsKey は、t がキーの直後に置かれる字句かを返す。
func endsKey(t jsToken) bool {
	return t.is(":") || t.is(",") || t.is("}") || t.is("(")
}
