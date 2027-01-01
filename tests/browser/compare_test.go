package browser

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	gosync "sync"
	"testing"

	"github.com/chromedp/chromedp"

	"github.com/kznagamori/MarkViewKit/internal/sync"
	"github.com/kznagamori/MarkViewKit/internal/testenv"
	"github.com/kznagamori/MarkViewKit/markview"
	"github.com/kznagamori/MarkViewKit/tests/internal/upstream"
)

var (
	upstreamOnce  gosync.Once
	upstreamShare string
	upstreamError string
)

// upstreamTB は、すべてのテストの後に同期元の画面を止めるときの失敗も表示する。
type upstreamTB struct{ mainTB }

func (upstreamTB) Errorf(f string, a ...any) { fmt.Fprintf(os.Stderr, f+"\n", a...) }

// upstreamURL は、比較用の同期元の画面を1回だけ起動し、その URL を返す。すべてのテストで共有し、最後に止める。
func upstreamURL(t *testing.T) string {
	t.Helper()
	dir := upstream.Dir(t)
	upstreamOnce.Do(func() {
		defer func() {
			if r := recover(); r != nil { // mainTB の Fatal は panic になる
				upstreamError = fmt.Sprint(r)
			}
		}()
		upstreamShare = upstream.Start(upstreamTB{}, dir)
	})
	if upstreamShare == "" {
		t.Fatalf("同期元の画面を用意できない: %s", upstreamError)
	}
	return upstreamShare
}

// TestT106_SameAsUpstream は、同期元と同じ表示になることを確かめる。
// 確かめる内容は tests/apps/shared/web/checks/compare.js に書く。
func TestT106_SameAsUpstream(t *testing.T) {
	url := upstreamURL(t)
	t.Run("写したファイルが同期元と一致する", copiedFilesMatch)
	parts := runComparison(t, "T-106", url, nil)
	// 文書を加えたときに、比較から漏れないようにする。
	files, err := filepath.Glob(filepath.Join(testenv.Root(t), "tests", "testdata", "frontmatter-*.md"))
	if err != nil || len(files) == 0 {
		t.Fatalf("frontmatter-*.md が見つからない: %v", err)
	}
	for _, f := range files {
		if !slices.Contains(parts, filepath.Base(f)) {
			t.Errorf("%s を比べていない", filepath.Base(f))
		}
	}
}

// copiedFilesMatch は、manifest.json で「写した」と記録されたファイルの内容と記録が、
// 元のパスのファイルと一致することを確かめる（system.md の「比較用の同期元の画面」の手順 2）。
func copiedFilesMatch(t *testing.T) {
	dir := upstream.Dir(t)
	lib := filepath.Join(testenv.Root(t), "markview")
	data, err := os.ReadFile(filepath.Join(lib, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m sync.Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("manifest.json を読めない: %v", err)
	}
	if got := markview.UpstreamVersion(); m.Upstream != got {
		t.Errorf("manifest.json の同期元 = %q、UpstreamVersion() = %q", m.Upstream, got)
	}
	n := 0
	for _, f := range m.Files {
		if f.Kind != sync.KindCopied {
			continue
		}
		n++
		if got := fileHash(t, dir, f.Source); got != f.SHA256 {
			t.Errorf("同期元の %s のハッシュ = %s、manifest.json の %s の記録 = %s", f.Source, got, f.Path, f.SHA256)
		}
		if got := fileHash(t, lib, f.Path); got != f.SHA256 {
			t.Errorf("生成ライブラリの %s のハッシュ = %s、manifest.json の記録 = %s", f.Path, got, f.SHA256)
		}
	}
	if n == 0 {
		t.Error("manifest.json に「写した」ファイルが1つもない")
	}
}

func fileHash(t *testing.T, dir, name string) string {
	t.Helper()
	if !filepath.IsLocal(filepath.FromSlash(name)) {
		t.Fatalf("フォルダーの外を指すパス: %q", name)
	}
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
	if err != nil {
		t.Errorf("ファイルを読めない: %v", err)
	}
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

// comparison は、compare.js が結果に加える、1つの比較の違い。
type comparison struct {
	Name  string          `json:"name"`
	Count int             `json:"count"`
	Diffs json.RawMessage `json:"diffs"`
	Shots []struct {
		Side string `json:"side"`
		PNG  []byte `json:"png"` // base64
	} `json:"shots"`
}

// runComparison は、id の確認を、部分ごとに並列に実行し、行った部分の名前を返す。
// 違いがあれば、そのすべてと、両方の画面の画像を tests/results/ に書く。only があれば、その部分だけを行う。
func runComparison(t *testing.T, id, url string, only func(part string) bool) []string {
	t.Helper()
	list := newPage(t, "").run("list")
	if !list.OK {
		t.Fatalf("確認の一覧を読めない: %s", list.Error)
	}
	var parts []string
	for i, c := range list.List {
		if c.ID != id || (only != nil && !only(c.Part)) {
			continue
		}
		parts = append(parts, c.Part)
		t.Run(unsafeName.ReplaceAllString(c.Part, "_"), func(t *testing.T) {
			t.Parallel()
			p := newPage(t, url)
			r := p.run(fmt.Sprint(i))
			saveComparisons(t, p, id+"_"+c.Part)
			if r.Error != "" {
				t.Fatalf("確認を実行できない: %s", r.Error)
			}
			for _, s := range r.Steps {
				if !s.OK {
					t.Errorf("%s\n  実際の値: %s\n  期待する値: %s", s.Name, s.Actual, s.Expected)
				}
			}
			if len(r.Steps) == 0 || (!r.OK && !t.Failed()) {
				t.Errorf("確かめたことがないか、合否が合わない: %+v", r)
			}
		})
	}
	if len(parts) == 0 {
		t.Fatalf("%s の確認が登録されていない", id)
	}
	return parts
}

// saveComparisons は、画面に残った違いと画像を、tests/results/ に書く。
func saveComparisons(t *testing.T, p *page, name string) {
	t.Helper()
	raw, err := chromedp.Run(p.ctx, chromedp.Evaluate[string](`JSON.stringify(window.mvkResult?.extra?.compare ?? [])`))
	if err != nil {
		t.Errorf("違いを読めない: %v", err)
		return
	}
	var list []comparison
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		t.Errorf("違いを読めない: %v", err)
		return
	}
	for _, c := range list {
		base := unsafeName.ReplaceAllString(strings.Join([]string{name, c.Name}, "_"), "_")
		writeResult(base+".json", map[string]any{"name": c.Name, "count": c.Count, "diffs": c.Diffs})
		for _, s := range c.Shots {
			file := filepath.Join("..", "results", base+"_"+s.Side+".png")
			if err := os.WriteFile(file, s.PNG, 0o644); err != nil {
				t.Errorf("画面の画像を書けない: %v", err)
				continue
			}
			t.Logf("画面の画像: tests/results/%s", filepath.Base(file))
		}
	}
}
