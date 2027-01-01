//go:build apps || perf || realsync

// Package apptest は、Wails v3・v2 の確認用アプリと、本物の版の同期のテスト。
// 時間がかかり、画面や取得したソースを必要とするため、ビルドの条件で分ける（D-06）。
//
//	apps      受け入れ条件、取り込み、比較、E2E の組（task test:apps）
//	perf      描画時間（task test:perf）
//	realsync  本物の版の同期と、更新の組（task test:sync）
package apptest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kznagamori/MarkViewKit/internal/testenv"
	"github.com/kznagamori/MarkViewKit/tests/apps/shared"
)

// appPath は、moduleDir でビルドした実行ファイル（macOS の Wails v2 ではアプリのフォルダー）の場所を返す。
func appPath(t *testing.T, app, moduleDir string) string {
	t.Helper()
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	switch app {
	case "wailsv3":
		return filepath.Join(moduleDir, "bin", "markviewkit-app-v3"+ext)
	case "wailsv2":
		if runtime.GOOS == "darwin" {
			ext = ".app"
		}
		return filepath.Join(moduleDir, "build", "bin", "markviewkit-app-v2"+ext)
	}
	t.Fatalf("知らないアプリ: %q", app)
	return ""
}

// builtApp は、task app:v3 と app:v2 でビルドした実行ファイルを返す。
func builtApp(t *testing.T, app string) string {
	t.Helper()
	path := appPath(t, app, filepath.Join(testenv.Root(t), "tests", "apps", app))
	if _, err := os.Stat(path); err != nil {
		testenv.Missing(t, "確認用アプリがない（task app:%s を実行する）: %v", strings.TrimPrefix(app, "wails"), err)
	}
	return path
}

// buildApp は、moduleDir にある確認用アプリの写しをビルドし、実行ファイルを返す。
// env は go コマンドの環境変数の全体（nil なら今の環境変数）。
func buildApp(t *testing.T, app, moduleDir, version string, env []string) string {
	t.Helper()
	path := appPath(t, app, moduleDir)
	// 前のビルドの結果を、今回のものと取り違えないように消す。
	if err := os.RemoveAll(path); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "run", "./scripts/buildapp", "-app", app, "-dir", moduleDir, "-version", version)
	cmd.Dir, cmd.Env = testenv.Root(t), env
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s をビルドできない（%s）: %v\n%s", app, moduleDir, err, out)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("ビルドしたアプリがない: %v", err)
	}
	return path
}

// appRun は、確認用アプリの1回の起動。
type appRun struct {
	Path     string // 実行ファイルか、macOS のアプリのフォルダー
	Group    string
	Server   string        // 外部の画像のサーバーの URL。空なら渡さない
	Upstream string        // 比較用の同期元の画面の URL。空なら渡さない
	Env      []string      // 加える環境変数
	Timeout  time.Duration // 0 なら、組の上限（120秒）に、起動と終了の時間を加えたもの
}

// appReport は、確認用アプリが書いた結果と、終了コード。
type appReport struct {
	shared.Report
	ExitCode int
}

// runApp は、実行ファイルだけを空のフォルダーに写し、一時フォルダーを変えて起動する（Q-102）。
// 一時フォルダーには、MarkView の設定ファイルを置く。結果は tests/results/ にも写す。
func runApp(t *testing.T, r appRun) appReport {
	t.Helper()
	root := appTempDir(t)
	runDir, tmpDir := filepath.Join(root, "run"), filepath.Join(root, "tmp")
	for _, dir := range []string{runDir, tmpDir} {
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	exe := filepath.Join(runDir, filepath.Base(r.Path))
	copyTree(t, r.Path, exe, nil)
	if filepath.Ext(exe) == ".app" {
		exe = filepath.Join(exe, "Contents", "MacOS", strings.TrimSuffix(filepath.Base(exe), ".app"))
	}
	config, configText := writeMarkViewConfig(t, tmpDir)

	resultFile := filepath.Join(root, "result.json")
	args := []string{"-selftest", resultFile, "-group", r.Group}
	if r.Server != "" {
		args = append(args, "-server", r.Server)
	}
	if r.Upstream != "" {
		args = append(args, "-upstream", r.Upstream)
	}
	timeout := r.Timeout
	if timeout == 0 {
		timeout = 3 * time.Minute
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Dir = runDir
	cmd.Env = append(append(os.Environ(), r.Env...), "TEMP="+tmpDir, "TMP="+tmpDir, "TMPDIR="+tmpDir)
	cmd.Cancel = func() error { return killTree(cmd.Process) }
	// 出力をパイプで受けると、遅れて終わる WebView のプロセスが閉じるまで待つことになるため、ファイルに書く。
	logFile, err := os.Create(filepath.Join(root, "output.txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = logFile.Close() }()
	cmd.Stdout, cmd.Stderr = logFile, logFile

	runErr := cmd.Run()
	output, _ := os.ReadFile(logFile.Name())
	if ctx.Err() != nil {
		t.Fatalf("アプリが %s で終わらないので止めた: %v\n%s", timeout, runErr, output)
	}
	var exit *exec.ExitError
	if runErr != nil && !errors.As(runErr, &exit) {
		t.Fatalf("アプリを起動できない: %v", runErr)
	}
	if len(output) > 0 {
		t.Logf("アプリの出力:\n%s", output)
	}

	data, err := os.ReadFile(resultFile)
	if err != nil {
		t.Fatalf("アプリが結果を書かずに終わった（終了コード %d）: %v\n%s", cmd.ProcessState.ExitCode(), err, output)
	}
	saveResult(t, data)
	report := appReport{ExitCode: cmd.ProcessState.ExitCode()}
	if err := json.Unmarshal(data, &report.Report); err != nil {
		t.Fatalf("結果の JSON を読めない: %v\n%s", err, data)
	}

	// 終わりに一時フォルダーを消し（U-15）、MarkView の設定ファイルには触らない（NF-10）。
	if left, err := filepath.Glob(filepath.Join(tmpDir, "markviewkit-app-*")); err != nil || len(left) > 0 {
		t.Errorf("アプリが書き出した文書が残った: %v %v", left, err)
	}
	if got, err := os.ReadFile(config); err != nil || string(got) != configText {
		t.Errorf("MarkView の設定ファイルが変わった: %v\n実際の値: %s\n期待する値: %s", err, got, configText)
	}
	return report
}

// writeMarkViewConfig は、v1.2.0 の MarkView が使う場所に、設定ファイルを置く（T-148）。
// 値は、どれも生成ライブラリの既定値や、確認で指定する値と違うものにする。
func writeMarkViewConfig(t *testing.T, tmpDir string) (path, text string) {
	t.Helper()
	dir := "MarkView"
	if runtime.GOOS != "windows" {
		dir = fmt.Sprintf("MarkView-%d", os.Getuid())
	}
	dir = filepath.Join(tmpDir, dir)
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	theme := "dark"
	if systemTheme(t) == "dark" {
		theme = "light"
	}
	data, err := json.MarshalIndent(map[string]any{
		"theme": theme, "gitHubView": true, "frontMatter": "source",
		"mermaidTheme": "mono", "plantumlTheme": "mono", "wavedromTheme": "mono",
	}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	path = filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path, string(data)
}

// systemTheme は、OS の設定のテーマを返す。確認用アプリが T-103 と T-148 で使うものと同じ方法で読む。
func systemTheme(t *testing.T) string {
	t.Helper()
	b, err := shared.New(shared.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := b.Close(); err != nil {
			t.Error(err)
		}
	}()
	out, err := b.Call("os.theme", "")
	if err != nil {
		t.Fatal(err)
	}
	theme, err := strconv.Unquote(out)
	if err != nil || (theme != "light" && theme != "dark") {
		t.Fatalf("OS のテーマを読めない: %q %v", out, err)
	}
	return theme
}

// appTempDir は、テストの終わりに消す一時フォルダーを作る。WebView のプロセスは、アプリより
// 少し遅れて終わり、それまでファイルを使っているので、消せるまで試す。
func appTempDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "mvk-apptest-")
	if err == nil {
		dir, err = filepath.EvalSymlinks(dir)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		end := time.Now().Add(20 * time.Second)
		for {
			err := os.RemoveAll(dir)
			if err == nil {
				return
			}
			if time.Now().After(end) {
				t.Errorf("一時フォルダーを消せない: %v", err)
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
	})
	return dir
}

// killTree は、自分が起動したアプリと、その子のプロセス（WebView）を止める。
func killTree(p *os.Process) error {
	if runtime.GOOS == "windows" {
		if err := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(p.Pid)).Run(); err == nil {
			return nil
		}
	}
	return p.Kill()
}

// copyTree は、ファイルかフォルダーを、実行の権限とリンクを保って写す。
// skip が true を返したもの（from からの / 区切りの相対パス）は写さない。
func copyTree(t *testing.T, from, to string, skip func(rel string) bool) {
	t.Helper()
	err := filepath.WalkDir(from, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		if skip != nil && skip(filepath.ToSlash(rel)) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		target := filepath.Join(to, rel)
		info, err := d.Info()
		if err != nil {
			return err
		}
		switch {
		case d.IsDir():
			return os.MkdirAll(target, 0o755)
		case info.Mode()&fs.ModeSymlink != 0:
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			return os.Symlink(link, target)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, info.Mode().Perm())
	})
	if err != nil {
		t.Fatalf("写せない: %v", err)
	}
}

var (
	resultMu    sync.Mutex
	resultCount = map[string]int{}
	resultName  = regexp.MustCompile(`[^\w.-]+`)
)

// saveResult は、結果を tests/results/app-<テストの名前>.json に写す。
// 1つのテストで何度も起動する場合は、2回目から番号を付ける。
func saveResult(t *testing.T, data []byte) {
	t.Helper()
	name := "app-" + resultName.ReplaceAllString(t.Name(), "_")
	resultMu.Lock()
	resultCount[name]++
	if n := resultCount[name]; n > 1 {
		name += fmt.Sprintf("-%d", n)
	}
	resultMu.Unlock()
	dir := filepath.Join(testenv.Root(t), "tests", "results")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name+".json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// partResult は、runner.js が書く、確認の1つの部分の結果。
type partResult struct {
	ID    string          `json:"id"`
	Part  string          `json:"part"`
	OK    bool            `json:"ok"`
	Steps []stepResult    `json:"steps"`
	Extra json.RawMessage `json:"extra"`
}

type stepResult struct {
	OK       bool   `json:"ok"`
	Name     string `json:"name"`
	Actual   string `json:"actual"`
	Expected string `json:"expected"`
}

// verify は、結果に ids のすべての確認があり、どれも合格していることを、ID ごとの子テストで確かめる。
// more は、画面からは分からない値の確認で、その ID の子テストの中で呼ぶ。
// missing は、起動する前に分かった、足りない環境（ID ごとの理由）。その ID だけを testenv.Missing で扱う。
// 画面側は環境の不足を失敗として記録するので、その ID の合否は調べない。
func (r appReport) verify(t *testing.T, ids []string, more map[string]func(t *testing.T, parts []partResult), missing map[string]string) {
	t.Helper()
	if r.Error != "" || !r.Finished {
		t.Errorf("最後の確認まで終わらなかった: %s", r.Error)
	}
	for name, value := range map[string]string{
		"OS": r.OS, "CPU の種類": r.Arch, "Wails の版": r.Wails, "WebView の版": r.WebView,
		"同期元のタグ": r.Upstream, "コミット": r.Commit,
	} {
		if value == "" {
			t.Errorf("結果に、%sがない", name)
		}
	}

	got := map[string][]partResult{}
	allOK := len(r.Results) > 0
	for _, raw := range r.Results {
		var p partResult
		if err := json.Unmarshal(raw, &p); err != nil {
			t.Fatalf("確認の結果を読めない: %v\n%s", err, raw)
		}
		got[p.ID] = append(got[p.ID], p)
		allOK = allOK && p.OK
	}
	if want := allOK && r.Finished; (r.ExitCode == 0) != want {
		t.Errorf("終了コードが結果と合わない: %d（すべて合格: %v）", r.ExitCode, want)
	}
	for _, id := range ids {
		parts := got[id]
		delete(got, id)
		t.Run(id, func(t *testing.T) {
			if len(parts) == 0 {
				t.Fatal("結果にない（実行されていない）")
			}
			if reason := missing[id]; reason != "" {
				testenv.Missing(t, "%s", reason)
			}
			for _, p := range parts {
				failed := 0
				for _, s := range p.Steps {
					if !s.OK {
						failed++
						t.Errorf("%s\n  実際の値: %s\n  期待する値: %s", s.Name, s.Actual, s.Expected)
					}
				}
				if len(p.Steps) == 0 || p.OK != (failed == 0) {
					t.Errorf("%s: 確かめたことがないか、合否が合わない（ok=%v、確認 %d、失敗 %d）", p.Part, p.OK, len(p.Steps), failed)
				}
			}
			if f := more[id]; f != nil {
				f(t, parts)
			}
		})
	}
	for id := range got {
		t.Errorf("この組にないはずの確認がある: %s", id)
	}
}
