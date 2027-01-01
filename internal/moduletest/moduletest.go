// Package moduletest は、コミット済みの内容にタグを付けた仮のモジュールを作り、
// インターネットに接続せずに go get するための準備を、テストで共有する（D-06、T-147）。
// 生成ライブラリと mvksync からは使わない。
package moduletest

import (
	"archive/tar"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kznagamori/MarkViewKit/internal/testenv"
)

// modulePath は、MarkViewKit のモジュールのパス。
const modulePath = "github.com/kznagamori/MarkViewKit"

// Git は、利用者の設定を読まずに、dir で git を実行し、標準出力を返す。
func Git(t testing.TB, dir string, args ...string) string {
	t.Helper()
	return string(git(t, dir, args...))
}

// CopyRepo は、リポジトリのコミット済みの内容（HEAD）を dir に写し、
// 新しい Git のリポジトリの1つのコミットにする。ブランチは main とする。
func CopyRepo(t testing.TB, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	n := 0
	tr := tar.NewReader(bytes.NewReader(git(t, testenv.Root(t), "archive", "--format=tar", "HEAD")))
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("git archive の結果を読めない: %v", err)
		}
		if h.Typeflag == tar.TypeXGlobalHeader {
			continue
		}
		name := filepath.FromSlash(strings.TrimSuffix(h.Name, "/"))
		if !filepath.IsLocal(name) {
			t.Fatalf("git archive の結果に、外を指すパスがある: %q", h.Name)
		}
		path := filepath.Join(dir, name)
		switch h.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(path, 0o755); err != nil {
				t.Fatal(err)
			}
		case tar.TypeReg:
			data, err := io.ReadAll(tr)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, data, h.FileInfo().Mode().Perm()|0o600); err != nil {
				t.Fatal(err)
			}
			n++
		default:
			t.Fatalf("写せない種類のファイル: %q（%c）", h.Name, h.Typeflag)
		}
	}
	if n == 0 {
		t.Fatal("コミット済みのファイルが1つもない")
	}
	Git(t, dir, "init", "-q", "-b", "main")
	// .gitignore に当たる名前でも、コミット済みのファイルは残らず加える。
	Git(t, dir, "add", "-A", "-f")
	Git(t, dir, "commit", "-q", "-m", "test")
}

// Env は、MarkViewKit を repo（手元の Git のリポジトリ）から取得する、go コマンドの環境変数を返す。
//
// ほかのパッケージは、開発者のモジュールのキャッシュを読み取り用の配布元として使い、
// インターネットには接続しない。GOMODCACHE は一時フォルダーにし、テストの終わりに消す。
func Env(t testing.TB, repo string) []string {
	t.Helper()
	abs, err := filepath.Abs(repo)
	if err != nil {
		t.Fatal(err)
	}
	// 開発者が go env -w で変えた場所も含めて、今の場所を調べる。
	var cur struct{ GOMODCACHE, GOCACHE string }
	out := Go(t, testenv.Root(t), os.Environ(), "env", "-json", "GOMODCACHE", "GOCACHE")
	if err := json.Unmarshal([]byte(out), &cur); err != nil {
		t.Fatalf("go env の結果を読めない: %v\n%s", err, out)
	}
	if cur.GOMODCACHE == "" || cur.GOCACHE == "" {
		t.Fatalf("go のキャッシュの場所が分からない: %s", out)
	}

	env := append(gitEnv(t, "[url \""+fileURL(abs)+"\"]\n\tinsteadOf = https://"+modulePath+"\n"),
		"GOENV=off", // go env -w の値を使わない
		"GOMODCACHE="+t.TempDir(),
		"GOCACHE="+cur.GOCACHE,
		"GOPROXY="+fileURL(filepath.Join(cur.GOMODCACHE, "cache", "download")),
		"GONOPROXY="+modulePath,
		"GOPRIVATE=", "GONOSUMDB=", "GOINSECURE=", "GOVCS=",
		"GOSUMDB=off",
		"GOTOOLCHAIN=local",
		"GOWORK=off",
		"GOFLAGS=",
	)
	// 中のファイルは読み取り専用なので、一時フォルダーの削除より前に go で消す。
	t.Cleanup(func() {
		cmd := exec.Command("go", "clean", "-modcache")
		cmd.Dir, cmd.Env = testenv.Root(t), env
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("一時の GOMODCACHE を消せない: %v\n%s", err, out)
		}
	})
	return env
}

// Go は、dir で go コマンドを実行し、標準出力を返す。
func Go(t testing.TB, dir string, env []string, args ...string) string {
	t.Helper()
	cmd := exec.Command("go", args...)
	cmd.Dir, cmd.Env = dir, env
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("go %s（%s）: %v\n%s%s", strings.Join(args, " "), dir, err, stdout.Bytes(), stderr.Bytes())
	}
	return stdout.String()
}

// DropReplace は、moduleDir の go.mod から MarkViewKit の replace を除く。
// replace がないと読めない仮の版が残らないように、require も除く。この後に go get で加える。
func DropReplace(t testing.TB, moduleDir string) {
	t.Helper()
	env := append(os.Environ(), "GOWORK=off", "GOFLAGS=", "GOTOOLCHAIN=local")
	has := func() bool {
		var mod struct {
			Replace []struct{ Old struct{ Path string } }
		}
		out := Go(t, moduleDir, env, "mod", "edit", "-json")
		if err := json.Unmarshal([]byte(out), &mod); err != nil {
			t.Fatalf("go.mod を読めない: %v", err)
		}
		for _, r := range mod.Replace {
			if r.Old.Path == modulePath {
				return true
			}
		}
		return false
	}
	if !has() {
		t.Fatalf("%s の go.mod に、MarkViewKit の replace がない", moduleDir)
	}
	Go(t, moduleDir, env, "mod", "edit", "-dropreplace="+modulePath, "-droprequire="+modulePath)
	if has() {
		t.Fatalf("%s の go.mod から、MarkViewKit の replace を除けない", moduleDir)
	}
}

func git(t testing.TB, dir string, args ...string) []byte {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(gitEnv(t, ""),
		"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com", "GIT_AUTHOR_DATE=2027-01-01T00:00:00Z",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com", "GIT_COMMITTER_DATE=2027-01-01T00:00:00Z",
	)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("git %s（%s）: %v\n%s", strings.Join(args, " "), dir, err, stderr.Bytes())
	}
	return stdout.Bytes()
}

// gitEnv は、今の環境変数から Git のものを除き、テスト用の設定だけを読ませる。
func gitEnv(t testing.TB, extra string) []string {
	t.Helper()
	config := filepath.Join(t.TempDir(), "gitconfig")
	text := "[safe]\n\tdirectory = *\n[core]\n\tlongpaths = true\n[protocol \"file\"]\n\tallow = always\n" + extra
	if err := os.WriteFile(config, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(strings.ToUpper(kv), "GIT_") {
			env = append(env, kv)
		}
	}
	return append(env, "GIT_CONFIG_GLOBAL="+config, "GIT_CONFIG_NOSYSTEM=1", "GIT_TERMINAL_PROMPT=0")
}

// fileURL は、絶対パスを file:// の URL にする。
func fileURL(path string) string {
	p := filepath.ToSlash(path)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p // Windows のドライブ名
	}
	return (&url.URL{Scheme: "file", Path: p}).String()
}
