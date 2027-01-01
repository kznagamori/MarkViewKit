//go:build realsync

package apptest

import (
	"bytes"
	"encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/kznagamori/MarkViewKit/internal/moduletest"
	"github.com/kznagamori/MarkViewKit/tests/internal/upstream"
)

// 同期で作る、第三者のライセンスのファイル。
const licensesFile = "THIRD-PARTY-LICENSES.txt"

// T-149: 本物の GitHub から同期すると、場所と始めの状態が違う2つの写しのどちらでも、
// コミット済みの内容と一致する。通信の失敗も不合格とする（スキップしない）。
func TestT149_SyncTwiceMatchesCommitted(t *testing.T) {
	source := upstream.Dir(t) // バージョンを比べる、同期元のソース
	base := t.TempDir()
	// 接続先は変えず、開発者の Go のモジュールのキャッシュも使わない。
	env := append(os.Environ(), "GOWORK=off", "GOMODCACHE="+filepath.Join(t.TempDir(), "mod"))
	t.Cleanup(func() {
		cmd := exec.Command("go", "clean", "-modcache")
		cmd.Dir, cmd.Env = base, env
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("一時の GOMODCACHE を消せない: %v\n%s", err, out)
		}
	})
	// go コマンドが書き換えても元のソースが変わらないように、go.mod と go.sum だけを写して調べる。
	want := upstreamModule(t, source, filepath.Join(base, "upstream"), env)

	for _, c := range []struct {
		name, dir string
		remove    bool // 生成物を消してから同期する
	}{
		{"今の生成物に上書きする", "a", false},
		{"生成物を消してから作る", "a-folder-with-a-much-longer-name/markviewkit", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			repo := filepath.Join(base, filepath.FromSlash(c.dir))
			moduletest.CopyRepo(t, repo)
			tag := upstreamTag(t, repo)
			if got := filepath.Base(source); got != tag {
				t.Fatalf("取得した同期元の版 = %s、コミット済みの生成ライブラリの版 = %s（task upstream を実行し直す）", got, tag)
			}
			if c.remove {
				removeGenerated(t, repo)
				// 対照: 同じ調べ方で、違いが見つかる。
				if changed(t, repo) == "" {
					t.Fatal("生成物を消しても、git status に何も表示されない")
				}
			}

			stdout, stderr, code := runGo(t, repo, env, "run", "./cmd/mvksync", "-tag", tag)
			if code != 0 {
				t.Fatalf("終了コード = %d、期待する値 = 0\n標準出力:\n%s\n標準エラー出力:\n%s", code, stdout, stderr)
			}
			wantLines(t, stdout, "同期に成功しました。", "  同期元のタグ: "+tag)

			if got := changed(t, repo); got != "" {
				t.Errorf("コミット済みの内容と違う:\n%s", got)
			}
			wantAbsent(t, repo, ".mvksync")
			moduletest.Go(t, repo, env, "build", "./...")

			wantListed(t, readFile(t, filepath.Join(repo, licensesFile)),
				"go_MarkView", "Mermaid", "KaTeX", "PlantUML", "WaveDrom", "JSON5", "github-markdown-css", "Octicons")

			got := readModule(t, repo, env)
			if got.Go != want.Go || got.Toolchain != want.Toolchain {
				t.Errorf("go.mod の go と toolchain = %q、%q、同期元 = %q、%q", got.Go, got.Toolchain, want.Go, want.Toolchain)
			}
			used := usedModules(t, repo, env)
			for _, path := range used {
				if got.Versions[path] == "" || got.Versions[path] != want.Versions[path] {
					t.Errorf("%s の版 = %q、同期元 = %q", path, got.Versions[path], want.Versions[path])
				}
			}
			t.Logf("版を比べたモジュール: %d件", len(used))
		})
	}
}

// module は、go.mod の行と、go list -m all の結果。
type module struct {
	Go, Toolchain string
	Versions      map[string]string
}

func readModule(t *testing.T, dir string, env []string) module {
	t.Helper()
	var m module
	if err := json.Unmarshal([]byte(moduletest.Go(t, dir, env, "mod", "edit", "-json")), &m); err != nil {
		t.Fatalf("go.mod を読めない: %v", err)
	}
	if m.Go == "" || m.Toolchain == "" {
		t.Fatalf("%s の go.mod に、go か toolchain の行がない: %q、%q", dir, m.Go, m.Toolchain)
	}
	m.Versions = map[string]string{}
	for _, line := range lines(moduletest.Go(t, dir, env, "list", "-m", "-f", "{{.Path}} {{.Version}}", "all")) {
		if path, version, ok := strings.Cut(line, " "); ok {
			m.Versions[path] = version
		}
	}
	return m
}

// upstreamModule は、同期元の go.mod と go.sum を dir に写して読む。
func upstreamModule(t *testing.T, source, dir string, env []string) module {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"go.mod", "go.sum"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(readFile(t, filepath.Join(source, name))), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return readModule(t, dir, env)
}

// usedModules は、3つの OS のどれかで、生成ライブラリのビルドに使うモジュールを返す。
func usedModules(t *testing.T, repo string, env []string) []string {
	t.Helper()
	const self = "github.com/kznagamori/MarkViewKit"
	seen := map[string]bool{}
	var used []string
	for _, target := range []string{"windows/amd64", "darwin/arm64", "linux/amd64"} {
		goos, goarch, _ := strings.Cut(target, "/")
		e := append(append([]string{}, env...), "GOOS="+goos, "GOARCH="+goarch, "CGO_ENABLED=0")
		for _, path := range lines(moduletest.Go(t, repo, e, "list", "-deps", "-f", "{{with .Module}}{{.Path}}{{end}}", "./markview")) {
			if path != "" && path != self && !seen[path] {
				seen[path] = true
				used = append(used, path)
			}
		}
	}
	if !seen["github.com/yuin/goldmark"] {
		t.Fatalf("生成ライブラリが使うモジュールに goldmark がない: %v", used)
	}
	return used
}

// runGo は、go を実行し、出力と終了コードを返す。
func runGo(t *testing.T, dir string, env []string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	cmd := exec.Command("go", args...)
	cmd.Dir, cmd.Env = dir, env
	var o, e bytes.Buffer
	cmd.Stdout, cmd.Stderr = &o, &e
	err := cmd.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatalf("go %s を実行できない: %v", strings.Join(args, " "), err)
	}
	return o.String(), e.String(), cmd.ProcessState.ExitCode()
}

// upstreamTag は、markview/upstream_gen.go の定数 upstreamVersion を読む（D-17）。
func upstreamTag(t *testing.T, repo string) string {
	t.Helper()
	name := filepath.Join(repo, "markview", "upstream_gen.go")
	f, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
	if err != nil {
		t.Fatalf("生成ライブラリの同期元のタグを読めない: %v", err)
	}
	for _, decl := range f.Decls {
		g, ok := decl.(*ast.GenDecl)
		if !ok || g.Tok != token.CONST {
			continue
		}
		for _, spec := range g.Specs {
			v := spec.(*ast.ValueSpec)
			for i, id := range v.Names {
				if id.Name != "upstreamVersion" || i >= len(v.Values) {
					continue
				}
				if lit, ok := v.Values[i].(*ast.BasicLit); ok && lit.Kind == token.STRING {
					if tag, err := strconv.Unquote(lit.Value); err == nil && tag != "" {
						return tag
					}
				}
			}
		}
	}
	t.Fatalf("%s に、定数 upstreamVersion の値がない", name)
	return ""
}

// removeGenerated は、コミット済みの生成物を消す。
func removeGenerated(t *testing.T, repo string) {
	t.Helper()
	for _, name := range []string{"markview", licensesFile} {
		p := filepath.Join(repo, name)
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("コミット済みの生成物がない: %v", err)
		}
		if err := os.RemoveAll(p); err != nil {
			t.Fatal(err)
		}
	}
}

// changed は、git status --porcelain の結果を返す。paths を書くと、その中だけを調べる。
func changed(t *testing.T, repo string, paths ...string) string {
	t.Helper()
	args := []string{"-c", "core.quotepath=off", "status", "--porcelain", "--untracked-files=all", "--"}
	return strings.TrimRight(moduletest.Git(t, repo, append(args, paths...)...), "\r\n")
}

// wantAbsent は、ファイルもフォルダーもないことを確かめる。
func wantAbsent(t *testing.T, repo string, names ...string) {
	t.Helper()
	for _, name := range names {
		if _, err := os.Lstat(filepath.Join(repo, name)); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s が残っている（%v）", name, err)
		}
	}
}

// wantListed は、ライセンスのファイルの一覧（Summary）と全文の両方に、名称があることを確かめる（D-39）。
func wantListed(t *testing.T, text string, names ...string) {
	t.Helper()
	summary, full, ok := strings.Cut(text, "\nLicense texts\n")
	if !ok {
		t.Fatal("ライセンスのファイルに、License texts の見出しがない")
	}
	rule := strings.Repeat("-", 80)
	for _, name := range names {
		if !strings.Contains(summary, "\n"+name+"  ") {
			t.Errorf("ライセンスの一覧に %s がない", name)
		}
		if !strings.Contains(full, "\n"+rule+"\n"+name+"\nVersion: ") {
			t.Errorf("ライセンスの全文に %s がない", name)
		}
	}
}

func readFile(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// lines は、末尾の改行を除いて、行に分ける。
func lines(text string) []string {
	return strings.Split(strings.TrimRight(strings.ReplaceAll(text, "\r\n", "\n"), "\n"), "\n")
}

// wantLines は、どの行も、字下げも含めてそのまま表示されていることを確かめる。
func wantLines(t *testing.T, text string, want ...string) {
	t.Helper()
	got := map[string]bool{}
	for _, line := range lines(text) {
		got[line] = true
	}
	for _, line := range want {
		if !got[line] {
			t.Errorf("表示されていない行: %q", line)
		}
	}
	if t.Failed() {
		t.Fatalf("実際の表示:\n%s", text)
	}
}
