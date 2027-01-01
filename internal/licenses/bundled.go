package licenses

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"
)

const (
	vendorList  = "vendor.json"
	noticesFile = "THIRD_PARTY_NOTICES"
)

// ---- THIRD_PARTY_NOTICES ----

// ParseNotices は、THIRD_PARTY_NOTICES を節に分ける。
//
// 見出しは、次の行が同じ長さの - だけの行とする。最初の見出しより前（= の題など）は数えない。
func ParseNotices(text []byte) ([]Section, error) {
	lines := slices.Collect(bytes.Lines(text))
	content := func(i int) string { return strings.TrimRight(string(lines[i]), "\r\n") }
	var sections []Section
	for i := range lines {
		if i+1 < len(lines) {
			name, rule := content(i), content(i+1)
			if strings.TrimSpace(name) != "" && strings.Trim(name, "-") != "" && rule == strings.Repeat("-", len([]rune(name))) {
				if slices.ContainsFunc(sections, func(s Section) bool { return s.Name == name }) {
					return nil, fmt.Errorf("%s に、%s の節が2つ以上あります", noticesFile, name)
				}
				sections = append(sections, Section{Name: name})
			}
		}
		if n := len(sections); n > 0 {
			sections[n-1].Text = append(sections[n-1].Text, lines[i]...)
		}
	}
	if len(sections) == 0 {
		return nil, fmt.Errorf("%s に、部品の節がありません", noticesFile)
	}
	return sections, nil
}

// ---- 同期元のプログラムに書かれた部品 ----

const entriesDir = "scripts/genlicenses"

// knownEntries は、同期元のプログラムに、名称を直接書いた部品。過不足があれば失敗にする。
var knownEntries = []string{"github-markdown-css", "Octicons"}

// ReadEntries は、同期元のソースから、名称を直接書いた部品を構文解析で読む。
func ReadEntries(upstream fs.FS) ([]Entry, error) {
	file := entriesDir + "/main.go"
	source, err := fs.ReadFile(upstream, file)
	if err != nil {
		return nil, err
	}
	tree, err := parser.ParseFile(token.NewFileSet(), file, source, parser.SkipObjectResolution)
	if err != nil {
		return nil, fmt.Errorf("%s を Go のソースとして読めません: %w", file, err)
	}

	var entries []Entry
	var problems []error
	read := func(literal *ast.CompositeLit) {
		fields := map[string]ast.Expr{}
		for _, e := range literal.Elts {
			if pair, ok := e.(*ast.KeyValueExpr); ok {
				if key, ok := pair.Key.(*ast.Ident); ok {
					fields[key.Name] = pair.Value
				}
			}
		}
		if selector, ok := fields["name"].(*ast.SelectorExpr); ok && selector.Sel.Name == "Name" {
			return // vendor.json の値から作るもの
		}
		name, ok := stringLiteral(fields["name"])
		if !ok {
			problems = append(problems, fmt.Errorf("%s に、名称を読めない entry があります", file))
			return
		}
		version, ok := stringLiteral(fields["version"])
		if !ok || version == "" {
			problems = append(problems, fmt.Errorf("%s から、%s の版を読めません", file, name))
			return
		}
		entries = append(entries, Entry{Name: name, Version: version})
	}
	ast.Inspect(tree, func(n ast.Node) bool {
		literal, ok := n.(*ast.CompositeLit)
		if !ok {
			return true
		}
		if isEntryType(literal.Type) {
			read(literal)
		}
		// []entry{{…}} のように、要素の型を省いた書き方も読む。
		if list, ok := literal.Type.(*ast.ArrayType); ok && isEntryType(list.Elt) {
			for _, e := range literal.Elts {
				if item, ok := e.(*ast.CompositeLit); ok && item.Type == nil {
					read(item)
				}
			}
		}
		return true
	})

	count := map[string]int{}
	for i, e := range entries {
		count[e.Name]++
		if !slices.Contains(knownEntries, e.Name) {
			problems = append(problems, fmt.Errorf("%s に、確かめていない部品 %s があります", file, e.Name))
			continue
		}
		data, err := fs.ReadFile(upstream, entriesDir+"/texts/"+strings.ToLower(e.Name)+".txt")
		if err != nil {
			problems = append(problems, fmt.Errorf("%s のライセンス文書を読めません: %w", e.Name, err))
			continue
		}
		entries[i].Text = data
	}
	for _, name := range knownEntries {
		if count[name] != 1 {
			problems = append(problems, fmt.Errorf("%s の %s が %d 件あります（1件のはずです）", file, name, count[name]))
		}
	}
	if len(problems) > 0 {
		return nil, errors.Join(problems...)
	}
	return entries, nil
}

func isEntryType(t ast.Expr) bool {
	name, ok := t.(*ast.Ident)
	return ok && name.Name == "entry"
}

func stringLiteral(e ast.Expr) (string, bool) {
	literal, ok := e.(*ast.BasicLit)
	if !ok || literal.Kind != token.STRING {
		return "", false
	}
	text, err := strconv.Unquote(literal.Value)
	return text, err == nil
}

// ---- vendor.json の部品 ----

// vendorItem は、vendor.json の1項目。使わない項目は読み飛ばす。
type vendorItem struct {
	Name      string `json:"name"`
	Version   string `json:"version"`
	SPDX      string `json:"spdx"`
	License   string `json:"license"` // 文書の場所。vendor.json のあるフォルダーから書く
	BundledIn string `json:"bundledIn"`
}

// folder は、項目の文書がある、直下のフォルダーの名前を返す。
func (v vendorItem) folder() string {
	folder, _, _ := strings.Cut(v.License, "/")
	return folder
}

// ScanBundled は、同梱のファイル（同期元の frontend/vendor/）の部品を調べる。
// 記載の漏れは err、ライセンスの問題は problems で返す。
func ScanBundled(vendor fs.FS, supplements []Supplement) (list []Software, problems []Problem, err error) {
	data, err := fs.ReadFile(vendor, vendorList)
	if err != nil {
		return nil, nil, err
	}
	var items []vendorItem
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, nil, fmt.Errorf("%s を読めません: %w", vendorList, err)
	}
	notices, err := checkVendor(vendor, items)
	if err != nil {
		return nil, nil, err
	}

	versions := map[string]string{}
	for _, v := range items {
		versions[v.Name] = v.Version
	}
	for _, v := range items {
		s := Software{Group: GroupBundled, Name: v.Name, Version: v.Version, BundledIn: v.BundledIn}
		if path.Base(v.License) != noticesFile {
			text, err := fs.ReadFile(vendor, v.License)
			if err != nil {
				return nil, nil, err
			}
			s.Documents = append(s.Documents, Document{Name: path.Base(v.License), Role: RoleLicense, Text: text})
		}
		if section, ok := findSection(notices[v.folder()], v); ok {
			s.Documents = append(s.Documents, Document{Name: noticesFile, Role: RoleLicense, Text: section.Text})
		}
		resolved, problem := Resolve(s, versions[v.BundledIn], supplements)
		if problem == nil {
			problem = applyListed(&resolved, v.SPDX)
		}
		if problem != nil {
			problems = append(problems, *problem)
			continue
		}
		list = append(list, resolved)
		if v.Name == "KaTeX" {
			fonts, problem, err := katexFonts(vendor, v, resolved)
			if err != nil {
				return nil, nil, err
			}
			if problem != nil {
				problems = append(problems, *problem)
				continue
			}
			list = append(list, fonts)
		}
	}
	return list, problems, nil
}

// applyListed は、vendor.json の種類が、文書から決めた種類と合うことを確かめ、記載を式の順にする。
func applyListed(s *Software, spdx string) *Problem {
	if spdx == "" {
		return nil
	}
	listed, allowed := Evaluate(spdx)
	if !allowed {
		return &Problem{Name: s.Name, Version: s.displayVersion(), License: spdx, Disallowed: true, Reason: "許容していないライセンスです"}
	}
	sorted := func(expr string) []string { return sortLicenses(strings.Split(expr, " AND ")) }
	if !slices.Equal(sorted(listed), sorted(s.License)) {
		return &Problem{
			Name: s.Name, Version: s.displayVersion(),
			Reason: fmt.Sprintf("%s の種類（%s）が、文書から決めた種類（%s）と違います", vendorList, spdx, s.License),
		}
	}
	s.License = listed
	return nil
}

// findSection は、項目の節を探す。節は、bundledIn のある部品だけが持つ。
func findSection(sections []Section, v vendorItem) (Section, bool) {
	if v.BundledIn == "" {
		return Section{}, false
	}
	i := slices.IndexFunc(sections, func(s Section) bool { return s.Name == v.Name })
	if i < 0 {
		return Section{}, false
	}
	return sections[i], true
}

// checkVendor は、vendor.json に記載の漏れがないことを確かめ、フォルダーごとの THIRD_PARTY_NOTICES の節を返す。
// 食い違いは、すべて集めてから返す。
func checkVendor(vendor fs.FS, items []vendorItem) (notices map[string][]Section, err error) {
	var problems []error
	report := func(format string, args ...any) { problems = append(problems, fmt.Errorf(format, args...)) }

	owners := map[string][]string{} // フォルダーごとの、bundledIn のない項目
	folders := map[string]string{}  // bundledIn のない項目のフォルダー
	referenced := map[string]bool{}
	seen := map[string]bool{}
	for _, v := range items {
		switch {
		case v.Name == "":
			report("%s に、名称のない項目があります", vendorList)
			continue
		case seen[v.Name]:
			report("%s に、%s が2件以上あります", vendorList, v.Name)
		case !fs.ValidPath(v.License) || !strings.Contains(v.License, "/"):
			report("%s の %s の文書の場所が正しくありません: %q", vendorList, v.Name, v.License)
			continue
		}
		seen[v.Name] = true
		referenced[v.License] = true
		if info, err := fs.Stat(vendor, v.License); err != nil || info.IsDir() {
			report("%s のライセンス文書 %s がありません", v.Name, v.License)
		}
		if v.BundledIn == "" {
			owners[v.folder()] = append(owners[v.folder()], v.Name)
			folders[v.Name] = v.folder()
			if v.Version == "" {
				report("%s の %s に版がありません", vendorList, v.Name)
			}
		}
	}
	for _, v := range items {
		if v.BundledIn != "" && (folders[v.BundledIn] == "" || folders[v.BundledIn] != v.folder()) {
			report("%s の %s を含む %s が、同じフォルダーの項目にありません", vendorList, v.Name, v.BundledIn)
		}
	}

	top, err := fs.ReadDir(vendor, ".")
	if err != nil {
		return nil, err
	}
	for _, e := range top {
		switch {
		case !e.IsDir() && e.Name() != vendorList:
			report("%s に記載のないファイルがあります: %s", vendorList, e.Name())
		case e.IsDir() && len(owners[e.Name()]) != 1:
			report("フォルダー %s の、bundledIn のない項目が %d 件あります（1件のはずです）", e.Name(), len(owners[e.Name()]))
		}
	}

	notices = map[string][]Section{}
	err = fs.WalkDir(vendor, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !isLicenseFile(name) {
			return err
		}
		if !referenced[name] {
			report("ライセンス文書 %s が、%s のどの項目からも参照されていません", name, vendorList)
		}
		if path.Base(name) != noticesFile {
			return nil
		}
		data, err := fs.ReadFile(vendor, name)
		if err != nil {
			return err
		}
		sections, err := ParseNotices(data)
		if err != nil {
			report("%s: %w", name, err)
			return nil
		}
		folder := path.Dir(name)
		notices[folder] = sections
		for _, s := range sections {
			if !slices.ContainsFunc(items, func(v vendorItem) bool {
				return v.Name == s.Name && v.BundledIn != "" && v.folder() == folder
			}) {
				report("%s の節 %s に当たる項目が、%s にありません", name, s.Name, vendorList)
			}
		}
		for _, v := range items {
			if _, ok := findSection(sections, v); v.License == name && !ok {
				report("%s に、%s の節がありません", name, v.Name)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return notices, errors.Join(problems...)
}

// isLicenseFile は、ライセンスの文書（LICENSE* など、THIRD_PARTY_NOTICES、licenses/ の中）かを返す。
func isLicenseFile(name string) bool {
	if _, ok := documentRole(path.Base(name)); ok || path.Base(name) == noticesFile {
		return true
	}
	return slices.Contains(strings.Split(path.Dir(name), "/"), "licenses")
}

// katexFonts は、KaTeX のフォントの記載を作る。KaTeX の文書に、フォントの著作権表示と OFL-1.1 の全文を加える。
func katexFonts(vendor fs.FS, v vendorItem, katex Software) (Software, *Problem, error) {
	fonts, err := fs.Sub(vendor, v.folder()+"/fonts")
	if err != nil {
		return Software{}, nil, err
	}
	names, err := fs.Glob(fonts, "*.ttf")
	if err != nil {
		return Software{}, nil, err
	}
	if len(names) == 0 {
		return Software{}, nil, fmt.Errorf("%s のフォント（.ttf）がありません", v.Name)
	}
	found, err := FontNotices(fonts, names)
	if err != nil {
		return Software{}, nil, err
	}
	s := Software{Group: GroupBundled, Name: "KaTeX fonts", Version: v.Version}
	license, allowed := combine([]string{katex.License, "OFL-1.1"})
	if !allowed {
		return Software{}, &Problem{Name: s.Name, Version: s.Version, License: license, Disallowed: true, Reason: "許容していないライセンスです"}, nil
	}
	s.License = license
	s.Documents = append(slices.Clone(katex.Documents),
		Document{Name: "Font copyright notices" + addedMark, Role: RoleAdded, Text: []byte(strings.Join(found, "\n\n") + "\n")},
		addedText("OFL-1.1"))
	sortDocuments(s.Documents)
	return s, nil, nil
}
