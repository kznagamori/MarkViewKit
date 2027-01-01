//go:build realsync

package apptest

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kznagamori/MarkViewKit/internal/githubtest"
	"github.com/kznagamori/MarkViewKit/internal/moduletest"
	"github.com/kznagamori/MarkViewKit/internal/testenv"
	"github.com/kznagamori/MarkViewKit/tests/internal/upstream"
)

// T-150 で、変更したソースに付ける仮のタグ。本物のリリースとは関係がない。
// 生成元の版を変えたら、tagReal と一緒に読み替える。
const tagChanged = "v1.3.0-rc.1"

// sourceChanges は、T-150 の表の変更。見つかった数が count と違えば失敗にする。
// 変えた後の値は、tests/apps/shared/web/checks/compare.js の T-150 と同じにする。
var sourceChanges = []struct {
	file, old, text string
	count           int
}{
	// 文字の配置を許す一覧にも tt がある。サニタイズの部品は、属性を許した要素も残すので、両方から除く。
	{"internal/renderer/sanitize.go", `"samp", "tt", "var"`, `"samp", "var"`, 2},
	// 段落だけの色の指定は元にないので、段落の規則の直前に加える。
	{"frontend/css/markdown.css", "\n.markdown-body p,\n.markdown-body blockquote,\n", "\n.markdown-body p {\n  color: #8250df;\n}\n\n.markdown-body p,\n.markdown-body blockquote,\n", 1},
	{"frontend/js/strings.js", `pumlInclude: "Include directives are not supported.",`, `pumlInclude: "Changed: include directives are rejected.",`, 1},
}

// TestT150_ChangedSourceAppears は、同期元の描画処理を変えると、同じ違いが表示に現れることを確かめる。
//
// 変更したソースを代わりの GitHub からリポジトリの写しに同期し、その写しの中で
// tests/browser の TestT150_InSyncedCopy を実行する。
func TestT150_ChangedSourceAppears(t *testing.T) {
	source := upstream.Dir(t)
	if got := filepath.Base(source); got != tagReal {
		t.Fatalf("取得した同期元の版 = %s、このテストの版 = %s（版を変えたら、仮のタグと一緒に読み替える）", got, tagReal)
	}
	files := map[string][]byte{}
	err := fs.WalkDir(os.DirFS(source), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		files[name], err = os.ReadFile(filepath.Join(source, filepath.FromSlash(name)))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range sourceChanges {
		files = edit(t, files, c.file, c.old, c.text, c.count)
	}
	changedSource := filepath.Join(t.TempDir(), "changed")
	for name, data := range files {
		path := filepath.Join(changedSource, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// 同期元の画面は、開発者のモジュールのキャッシュでビルドするので、環境変数を変える前に起動する。
	changedURL, originalURL := upstream.Start(t, changedSource), upstream.Start(t, source)

	repo := filepath.Join(t.TempDir(), "repo")
	moduletest.CopyRepo(t, repo)
	env := moduletest.Env(t, repo)
	useEnv(t, env)
	gh := githubtest.New(t)
	gh.Publish(tagChanged, files)
	runSync(t, gh, repo, "-tag", tagChanged).wantSuccess(t, tagChanged)

	prepareApps(t, repo, env)
	moduletest.Go(t, filepath.Join(repo, "tests"), env, "mod", "tidy")
	cmd := exec.Command("go", "-C", "tests", "test", "-tags", "realsync", "-count=1", "-timeout", "30m", "-v", "-run", "^TestT150_InSyncedCopy$", "./browser")
	cmd.Dir = repo
	cmd.Env = append(env, "MVK_T150_CHANGED_URL="+changedURL, "MVK_T150_ORIGINAL_URL="+originalURL)
	out, err := cmd.CombinedOutput()
	keepResults(t, repo)
	if err != nil {
		t.Fatalf("同期したリポジトリの写しでの確認: %v\n%s", err, out)
	}
	// 実行されなかったテストや、スキップされたテストを、合格とみなさない。
	if !bytes.Contains(out, []byte("\n--- PASS: TestT150_InSyncedCopy ")) || bytes.Contains(out, []byte("--- SKIP: ")) {
		t.Fatalf("同期したリポジトリの写しで、確認が行われていない:\n%s", out)
	}
}

// keepResults は、写しの tests/results/ の T-150 の結果（違いと画面の画像）を、元のリポジトリに写す。
func keepResults(t *testing.T, repo string) {
	t.Helper()
	from, to := filepath.Join(repo, "tests", "results"), filepath.Join(testenv.Root(t), "tests", "results")
	list, err := filepath.Glob(filepath.Join(from, "T-150_*"))
	if err == nil {
		err = os.MkdirAll(to, 0o755)
	}
	for _, path := range list {
		// 元の同期元とは違うのが正しいので、その比較の結果は残さない。
		if err != nil || strings.HasPrefix(filepath.Base(path), "T-150_元の同期元") {
			continue
		}
		var data []byte
		if data, err = os.ReadFile(path); err == nil {
			err = os.WriteFile(filepath.Join(to, filepath.Base(path)), data, 0o644)
		}
	}
	if err != nil {
		t.Errorf("結果を写せない: %v", err)
	}
}
