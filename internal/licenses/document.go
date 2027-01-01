package licenses

import (
	"embed"
	"io/fs"
	"path"
	"slices"
	"strings"
)

// texts は、MarkViewKit が持つライセンスの全文。文書に全文がないソフトウェアに加える。
//
//go:embed texts/*.txt
var texts embed.FS

// addedMark は、MarkViewKit が補った文書の名前の末尾。
const addedMark = " (added by MarkViewKit)"

// addedText は、MarkViewKit が持つ、name の種類の全文を返す。
func addedText(name string) Document {
	data, err := texts.ReadFile("texts/" + name + ".txt")
	if err != nil {
		panic(err) // 埋め込んだファイルの名前の誤り
	}
	return Document{Name: name + addedMark, Role: RoleAdded, Text: data}
}

// documentRole は、ファイルの名前から役割を決める。ライセンスの文書でなければ ok は false。
func documentRole(name string) (role Role, ok bool) {
	upper := strings.ToUpper(name)
	switch path.Ext(upper) {
	case ".GO", ".JS", ".MJS", ".CSS": // license.go などのソース
		return 0, false
	}
	for _, r := range []struct {
		prefix string
		role   Role
	}{
		{"LICENSE", RoleLicense}, {"LICENCE", RoleLicense}, {"COPYING", RoleLicense}, {"ATTRIB", RoleLicense},
		{"NOTICE", RoleNotice}, {"PATENTS", RolePatents},
	} {
		if strings.HasPrefix(upper, r.prefix) {
			return r.role, true
		}
	}
	return 0, false
}

// sortDocuments は、文書を、役割の順、名前のバイトの順に並べる。
func sortDocuments(docs []Document) {
	slices.SortStableFunc(docs, func(a, b Document) int {
		if a.Role != b.Role {
			return int(a.Role) - int(b.Role)
		}
		return strings.Compare(a.Name, b.Name)
	})
}

// SelectDocuments は、モジュールのルートから、載せる文書を順に選ぶ。文書がなければ空を返す。
// 種類の判定に使う文書がない場合も、文書がないとみなす。
func SelectDocuments(root fs.FS) ([]Document, error) {
	entries, err := fs.ReadDir(root, ".")
	if err != nil {
		return nil, err
	}
	var docs []Document
	for _, e := range entries {
		role, ok := documentRole(e.Name())
		if !ok || e.IsDir() {
			continue
		}
		data, err := fs.ReadFile(root, e.Name())
		if err != nil {
			return nil, err
		}
		docs = append(docs, Document{Name: e.Name(), Role: role, Text: data})
	}
	if !slices.ContainsFunc(docs, func(d Document) bool { return d.Role == RoleLicense }) {
		return nil, nil
	}
	sortDocuments(docs)
	return docs, nil
}

// findSupplement は、s の確かめた版の補足を探す。なければ空の補足を返す。
func findSupplement(s Software, containerVersion string, supplements []Supplement) Supplement {
	for _, c := range supplements {
		if c.Name != s.Name {
			continue
		}
		if s.Version != "" && c.Version == s.Version ||
			s.Version == "" && c.Version == "" && c.ContainerVersion != "" && c.ContainerVersion == containerVersion {
			return c
		}
	}
	return Supplement{}
}

// Resolve は、文書と補足から s の種類を決め、足りない全文を補う。
// containerVersion は、版の分からない部品を含んでいるソフトウェアの版。問題があれば problem を返す。
func Resolve(s Software, containerVersion string, supplements []Supplement) (resolved Software, problem *Problem) {
	supplement := findSupplement(s, containerVersion, supplements)
	resolved = s
	resolved.Documents = append(slices.Clone(s.Documents), supplement.Documents...)

	var reasons, exprs, unknown []string
	judged := 0
	for _, d := range s.Documents {
		if d.Role != RoleLicense {
			continue
		}
		judged++
		if expr, ok := Detect(d.Text); ok {
			exprs = append(exprs, expr)
		} else {
			unknown = append(unknown, d.Name+" からライセンスの種類を特定できません")
		}
	}
	switch {
	case judged > 0 && len(unknown) == 0:
	case supplement.License != "": // 自動で決められない場合だけ、補足の種類を使う
		exprs = append(exprs, supplement.License)
	case judged == 0:
		reasons = append(reasons, "ライセンス文書がありません")
	default:
		reasons = append(reasons, unknown...)
	}

	license, allowed := combine(exprs)
	if len(exprs) > 0 && !allowed {
		return resolved, &Problem{
			Name: s.Name, Version: s.displayVersion(), License: license, Disallowed: true,
			Reason: "許容していないライセンスです",
		}
	}
	resolved.License = license

	if supplement.Copyright != "" {
		resolved.Documents = append(resolved.Documents, Document{
			Name: "Copyright notice" + addedMark, Role: RoleAdded, Text: []byte(supplement.Copyright + "\n"),
		})
	}
	if len(resolved.Documents) > 0 && !slices.ContainsFunc(resolved.Documents, func(d Document) bool { return HasCopyright(d.Text) }) {
		reasons = append(reasons, "著作権表示がありません")
	}
	if len(reasons) > 0 {
		return resolved, &Problem{Name: s.Name, Version: s.displayVersion(), Reason: strings.Join(reasons, "。")}
	}

	if slices.Contains(strings.Split(license, " AND "), "Apache-2.0") &&
		!slices.ContainsFunc(resolved.Documents, func(d Document) bool { return isApacheFullText(d.Text) }) {
		resolved.Documents = append(resolved.Documents, addedText("Apache-2.0"))
	}
	sortDocuments(resolved.Documents)
	return resolved, nil
}

// combine は、文書ごとの種類の式を、すべてが適用されるものとして1つにまとめる。
// 式が1つなら式の順、複数なら許容する一覧の順に並べる。許容しなければ、元の式を返す。
func combine(exprs []string) (license string, allowed bool) {
	if len(exprs) == 1 {
		return Evaluate(exprs[0])
	}
	var names, denied []string
	for _, e := range exprs {
		list, ok := evaluate(e)
		if !ok {
			denied = append(denied, e)
		}
		for _, n := range list {
			if !slices.Contains(names, n) {
				names = append(names, n)
			}
		}
	}
	if len(denied) > 0 {
		return strings.Join(denied, " AND "), false
	}
	return strings.Join(sortLicenses(names), " AND "), len(names) > 0
}
