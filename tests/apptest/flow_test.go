//go:build realsync

package apptest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kznagamori/MarkViewKit/internal/githubtest"
	"github.com/kznagamori/MarkViewKit/internal/moduletest"
	"github.com/kznagamori/MarkViewKit/internal/sync"
	"github.com/kznagamori/MarkViewKit/tests/apps/shared"
	"github.com/kznagamori/MarkViewKit/tests/internal/upstream"
)

// 代わりの GitHub に用意するリリース（e2e.md の「同期から取り込みまでの流れ」）。
// 2つの仮のタグは、本物のリリースとは関係がない。生成元の版を変えたら、どれも読み替える。
const (
	tagReal       = "v1.2.0"      // 本物のソース
	tagWithoutTT  = "v1.3.0-rc.1" // サニタイズで <tt> を取り除くもの
	tagWithoutGHV = "v1.3.0-rc.2" // GitHub view の設定を除いたもの
	tagMissing    = "v9.9.9"      // 公開済みのリリースがない
)

// flowApps は、手順を行う確認用アプリ。両方で合格する必要がある。
var flowApps = []string{"wailsv3", "wailsv2"}

// T-170: 失敗の案内に従って直すと、生成ライブラリのない状態から生成でき、アプリに表示できる。
func TestT170_FirstSyncAfterGuidance(t *testing.T) {
	gh := newGitHub(t)
	repo := filepath.Join(t.TempDir(), "repo")
	moduletest.CopyRepo(t, repo)
	env := moduletest.Env(t, repo)
	useEnv(t, env)
	removeGenerated(t, repo)
	if changed(t, repo) == "" {
		t.Fatal("生成物を消しても、git status に何も表示されない") // 手順 6 の対照
	}
	const notCreated = "生成ライブラリは出力していません。"

	step(t, "手順1 タグを指定しない", func(t *testing.T) {
		r := runSync(t, gh, repo)
		r.wantCode(t, sync.ExitUsage)
		if r.stdout != "" {
			t.Errorf("標準出力 = %q、期待する値 = 空", r.stdout)
		}
		wantLines(t, r.stderr,
			"  指定されたタグ: 未指定",
			"  エラーの詳細: タグが指定されていません",
			"  対処方法: 公開済みの正式版またはプレリリースのタグを指定してください。")
		if !strings.Contains(r.stderr, "go run ./cmd/mvksync -tag <タグ>") {
			t.Errorf("使い方が表示されていない:\n%s", r.stderr)
		}
		if urls, dials := gh.URLs(), gh.Dials(); len(urls)+len(dials) != 0 {
			t.Errorf("GitHub への要求 = %v、接続 = %v、期待する値 = 0件", urls, dials)
		}
	})
	step(t, "手順2 リリースのないタグ", func(t *testing.T) {
		r := runSync(t, gh, repo, "-tag", tagMissing)
		r.wantCode(t, sync.ExitFailed)
		wantLines(t, r.stderr,
			"  指定されたタグ: "+tagMissing,
			"  失敗した処理: タグの確認",
			"  対処方法: GitHub Releases でタグを確認し、指定を修正してください。")
		r.wantLast(t, notCreated)
		// 手順 1 の「要求が0件」の対照: 同じ記録で、要求を見つけられる。
		if want := []string{githubtest.ReleaseURL(tagMissing)}; !slices.Equal(gh.URLs(), want) {
			t.Errorf("GitHub への要求 = %v、期待する値 = %v", gh.URLs(), want)
		}
	})
	step(t, "手順3 設定の足りない版", func(t *testing.T) {
		runSync(t, gh, repo, "-tag", tagWithoutGHV).wantMissingGitHubView(t, notCreated)
	})
	step(t, "手順4 失敗の後のフォルダー", func(t *testing.T) {
		wantAbsent(t, repo, "markview", licensesFile, ".mvksync")
		if got := changed(t, repo, "go.mod", "go.sum"); got != "" {
			t.Errorf("go.mod か go.sum が変わった:\n%s", got)
		}
	})
	step(t, "手順5 対応する版", func(t *testing.T) {
		runSync(t, gh, repo, "-tag", tagReal).wantSuccess(t, tagReal)
		wantAbsent(t, repo, ".mvksync")
	})
	step(t, "手順6 コミット済みの内容との比較", func(t *testing.T) {
		if got := changed(t, repo); got != "" {
			t.Errorf("コミット済みの内容と違う:\n%s", got)
		}
	})
	step(t, "手順7 アプリでの表示", func(t *testing.T) {
		tidy(t, repo, env)
		for _, app := range flowApps {
			v := runUpdate(t, app, filepath.Join(repo, "tests", "apps", app), env)
			v.wantVersions(t, app, "dev", tagReal)
			v.wantDrawn(t, app)
		}
	})
}

// T-171: 新しい版に同期して配布し、アプリの版を上げ、元に戻す。
func TestT171_UpgradeAndDowngrade(t *testing.T) {
	gh := newGitHub(t)
	repo := filepath.Join(t.TempDir(), "repo")
	moduletest.CopyRepo(t, repo)
	moduletest.Git(t, repo, "tag", "v0.1.0")
	env := moduletest.Env(t, repo)
	useEnv(t, env)
	prepareApps(t, repo, env)

	// 確認用アプリの写し。replace を除き、タグを指定して取り込む。
	apps := map[string]string{}
	for _, app := range flowApps {
		dir := filepath.Join(t.TempDir(), app)
		if err := os.CopyFS(dir, os.DirFS(filepath.Join(repo, "tests", "apps", app))); err != nil {
			t.Fatal(err)
		}
		moduletest.Git(t, dir, "init", "-q", "-b", "main")
		moduletest.DropReplace(t, dir)
		get(t, dir, env, "v0.1.0")
		moduletest.Git(t, dir, "add", "-A", "-f")
		moduletest.Git(t, dir, "commit", "-q", "-m", "app")
		apps[app] = dir
	}
	oldLicenses := readFile(t, filepath.Join(repo, licensesFile))
	first := map[string]updateValues{}

	// wantFirst は、もう一度ビルドした結果が、手順 1 と一致することを確かめる。
	wantFirst := func(t *testing.T) {
		t.Helper()
		for _, app := range flowApps {
			got := runUpdate(t, app, apps[app], env).withoutIDs()
			if want := first[app].withoutIDs(); !reflect.DeepEqual(got, want) {
				t.Errorf("%s: 結果が手順 1 と違う\n実際の値: %s\n手順 1: %s", app, got.brief(), want.brief())
			}
		}
	}

	step(t, "手順1 v0.1.0 のアプリ", func(t *testing.T) {
		for _, app := range flowApps {
			v := runUpdate(t, app, apps[app], env)
			v.wantVersions(t, app, "v0.1.0", tagReal)
			v.wantTT(t, app, "inline-code")
			v.wantDrawn(t, app)
			v.wantLicenses(t, app, oldLicenses)
			first[app] = v
		}
	})
	step(t, "手順2 設定の足りない版の同期", func(t *testing.T) {
		runSync(t, gh, repo, "-tag", tagWithoutGHV).wantMissingGitHubView(t, "既存の生成ライブラリは変更していません。")
	})
	step(t, "手順3 失敗の後のリポジトリ", func(t *testing.T) {
		if got := changed(t, repo); got != "" {
			t.Errorf("失敗した同期で、ファイルが変わった:\n%s", got)
		}
		moduletest.Go(t, repo, env, "build", "./...")
		if got := upstreamTag(t, repo); got != tagReal {
			t.Errorf("同期元のタグ = %s、期待する値 = %s", got, tagReal)
		}
	})
	step(t, "手順4 新しい版の同期", func(t *testing.T) {
		runSync(t, gh, repo, "-tag", tagWithoutTT).wantSuccess(t, tagWithoutTT)
	})
	step(t, "手順5 変わったファイル", func(t *testing.T) {
		tidy(t, repo, env)
		library := false
		for _, line := range lines(changed(t, repo)) {
			if len(line) < 4 {
				t.Fatalf("git status に何も表示されない: %q", line)
			}
			path := line[3:]
			library = library || strings.HasPrefix(path, "markview/")
			if !strings.HasPrefix(path, "markview/") && path != licensesFile {
				t.Errorf("生成物のほかに変わったファイルがある: %s", line)
			}
		}
		if !library {
			t.Error("markview/ が変わっていない")
		}
		if got := upstreamTag(t, repo); got != tagWithoutTT {
			t.Errorf("同期元のタグ = %s、期待する値 = %s", got, tagWithoutTT)
		}
	})
	step(t, "手順6 配布した後、版を変えないアプリ", func(t *testing.T) {
		moduletest.Git(t, repo, "add", "-A")
		moduletest.Git(t, repo, "commit", "-q", "-m", "sync")
		moduletest.Git(t, repo, "tag", "v0.2.0-rc.1")
		wantFirst(t)
	})
	step(t, "手順7 版を上げたアプリ", func(t *testing.T) {
		newLicenses := readFile(t, filepath.Join(repo, licensesFile))
		for _, app := range flowApps {
			get(t, apps[app], env, "v0.2.0-rc.1")
			wantSameCode(t, apps[app])
			v := runUpdate(t, app, apps[app], env)
			v.wantVersions(t, app, "v0.2.0-rc.1", tagWithoutTT)
			v.wantTT(t, app, "plain")
			v.wantDrawn(t, app)
			v.wantLicenses(t, app, newLicenses)
			if f := first[app]; !maps.Equal(v.Diagrams, f.Diagrams) || v.Math != f.Math {
				t.Errorf("%s: 図と数式の数 = %v、%d、手順 1 = %v、%d", app, v.Diagrams, v.Math, f.Diagrams, f.Math)
			}
		}
	})
	step(t, "手順8 版を元に戻したアプリ", func(t *testing.T) {
		for _, app := range flowApps {
			get(t, apps[app], env, "v0.1.0")
			wantSameCode(t, apps[app])
		}
		wantFirst(t) // Third-party licenses の全文も含む
	})
}

// step は、1つの手順を行う。失敗したら、流れの残りを行わない（Q-106）。
func step(t *testing.T, name string, run func(t *testing.T)) {
	t.Helper()
	if !t.Run(name, run) {
		t.Fatalf("%s で失敗したので、残りの手順を行わない", name)
	}
}

// useEnv は、このプロセスで動かす同期にも、インターネットに接続しない環境変数を使わせる。
func useEnv(t *testing.T, env []string) {
	t.Helper()
	for _, kv := range env {
		// Windows の「=C:」で始まる値は、フォルダーの記録なので除く。
		if k, v, ok := strings.Cut(kv, "="); ok && k != "" && os.Getenv(k) != v {
			t.Setenv(k, v)
		}
	}
}

// newGitHub は、本物のソースと、それを変えた2つのソースを、代わりの GitHub に用意する。
func newGitHub(t *testing.T) *githubtest.Server {
	t.Helper()
	dir := upstream.Dir(t)
	if got := filepath.Base(dir); got != tagReal {
		t.Fatalf("取得した同期元の版 = %s、このテストの版 = %s（版を変えたら、仮のタグと一緒に読み替える）", got, tagReal)
	}
	files := map[string][]byte{}
	err := fs.WalkDir(os.DirFS(dir), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		files[name], err = os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	// 文字の配置を許す一覧にも tt がある。サニタイズの部品は、属性を許した要素も残すので、両方から除く。
	withoutTT := edit(t, files, "internal/renderer/sanitize.go", `"samp", "tt", "var"`, `"samp", "var"`, 2)
	withoutGHV := edit(t, files, "internal/config/config.go", "\tGitHubView bool `json:\"gitHubView\"` // 既定 false\n", "", 1)
	withoutGHV = edit(t, withoutGHV, "frontend/js/state.js", "\n  gitHubView: false,", "\n ", 1)

	gh := githubtest.New(t)
	gh.Publish(tagReal, files)
	gh.Publish(tagWithoutTT, withoutTT)
	gh.Publish(tagWithoutGHV, withoutGHV)
	gh.Handle(githubtest.ReleaseURL(tagMissing), githubtest.StatusHandler(http.StatusNotFound, nil))
	return gh
}

// edit は、1つのファイルを置き換えた写しを返す。見つかった数が count と違えば失敗にする。
func edit(t *testing.T, files map[string][]byte, name, old, text string, count int) map[string][]byte {
	t.Helper()
	if n := bytes.Count(files[name], []byte(old)); n != count {
		t.Fatalf("同期元の %s の %q = %dか所、期待する値 = %dか所", name, old, n, count)
	}
	out := maps.Clone(files)
	out[name] = bytes.ReplaceAll(files[name], []byte(old), []byte(text))
	return out
}

// syncResult は、同期の終了コードと表示。
type syncResult struct {
	code           int
	stdout, stderr string
}

// runSync は、本物の取り込みの一覧とひな形で、代わりの GitHub から同期する。
func runSync(t *testing.T, gh *githubtest.Server, repo string, args ...string) syncResult {
	t.Helper()
	gh.Reset()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()
	var stdout, stderr bytes.Buffer
	code := sync.Main(ctx, sync.Config{
		Args: args, Dir: repo, DialContext: gh.DialContext, RootCAs: gh.RootCAs,
		Plan: sync.DefaultPlan(), Templates: sync.DefaultTemplates(), Stdout: &stdout, Stderr: &stderr,
	})
	return syncResult{code, stdout.String(), stderr.String()}
}

func (r syncResult) wantCode(t *testing.T, want int) {
	t.Helper()
	if r.code != want {
		t.Fatalf("終了コード = %d、期待する値 = %d\n標準出力:\n%s\n標準エラー出力:\n%s", r.code, want, r.stdout, r.stderr)
	}
}

// wantLast は、失敗の案内の最後の行を確かめる。
func (r syncResult) wantLast(t *testing.T, want string) {
	t.Helper()
	if l := lines(r.stderr); l[len(l)-1] != want {
		t.Errorf("最後の行 = %q、期待する値 = %q", l[len(l)-1], want)
	}
}

// wantMissingGitHubView は、足りない設定として GitHub view だけが表示されることを確かめる。
func (r syncResult) wantMissingGitHubView(t *testing.T, last string) {
	t.Helper()
	r.wantCode(t, sync.ExitFailed)
	wantLines(t, r.stderr,
		"  指定されたタグ: "+tagWithoutGHV,
		"  失敗した処理: 設定の対応状況の確認",
		"  エラーの詳細: 次の表示設定に対応していません",
		"  対処方法: 4項目すべてに対応するリリースのタグを指定してください。")
	var items []string
	for _, line := range lines(r.stderr) {
		if item, ok := strings.CutPrefix(line, "    - "); ok {
			items = append(items, item)
		}
	}
	if !slices.Equal(items, []string{"GitHub view"}) {
		t.Errorf("足りない設定 = %q、期待する値 = GitHub view だけ", items)
	}
	r.wantLast(t, last)
}

// wantSuccess は、成功の表示と、続けて行うことの案内を確かめる。
func (r syncResult) wantSuccess(t *testing.T, tag string) {
	t.Helper()
	r.wantCode(t, sync.ExitOK)
	wantLines(t, r.stdout,
		"同期に成功しました。",
		"  同期元のタグ: "+tag,
		"続けて、次のことを行ってください。",
		"  - task tidy を実行し、tests/ と確認用アプリの依存関係を更新する",
		"  - README.md に記載した同期元のバージョンを "+tag+" に更新する")
}

// prepareApps は、確認用アプリに埋め込む文書とアイコンを用意する（task testdocs と同じ）。
func prepareApps(t *testing.T, repo string, env []string) {
	t.Helper()
	moduletest.Go(t, repo, env, "run", "./scripts/copyicons")
	moduletest.Go(t, repo, env, "run", "./scripts/testdocs")
}

// tidy は、task tidy と同じコマンドを実行する。
func tidy(t *testing.T, repo string, env []string) {
	t.Helper()
	prepareApps(t, repo, env)
	for _, dir := range []string{"tests", "tests/apps/wailsv3", "tests/apps/wailsv2"} {
		moduletest.Go(t, filepath.Join(repo, filepath.FromSlash(dir)), env, "mod", "tidy")
	}
}

// get は、アプリで、版を指定して生成ライブラリを取り込む。
func get(t *testing.T, dir string, env []string, version string) {
	t.Helper()
	moduletest.Go(t, dir, env, "get", "github.com/kznagamori/MarkViewKit/markview@"+version)
}

// wantSameCode は、取り込む版のほかに、アプリのファイルを変えていないことを確かめる。
func wantSameCode(t *testing.T, dir string) {
	t.Helper()
	for _, name := range lines(moduletest.Git(t, dir, "diff", "--name-only")) {
		if name != "" && name != "go.mod" && name != "go.sum" {
			t.Errorf("アプリのファイルが変わった: %s", name)
		}
	}
}

// updateValues は、更新の組が書く値（checks/update.js）。
type updateValues struct {
	About    shared.About   `json:"about"`
	TT       string         `json:"tt"` // inline-code、plain、unknown
	Diagrams map[string]int `json:"diagrams"`
	Math     int            `json:"math"`
	Rows     []updateRow    `json:"rows"`
}

type updateRow struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	Body string `json:"body"`
}

// runUpdate は、dir の確認用アプリをビルドし、更新の組を実行して、画面から読んだ値を返す。
func runUpdate(t *testing.T, app, dir string, env []string) updateValues {
	t.Helper()
	r := runApp(t, appRun{Path: buildApp(t, app, dir, "dev", env), Group: "update"})
	if r.ExitCode != 0 || !r.Finished || r.Error != "" || len(r.Extra) == 0 {
		t.Fatalf("%s: 更新の組が値を書けない: 終了コード %d、%s\n%s", app, r.ExitCode, r.Error, r.Results)
	}
	var v updateValues
	if err := json.Unmarshal(r.Extra, &v); err != nil {
		t.Fatalf("%s: 更新の組の値を読めない: %v\n%s", app, err, r.Extra)
	}
	return v
}

func (v updateValues) wantVersions(t *testing.T, app, version, tag string) {
	t.Helper()
	if v.About.Version != version || v.About.UpstreamVersion != tag {
		t.Errorf("%s: バージョン = %q、go_MarkView バージョン = %q、期待する値 = %q、%q",
			app, v.About.Version, v.About.UpstreamVersion, version, tag)
	}
	if v.About.Author != "kznagamori" || v.About.RepositoryURL != "https://github.com/kznagamori/MarkViewKit" || v.About.License != "MIT License" {
		t.Errorf("%s: 著者、リポジトリ URL、ライセンス = %q、%q、%q", app, v.About.Author, v.About.RepositoryURL, v.About.License)
	}
}

func (v updateValues) wantTT(t *testing.T, app, want string) {
	t.Helper()
	if v.TT != want {
		t.Errorf("%s: <tt> の文字の書式 = %s、期待する値 = %s", app, v.TT, want)
	}
}

// wantDrawn は、図と数式が1つ以上表示され、行が完了1行だけであることを確かめる。
func (v updateValues) wantDrawn(t *testing.T, app string) {
	t.Helper()
	if v.Diagrams["mermaid"] < 1 || v.Math < 1 {
		t.Errorf("%s: 図と数式の数 = %v、%d、期待する値 = どちらも1つ以上", app, v.Diagrams, v.Math)
	}
	if len(v.Rows) != 1 || v.Rows[0].Kind != "完了" || len(v.Rows[0].ID) != 4 {
		t.Errorf("%s: 通知の行 = %+v、期待する値 = 完了1行だけ", app, v.Rows)
	}
}

func (v updateValues) wantLicenses(t *testing.T, app, want string) {
	t.Helper()
	if v.About.ThirdPartyLicenses != want {
		t.Errorf("%s: Third-party licenses（%d バイト）が、その版の %s（%d バイト）と違う",
			app, len(v.About.ThirdPartyLicenses), licensesFile, len(want))
	}
}

// withoutIDs は、描画のたびに変わる識別子を除いた値を返す。
func (v updateValues) withoutIDs() updateValues {
	v.Rows = slices.Clone(v.Rows)
	for i := range v.Rows {
		v.Rows[i].ID = ""
	}
	return v
}

// brief は、失敗したときの表示のために、ライセンスの全文を長さに変えた JSON を返す。
func (v updateValues) brief() string {
	full := v.About.ThirdPartyLicenses
	v.About.ThirdPartyLicenses = ""
	data, err := json.Marshal(v)
	if err != nil {
		return err.Error()
	}
	return fmt.Sprintf("%s（ライセンスの全文は %d バイト）", data, len(full))
}
