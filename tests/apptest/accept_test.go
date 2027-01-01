//go:build apps

package apptest

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/kznagamori/MarkViewKit/internal/moduletest"
	"github.com/kznagamori/MarkViewKit/internal/testenv"
	"github.com/kznagamori/MarkViewKit/tests/apps/shared"
	"github.com/kznagamori/MarkViewKit/tests/internal/extserver"
	"github.com/kznagamori/MarkViewKit/tests/internal/upstream"
)

// apps は、確認用アプリ。どのテストも、両方で合格する必要がある。
var apps = []string{"wailsv3", "wailsv2"}

// acceptIDs は、受け入れ条件の組で行うすべての ID（テスト仕様書の「環境」に「アプリ」とあるもの）を返す。
// T-105 だけは、2つのアプリを同時に起動する TestT105_TwoAppsDoNotShareSettings で行う。
func acceptIDs() []string {
	ids := []string{
		// system-rendering.md
		"T-102", "T-103", "T-104", "T-107", "T-108", "T-110", "T-111", "T-112",
		"T-113", "T-114", "T-115", "T-117", "T-118",
		// system-interaction.md
		"T-119", "T-120", "T-121", "T-122", "T-124", "T-125", "T-126", "T-127", "T-128",
		"T-130", "T-131", "T-132", "T-134", "T-135", "T-136", "T-140", "T-141", "T-142",
		// system-platform.md
		"T-143", "T-144", "T-145", "T-146", "T-148",
	}
	if runtime.GOOS == "windows" {
		ids = append(ids, "T-116") // アプリ（Windows だけ）
	}
	return ids
}

// e2eIDs は、E2E の組で行うすべての ID（e2e-auto.md の「アプリ（E2E）」）。
var e2eIDs = []string{"T-163", "T-164", "T-165", "T-166", "T-167", "T-168", "T-169"}

// 受け入れ条件の組、E2E の組、Windows では比較の組を、アプリごとに1回ずつ起動する。
// 結果には、その OS で行うすべての ID があり、どれも合格している。
// 1つの ID だけを見るときは、-run 'TestApps/wailsv3/accept/T-102' のように指定する。
func TestApps(t *testing.T) {
	for _, app := range apps {
		t.Run(app, func(t *testing.T) {
			t.Run("accept", func(t *testing.T) {
				missing := acceptMissing(t)
				r := runApp(t, appRun{Path: builtApp(t, app), Group: "accept", Server: extserver.Start(t).URL()})
				r.verify(t, acceptIDs(), map[string]func(*testing.T, []partResult){
					"T-146": func(t *testing.T, parts []partResult) { wantAbout(t, parts, "dev", true) },
					"T-148": func(t *testing.T, parts []partResult) { wantAbout(t, parts, "dev", false) },
				}, missing)
			})
			t.Run("e2e", func(t *testing.T) {
				r := runApp(t, appRun{Path: builtApp(t, app), Group: "e2e", Server: extserver.Start(t).URL()})
				r.verify(t, e2eIDs, map[string]func(*testing.T, []partResult){
					"T-169": func(t *testing.T, parts []partResult) { wantAbout(t, parts, "dev", false) },
				}, nil)
			})
			// 同期元が macOS に対応せず、Linux では Chrome だけで比べるので、Windows だけで行う（Q-100）。
			if runtime.GOOS == "windows" {
				t.Run("compare", func(t *testing.T) {
					r := runApp(t, appRun{
						Path: builtApp(t, app), Group: "compare", Server: extserver.Start(t).URL(),
						Upstream: upstream.Start(t, upstream.Dir(t)),
					})
					r.verify(t, []string{"T-106"}, nil, nil)
				})
			}
		})
	}
}

// acceptMissing は、受け入れ条件の組に必要な環境を、アプリを起動する前に調べ、足りないものの理由を ID ごとに返す。
// 画面側からは testenv.Missing を呼べないためである。
func acceptMissing(t *testing.T) map[string]string {
	t.Helper()
	missing := map[string]string{}
	if runtime.GOOS != "windows" {
		return missing // 足りなくなりうるのは、Windows だけにあるもの
	}
	dir := t.TempDir()
	target := filepath.Join(dir, "target.txt")
	if err := os.WriteFile(target, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(dir, "link.txt")); err != nil {
		missing["T-113"] = "シンボリックリンクを作れない（開発者モードか管理者の権限が必要）: " + err.Error()
	}
	// 一時フォルダーのあるドライブの、管理用の共有フォルダー。
	volume := filepath.VolumeName(target)
	unc := `\\localhost\` + strings.TrimSuffix(volume, ":") + "$" + strings.TrimPrefix(target, volume)
	if data, err := os.ReadFile(unc); err != nil || string(data) != "x" {
		missing["T-116"] = "共有フォルダーの " + unc + " を読めない（管理用の共有と、その権限が必要）: " + fmt.Sprint(err)
	}
	return missing
}

// T-105: 2つのアプリを同時に起動して交互に描画しても、設定が互いに影響しない。
// 順番は、外部の画像のサーバーの合図で決める。手順は checks/application.js に書いてある。
func TestT105_TwoAppsDoNotShareSettings(t *testing.T) {
	paths := map[string]string{}
	for _, app := range apps {
		paths[app] = builtApp(t, app)
	}
	server := extserver.Start(t).URL()
	// この合図がある回では、受け入れ条件の組のうち、T-105 だけを行う。
	resp, err := http.Get(server + "/__control/set?name=T-105-pair")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("合図を出せない: %s", resp.Status)
	}
	for _, app := range apps {
		t.Run(app, func(t *testing.T) {
			t.Parallel() // 2つの子テストを同時に動かす
			runApp(t, appRun{Path: paths[app], Group: "accept", Server: server}).verify(t, []string{"T-105"}, nil, nil)
		})
	}
}

// T-147（アプリ（取り込み））: タグを指定して go get した確認用アプリを、ビルドして描画できる。
// バージョンは、指定したタグと一致する。
func TestT147_AppsBuiltFromTaggedModule(t *testing.T) {
	repo := filepath.Join(t.TempDir(), "repo")
	moduletest.CopyRepo(t, repo)
	tags := []string{"v0.1.0-rc.1", "v0.1.0"}
	for _, tag := range tags {
		moduletest.Git(t, repo, "tag", tag)
	}
	env := moduletest.Env(t, repo)
	cached := cachedVersions(t)
	for _, tag := range tags {
		for _, app := range apps {
			t.Run(tag+"/"+app, func(t *testing.T) {
				dir := filepath.Join(t.TempDir(), app)
				copyTree(t, filepath.Join(testenv.Root(t), "tests", "apps", app), dir, func(rel string) bool {
					return rel == "bin" || rel == "build/bin" // 前のビルドの結果
				})
				moduletest.DropReplace(t, dir)
				moduletest.Go(t, dir, env, "get", "github.com/kznagamori/MarkViewKit/markview@"+tag)
				r := runApp(t, appRun{Path: buildApp(t, app, dir, tag, env), Group: "module"})
				r.verify(t, []string{"T-147"}, map[string]func(*testing.T, []partResult){
					"T-147": func(t *testing.T, parts []partResult) { wantAbout(t, parts, tag, true) },
				}, nil)
			})
		}
	}
	if got := cachedVersions(t); !slices.Equal(got, cached) {
		t.Errorf("開発者のモジュールのキャッシュに、仮の版が残った\n実際の値: %v\n期待する値: %v", got, cached)
	}
}

// cachedVersions は、開発者のモジュールのキャッシュにある、MarkViewKit のファイルの名前を返す。
func cachedVersions(t *testing.T) []string {
	t.Helper()
	cache := strings.TrimSpace(moduletest.Go(t, testenv.Root(t), os.Environ(), "env", "GOMODCACHE"))
	if _, err := os.Stat(cache); err != nil {
		t.Fatalf("モジュールのキャッシュがない: %v", err)
	}
	var list []string
	for _, pattern := range []string{"github.com/kznagamori/!mark!view!kit@*", "cache/download/github.com/kznagamori/!mark!view!kit/@v/*"} {
		found, err := filepath.Glob(filepath.Join(cache, filepath.FromSlash(pattern)))
		if err != nil {
			t.Fatal(err)
		}
		list = append(list, found...)
	}
	return list
}

// wantAbout は、画面から取得した6項目を、リポジトリのファイルの内容と比べる。
// textBox が true なら、About の画面の TextBox の値も比べる。
func wantAbout(t *testing.T, parts []partResult, version string, textBox bool) {
	t.Helper()
	want := shared.About{
		Author: "kznagamori", RepositoryURL: "https://github.com/kznagamori/MarkViewKit", License: "MIT License",
		Version: version, UpstreamVersion: recordedTag(t), ThirdPartyLicenses: licenseText(t),
	}
	found := false
	for _, p := range parts {
		if len(p.Extra) == 0 {
			continue
		}
		var got struct {
			About   shared.About `json:"about"`
			TextBox *string      `json:"textBox"`
		}
		if err := json.Unmarshal(p.Extra, &got); err != nil {
			t.Fatalf("画面から取得した値を読めない: %v\n%.500s", err, p.Extra)
		}
		found = true
		// 全文は長いので、違う場所だけを表示する。
		if text := got.About.ThirdPartyLicenses; text != want.ThirdPartyLicenses {
			t.Errorf("Third-party licenses が、THIRD-PARTY-LICENSES.txt と違う: %s", firstDifference(text, want.ThirdPartyLicenses))
		}
		if textBox {
			switch {
			case got.TextBox == nil:
				t.Error("About の画面の TextBox の値がない")
			case *got.TextBox != want.ThirdPartyLicenses:
				t.Errorf("TextBox の値が、THIRD-PARTY-LICENSES.txt と違う: %s", firstDifference(*got.TextBox, want.ThirdPartyLicenses))
			}
		}
		short := want
		short.ThirdPartyLicenses, got.About.ThirdPartyLicenses = "", ""
		if got.About != short {
			t.Errorf("6項目が違う\n実際の値: %+v\n期待する値: %+v", got.About, short)
		}
	}
	if !found {
		t.Error("画面から取得した6項目がない")
	}
}

// firstDifference は、2つの文字列が初めて違う行を返す。
func firstDifference(got, want string) string {
	g, w := strings.Split(got, "\n"), strings.Split(want, "\n")
	for i := range max(len(g), len(w)) {
		a, b := "（なし）", "（なし）"
		if i < len(g) {
			a = strconv.Quote(g[i])
		}
		if i < len(w) {
			b = strconv.Quote(w[i])
		}
		if a != b {
			return strconv.Itoa(i+1) + "行目\n実際の値: " + a + "\n期待する値: " + b
		}
	}
	return "違いがない"
}

// recordedTag は、markview/upstream_gen.go に書かれた同期元のタグを返す（D-17）。
func recordedTag(t *testing.T) string {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(testenv.Root(t), "markview", "upstream_gen.go"), nil, 0)
	if err != nil {
		t.Errorf("同期元のタグを読めない: %v", err)
		return ""
	}
	tag := ""
	ast.Inspect(file, func(n ast.Node) bool {
		if spec, ok := n.(*ast.ValueSpec); ok && len(spec.Names) == 1 && spec.Names[0].Name == "upstreamVersion" && len(spec.Values) == 1 {
			if lit, ok := spec.Values[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
				tag, _ = strconv.Unquote(lit.Value)
			}
		}
		return true
	})
	if tag == "" {
		t.Error("markview/upstream_gen.go に、定数 upstreamVersion がない")
	}
	return tag
}

// licenseText は、リポジトリの THIRD-PARTY-LICENSES.txt の全文を返す。
func licenseText(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(testenv.Root(t), "THIRD-PARTY-LICENSES.txt"))
	if err != nil {
		t.Errorf("ライセンスのファイルを読めない: %v", err)
	}
	return string(data)
}
