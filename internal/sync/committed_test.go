package sync

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/kznagamori/MarkViewKit/internal/testenv"
	"github.com/kznagamori/MarkViewKit/markview"
)

var semverPattern = regexp.MustCompile(`^v(\d+)\.(\d+)\.(\d+)(?:-rc\.(\d+))?$`)

// versionKey は、同期元のタグ（vX.Y.Z か vX.Y.Z-rc.N）を、そのまま順に比べられる数の並びにする。
// 一覧の範囲の判断を、実装の関数に頼らずに行うために使う。
func versionKey(tag string) ([]int, error) {
	m := semverPattern.FindStringSubmatch(tag)
	if m == nil {
		return nil, fmt.Errorf("版を読めない: %q", tag)
	}
	var key []int
	for _, s := range m[1:4] {
		n, err := strconv.Atoi(s)
		if err != nil {
			return nil, err
		}
		key = append(key, n)
	}
	if m[4] == "" {
		return append(key, 1, 0), nil // 正式版は、プレリリースより新しい
	}
	n, err := strconv.Atoi(m[4])
	return append(key, 0, n), err
}

// inRange は、tag が項目の版の範囲に入るかを返す。
func inRange(item Item, tag string) (bool, error) {
	key, err := versionKey(tag)
	if err != nil {
		return false, err
	}
	for _, limit := range []struct {
		tag  string
		want func(int) bool
	}{{item.From, func(c int) bool { return c >= 0 }}, {item.Before, func(c int) bool { return c < 0 }}} {
		if limit.tag == "" {
			continue
		}
		bound, err := versionKey(limit.tag)
		if err != nil {
			return false, err
		}
		if !limit.want(slices.Compare(key, bound)) {
			return false, nil
		}
	}
	return true, nil
}

// matches は、生成したファイル name が項目から作られるものかと、元のパスを返す。
func (o planned) matches(name string) (source string, ok bool) {
	for _, suffix := range []string{"/**", "/*"} {
		dir, isFolder := strings.CutSuffix(o.Source, suffix)
		if !isFolder {
			continue
		}
		rest, inside := strings.CutPrefix(name, strings.TrimSuffix(o.Target, "/")+"/")
		if !inside || suffix == "/*" && strings.Contains(rest, "/") {
			return "", false
		}
		return dir + "/" + rest, true
	}
	return o.Source, name == o.Target
}

// planned は、同期元のタグに当てはまる、取り込みの一覧の項目。
type planned struct{ Item }

// checkCommitted は、生成ライブラリのファイルが、manifest.json、取り込みの一覧、ひな形のとおりかを調べ、問題を返す。
func checkCommitted(files map[string]string, folders []string, plan Plan, templates fs.FS) []string {
	var problems []string
	report := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }

	var manifest Manifest
	if err := json.Unmarshal([]byte(files["manifest.json"]), &manifest); err != nil {
		return []string{fmt.Sprintf("manifest.json を読めない: %v", err)}
	}
	var items []planned
	for _, item := range plan.Items {
		ok, err := inRange(item, manifest.Upstream)
		if err != nil {
			return []string{fmt.Sprintf("一覧の範囲を判断できない: %v", err)}
		}
		if ok {
			items = append(items, planned{item})
		}
	}
	if len(items) == 0 || len(manifest.Files) == 0 {
		return []string{fmt.Sprintf("一覧の項目 = %d、manifest.json のファイル = %d, want どちらも1以上", len(items), len(manifest.Files))}
	}
	template := func(name string) string {
		data, err := fs.ReadFile(templates, name)
		if err != nil {
			report("ひな形を読めない: %v", err)
		}
		return string(data)
	}

	// 一覧からではなく、同期のたびに必ず作成するファイル（D-17）。
	alwaysGenerated := []string{"settings_gen.go", "upstream_gen.go", "THIRD-PARTY-LICENSES.txt"}
	listed := map[string]bool{"manifest.json": true}
	used := make([]bool, len(items))
	for _, f := range manifest.Files {
		if listed[f.Path] {
			report("%s: manifest.json に2回ある", f.Path)
		}
		listed[f.Path] = true
		data, ok := files[f.Path]
		if !ok {
			report("%s: manifest.json にあるが、ファイルがない", f.Path)
			continue
		}
		if got := sha256Hex(data); got != f.SHA256 {
			report("%s: SHA-256 = %s, manifest.json は %s", f.Path, got, f.SHA256)
		}
		if strings.HasSuffix(f.Path, ".go") && (f.Kind == "added" || f.Kind == "replaced" || f.Kind == "generated") &&
			!strings.HasPrefix(data, generatedHeader) {
			report("%s: 1行目が %q ではない", f.Path, strings.TrimSpace(generatedHeader))
		}
		if slices.Contains(alwaysGenerated, f.Path) {
			if f.Kind != "generated" {
				report("%s: 種類 = %q, want generated", f.Path, f.Kind)
			}
			continue
		}
		matched := 0
		for i, item := range items {
			source, ok := item.matches(f.Path)
			if !ok || f.Kind != item.Kind || f.Source != source {
				continue
			}
			matched++
			used[i] = true
			switch {
			case f.Path == "assets/frame.html":
				for _, problem := range checkFrame(data, template(item.Template), nil) {
					report("%s: %s", f.Path, problem)
				}
			case f.Kind == "added" || f.Kind == "replaced":
				if data != template(item.Template) {
					report("%s: 内容が、ひな形 %s と違う", f.Path, item.Template)
				}
			}
		}
		if matched != 1 {
			report("%s（種類 %s、元 %q）: 当てはまる一覧の項目 = %d, want 1", f.Path, f.Kind, f.Source, matched)
		}
	}
	for i, item := range items {
		if !used[i] {
			report("一覧の項目（%s、%q → %q）のファイルがない", item.Kind, item.Source, item.Target)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if !listed[name] {
			report("%s: manifest.json にない", name)
		}
	}
	for _, folder := range folders {
		if path.Base(folder) == "vendor" {
			report("%s: vendor という名前のフォルダーがある", folder)
		}
	}
	return problems
}

// T-40: コミット済みの markview/ が、手で編集されず、今の取り込みの一覧とひな形から作ったものと一致することを確かめる。
func TestT40_CommittedLibraryIsNotEdited(t *testing.T) {
	t.Parallel()
	root := filepath.Join(testenv.Root(t), "markview")
	if _, err := os.Stat(filepath.Join(root, "manifest.json")); err != nil {
		t.Fatalf("生成ライブラリがない（同期していない）: %v", err)
	}
	files := map[string]string{}
	var folders []string
	for name, data := range readTree(t, root) {
		if folder, ok := strings.CutSuffix(name, "/"); ok {
			folders = append(folders, folder)
		} else {
			files[name] = data
		}
	}
	for _, problem := range checkCommitted(files, folders, DefaultPlan(), DefaultTemplates()) {
		t.Error(problem)
	}

	goFiles := 0
	for name, data := range files {
		if !strings.HasSuffix(name, ".go") {
			continue
		}
		goFiles++
		for _, p := range importsOf(t, name, data) {
			if strings.Contains(p, "github.com/wailsapp/") || strings.Contains(p, "github.com/kznagamori/go_MarkView/") {
				t.Errorf("%s: 使ってはいけない import %q がある", name, p)
			}
		}
	}
	if goFiles == 0 {
		t.Error("調べる Go のファイルがない")
	}

	// 対照: 写しの1つのファイルを1バイトだけ変えると、同じ検査で、そのファイルの問題が見つかる。
	const edited = "assets/css/base.css"
	if files[edited] == "" {
		t.Fatalf("対照に使う %s がない", edited)
	}
	changed := maps.Clone(files)
	data := []byte(changed[edited])
	data[len(data)/2] ^= 1
	changed[edited] = string(data)
	before := checkCommitted(files, folders, DefaultPlan(), DefaultTemplates())
	after := checkCommitted(changed, folders, DefaultPlan(), DefaultTemplates())
	if len(after) != len(before)+1 || !slices.ContainsFunc(after, func(p string) bool { return strings.HasPrefix(p, edited+": SHA-256") }) {
		t.Errorf("対照: 1バイト変えた後の問題 = %q, want %s の SHA-256 の違いが1つ増える", after, edited)
	}
}

// T-41: README.md に書かれた生成元のバージョンが、生成ライブラリの同期元のタグと一致することを確かめる。
func TestT41_ReadmeShowsUpstreamVersion(t *testing.T) {
	t.Parallel()
	readme := readFile(t, testenv.Root(t), "README.md")
	lines := regexp.MustCompile(`(?m)^.*生成元の go_MarkView のバージョン.*$`).FindAllString(readme, -1)
	if len(lines) != 1 {
		t.Fatalf("「生成元の go_MarkView のバージョン」の行 = %q, want 1行", lines)
	}
	got := regexp.MustCompile(`v\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?`).FindAllString(lines[0], -1)
	if want := markview.UpstreamVersion(); len(got) != 1 || got[0] != want {
		t.Errorf("README.md のタグ = %q, want 生成ライブラリの %q だけ（行: %q）", got, want, lines[0])
	}
}
