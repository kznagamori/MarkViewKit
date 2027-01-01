package sync

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	gosync "sync"
	"testing"
	"time"

	"github.com/kznagamori/MarkViewKit/internal/githubtest"
)

// newSwapFiles は、入れ替えのテストで使う、新しい生成結果。
func newSwapFiles() map[string][]byte {
	return map[string][]byte{
		"markview/markview.go":       []byte("// 新しい版\npackage markview\n"),
		"markview/manifest.json":     []byte("{\"upstream\":\"v1.3.0\",\"files\":[]}\n"),
		"markview/assets/js/only.js": []byte("// 新しい版だけのファイル\n"),
		"THIRD-PARTY-LICENSES.txt":   []byte("新しい版のライセンス\n"),
		"go.mod":                     []byte(repoGoMod + "\nrequire example.com/new v1.0.0\n"),
		"go.sum":                     []byte("example.com/new v1.0.0 h1:BBBB\n"),
	}
}

// newSwapTargets は、入れ替えた後の4つの対象の内容。
func newSwapTargets() tree {
	want := tree{"markview/": "", "markview/assets/": "", "markview/assets/js/": ""}
	for name, data := range newSwapFiles() {
		want[name] = string(data)
	}
	return want
}

// prepareSwap は、新しい生成結果が .mvksync/work/ にある、入れ替える直前のリポジトリを作る。
func prepareSwap(t testing.TB, existing bool) (repo string) {
	t.Helper()
	repo = filepath.Join(t.TempDir(), "repo")
	writeTree(t, repo, repoFiles(existing))
	writeTree(t, filepath.Join(repo, ".mvksync", "work"), newSwapFiles())
	return repo
}

// swapStep は、D-15 の手順の1つ。
type swapStep struct {
	name string
	run  func(context.Context, *Swap) error
}

// swapSteps は、D-15 の手順 1〜5 を、止められる位置ごとに分けたもの。
func swapSteps() []swapStep {
	file := func(name string) func(context.Context, *Swap) error {
		return func(ctx context.Context, s *Swap) error { return s.ReplaceFile(ctx, name) }
	}
	return []swapStep{
		{"1 の後", func(ctx context.Context, s *Swap) error { return s.Backup(ctx) }},
		{"2 の後", func(ctx context.Context, s *Swap) error { return s.WriteJournal(ctx) }},
		{"3 で markview を移した後", func(ctx context.Context, s *Swap) error { return s.MoveOldLibrary(ctx) }},
		{"3 の後", func(ctx context.Context, s *Swap) error { return s.MoveNewLibrary(ctx) }},
		{"4 で1つ目を上書きした後", file("THIRD-PARTY-LICENSES.txt")},
		{"4 で2つ目を上書きした後", file("go.mod")},
		{"4 で3つ目を上書きした後", file("go.sum")},
		{"5 の後", func(ctx context.Context, s *Swap) error { return s.Commit(ctx) }},
	}
}

// swapUntil は、手順を last まで（last を含む）行う。どの時点でも go.mod があることを確かめる。
func swapUntil(t testing.TB, repo, last string) {
	t.Helper()
	s := NewSwap(repo)
	for _, step := range swapSteps() {
		if err := step.run(context.Background(), s); err != nil {
			t.Fatalf("手順「%s」に失敗した: %v", step.name, err)
		}
		if !exists(t, filepath.Join(repo, "go.mod")) {
			t.Errorf("手順「%s」の時点で、go.mod がない", step.name)
		}
		if step.name == last {
			return
		}
	}
	t.Fatalf("手順「%s」がない", last)
}

// readOthers は、4つの対象と作業用フォルダーのほかのファイルを返す。
func readOthers(t testing.TB, repo string) tree {
	t.Helper()
	return readTree(t, repo, append([]string{".mvksync"}, targetNames...)...)
}

// upstreamTag は、upstream_gen.go の定数 upstreamVersion の値を返す。
func upstreamTag(t testing.TB, repo string) string {
	t.Helper()
	source := readFile(t, repo, "markview", "upstream_gen.go")
	m := regexp.MustCompile(`(?m)^(?:const\s+|\s+)upstreamVersion\s*(?:string\s*)?=\s*"([^"]*)"`).FindStringSubmatch(source)
	if m == nil {
		t.Fatalf("upstream_gen.go に upstreamVersion がない:\n%s", source)
	}
	return m[1]
}

// T-26: 成功すると4つの対象だけを新しい内容にし、前の版のファイルと一時ファイルを残さないことを確かめる。
// ファイルが開かれている場合（Windows だけ）は os_windows_test.go にある。
func TestT26_SuccessReplacesAllTargets(t *testing.T) {
	useGoProxy(t)
	for _, tt := range []struct {
		name     string
		existing bool
	}{{"初めての同期", false}, {"前の版の生成物がある", true}} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, tt.existing)
			w.gh.Publish(tagV120, upstreamFiles())
			others := readOthers(t, w.repo)
			mustSucceed(t, w.sync(tagV120))

			files := library(t, w.repo)
			want := []string{"manifest.json"}
			for _, o := range expectedOutputs() {
				want = append(want, o.path)
			}
			slices.Sort(want)
			if got := slices.Sorted(maps.Keys(files)); !slices.Equal(got, want) {
				t.Errorf("markview/ のファイル = %q, want %q", got, want)
			}
			if got := upstreamTag(t, w.repo); got != tagV120 {
				t.Errorf("記録したタグ = %q, want %q", got, tagV120)
			}
			licenses := readFile(t, w.repo, "THIRD-PARTY-LICENSES.txt")
			if licenses != files["THIRD-PARTY-LICENSES.txt"] || !strings.HasPrefix(licenses, "MarkViewKit Third-Party Licenses\n") {
				t.Errorf("ルートの THIRD-PARTY-LICENSES.txt が、新しい内容ではない:\n%.200s", licenses)
			}
			for _, name := range []string{"go.mod", "go.sum"} {
				if data := readFile(t, w.repo, name); !strings.Contains(data, "example.com/direct v1.2.0") || strings.Contains(data, "example.com/old") {
					t.Errorf("%s が、新しい内容ではない:\n%s", name, data)
				}
			}
			mustGo(t, w.repo, "build", "./markview")
			expectNoTemp(t, w.repo)
			expectTree(t, "4つの対象のほかのファイルが変わった", readOthers(t, w.repo), others)
		})
	}
}

// versionMark は、写すファイルに書いておく、版ごとに違う文字列。
func versionMark(tag string) string { return "source=" + tag + ";" }

// markedFiles は、写すコードのファイルのすべてに、版の文字列を書いた同期元を作る。
func markedFiles(tag string) map[string][]byte {
	files := upstreamFiles()
	files["frontend/vendor/mermaid/chunks/only-"+tag+".mjs"] = []byte("export const only=1;\n")
	for name := range files {
		switch filepath.Ext(name) {
		case ".go", ".js", ".mjs", ".css":
			files[name] = append(files[name], "\n/* "+versionMark(tag)+" */\n"...)
		}
	}
	return files
}

// T-27: 正式版とプレリリースを続けて同期しても、指定した版だけから作り、失敗した場合は記録を変えないことを確かめる。
func TestT27_OnlyRequestedVersionIsUsed(t *testing.T) {
	useGoProxy(t)
	w := newWorld(t, false)
	tags := []string{"v1.3.0-rc.1", "v1.4.0", "v1.3.0", "v1.2.0"}
	for _, tag := range tags {
		files := markedFiles(tag)
		if tag == "v1.4.0" {
			s := newSettings().drop("gitHubView")
			files["internal/config/config.go"] = s.config()
			files["frontend/js/state.js"] = s.stateWith("", "")
		}
		w.gh.Publish(tag, files)
	}
	// expectVersion は、記録と写したファイルが、すべて tag のものであることを確かめる。
	expectVersion := func(step, tag string) {
		t.Helper()
		files := library(t, w.repo)
		if got := upstreamTag(t, w.repo); got != tag {
			t.Errorf("%s: upstream_gen.go のタグ = %q, want %q", step, got, tag)
		}
		if got := readManifest(t, files["manifest.json"]).Upstream; got != tag {
			t.Errorf("%s: manifest.json のタグ = %q, want %q", step, got, tag)
		}
		marked := 0
		for _, o := range append(expectedOutputs(), output{path: "assets/lib/mermaid/chunks/only-" + tag + ".mjs", kind: "copied"}) {
			if o.kind != "copied" && o.kind != "rewritten" {
				continue
			}
			switch filepath.Ext(o.path) {
			case ".go", ".js", ".mjs", ".css":
				marked++
				if !strings.Contains(files[o.path], versionMark(tag)) {
					t.Errorf("%s: %s に %q がない", step, o.path, versionMark(tag))
				}
			}
		}
		if marked < 20 {
			t.Errorf("%s: 調べたファイル = %d, want 20 以上", step, marked)
		}
		for _, other := range tags {
			if other == tag {
				continue
			}
			for name, data := range files {
				if strings.Contains(data, versionMark(other)) || strings.Contains(name, "only-"+other+".mjs") {
					t.Errorf("%s: %s に、%s の内容がある", step, name, other)
				}
			}
		}
	}

	mustSucceed(t, w.sync("v1.3.0-rc.1"))
	expectVersion("1", "v1.3.0-rc.1")
	expectFailure(t, w.sync("v1.4.0"), 1, stepSettings, detailSettings)
	expectVersion("2", "v1.3.0-rc.1")
	mustSucceed(t, w.sync("v1.3.0"))
	expectVersion("3", "v1.3.0")
	mustSucceed(t, w.sync("v1.2.0"))
	expectVersion("4", "v1.2.0")
}

// T-28: どの段階で失敗しても、既存の内容を変えず、一時ファイルを片付け、原因がなくなれば成功することを確かめる。
func TestT28_FailureAtAnyStageLeavesTargets(t *testing.T) {
	useGoProxy(t)
	publish := func(change func(map[string][]byte)) func(testing.TB, *world) func() {
		return func(_ testing.TB, w *world) func() {
			files := upstreamFiles()
			change(files)
			w.gh.Publish(tagV120, files)
			return func() {}
		}
	}
	tests := []struct {
		name         string
		prepare      func(t testing.TB, w *world) (release func())
		step         string
		existingOnly bool
	}{
		{"タグの確認", func(_ testing.TB, w *world) func() {
			w.gh.Handle(githubtest.ReleaseURL(tagV120), githubtest.StatusHandler(404, nil))
			return func() {}
		}, stepTag, false},
		{"ソースのダウンロード", func(_ testing.TB, w *world) func() {
			w.gh.Handle(githubtest.ReleaseURL(tagV120), githubtest.ReleaseHandler(tagV120, false, false))
			w.gh.Handle(githubtest.ArchiveURL(tagV120), abort)
			return func() {}
		}, stepDownload, false},
		{"設定の対応状況の確認", publish(func(f map[string][]byte) { newSettings().drop("gitHubView").put(f) }), stepSettings, false},
		{"ライブラリの生成", publish(func(f map[string][]byte) { remove(f, "frontend/js/util.js") }), stepGenerate, false},
		{"ライセンスの走査", publish(func(f map[string][]byte) { require(f, "example.com/gpl", "v1.0.0") }), stepLicenses, false},
		{"生成結果の確認", publish(breakBuild), stepGenerate, false},
		{"生成物の入れ替え", func(t testing.TB, w *world) func() {
			w.gh.Publish(tagV120, upstreamFiles())
			return blockSwap(t, w.repo)
		}, stepGenerate, true},
	}
	for _, tt := range tests {
		for _, existing := range []bool{true, false} {
			if tt.existingOnly && !existing {
				continue // 仕様書の表のとおり、既存の生成物がある場合だけ行う
			}
			t.Run(fmt.Sprintf("%s/既存の生成物=%v", tt.name, existing), func(t *testing.T) {
				t.Parallel()
				w := newWorld(t, existing)
				before := readTree(t, w.repo)
				release := tt.prepare(t, w)
				r := w.sync(tagV120)
				release()
				if r.code != 1 || field(r.err, "失敗した処理") != tt.step {
					t.Errorf("「%s」の失敗にならない: %s", tt.step, r)
				}
				// .mvksync/ がないことも、ここで分かる。
				expectTree(t, "失敗した後に、リポジトリの内容が変わった", readTree(t, w.repo), before)

				w.gh.Publish(tagV120, upstreamFiles())
				mustSucceed(t, w.sync(tagV120))
			})
		}
	}
}

// breakBuild は、写す Go のファイルを、ビルドできない内容にする。
func breakBuild(files map[string][]byte) {
	files["internal/localurl/broken.go"] = []byte("package localurl\n\nvar broken int = \"text\"\n")
}

// expectInterrupted は、中断の案内と、変わっていない内容を確かめる。
func expectInterrupted(t testing.TB, w *world, r result, step string, before tree) {
	t.Helper()
	expectFailure(t, r, 130, step, detailInterrupted)
	expectTree(t, "中断した後に、リポジトリの内容が変わった", readTree(t, w.repo), before)
}

// T-29: どの時点で中断しても、失敗として片付け、入れ替えが確定した後だけは成功として終わることを確かめる。
func TestT29_InterruptionCleansUp(t *testing.T) {
	useGoProxy(t)
	t.Run("ダウンロード中", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t, true)
		before := readTree(t, w.repo)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		interruptDownload(w, cancel)
		expectInterrupted(t, w, w.runContext(ctx, "-tag", tagV120), stepDownload, before)
	})
	t.Run("展開中", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t, true)
		before := readTree(t, w.repo)
		w.gh.Publish(tagV120, upstreamFiles())
		ctx := newStateContext(t, func() bool {
			entries, err := os.ReadDir(filepath.Join(w.repo, ".mvksync", "source"))
			return err == nil && len(entries) > 0
		})
		expectInterrupted(t, w, w.runContext(ctx, "-tag", tagV120), stepDownload, before)
	})

	has := func(repo string, elem ...string) bool {
		_, err := os.Lstat(filepath.Join(append([]string{repo}, elem...)...))
		return err == nil
	}
	t.Run("入れ替えの途中", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t, true)
		before := readTree(t, w.repo)
		w.gh.Publish(tagV120, upstreamFiles())
		// 3 の後: 前の markview/ が backup/ にあり、新しい markview/ が生成先にある。
		// 4 の前: go.mod は、まだ前の内容である。
		ctx := newStateContext(t, func() bool {
			mod, err := os.ReadFile(filepath.Join(w.repo, "go.mod"))
			return err == nil && string(mod) == oldTargets()["go.mod"] &&
				has(w.repo, ".mvksync", "journal.json") && has(w.repo, ".mvksync", "backup", "markview") && has(w.repo, "markview", "manifest.json")
		})
		r := w.runContext(ctx, "-tag", tagV120)
		expectInterrupted(t, w, r, stepGenerate, before)
		if !strings.Contains(r.out, "[7/7]") {
			t.Errorf("入れ替えまで進んでいない: %s", r)
		}
	})
	t.Run("入れ替えの確定の後", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t, true)
		w.gh.Publish(tagV120, upstreamFiles())
		// 5 の後: 新しい markview/ が生成先にあり、journal.json がなく、作業用フォルダーは残っている。
		ctx := newStateContext(t, func() bool {
			return has(w.repo, ".mvksync") && !has(w.repo, ".mvksync", "journal.json") && has(w.repo, "markview", "settings_gen.go")
		})
		mustSucceed(t, w.runContext(ctx, "-tag", tagV120))
		if got := upstreamTag(t, w.repo); got != tagV120 {
			t.Errorf("記録したタグ = %q, want %q", got, tagV120)
		}
		if mod := readFile(t, w.repo, "go.mod"); !strings.Contains(mod, "example.com/direct v1.2.0") {
			t.Errorf("go.mod が新しい内容ではない:\n%s", mod)
		}
		expectNoTemp(t, w.repo)
	})

	t.Run("go コマンドの実行中", func(t *testing.T) {
		temp := useTempFolder(t)
		w := newWorld(t, true)
		before := readTree(t, w.repo)
		w.gh.Publish(tagV120, upstreamFiles())
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		stalled := make(chan struct{})
		var once gosync.Once
		proxy := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			once.Do(func() { close(stalled); cancel() })
			<-r.Context().Done()
		}))
		t.Cleanup(func() { proxy.CloseClientConnections(); proxy.Close() })
		setGoEnv(t, proxy.URL)
		expectInterrupted(t, w, w.runContext(ctx, "-tag", tagV120), stepGenerate, before)
		select {
		case <-stalled:
		default:
			t.Error("go コマンドが、パッケージの取得を始めていない")
		}
		if got := goBuildFolders(t, temp); len(got) != 0 {
			t.Errorf("OS の一時フォルダーに %q が残っている", got)
		}
	})
	t.Run("対照: GOTMPDIR のない go build を強制終了する", func(t *testing.T) {
		temp := useTempFolder(t)
		pids := listenForChildren(t)
		dir := t.TempDir()
		writeTree(t, dir, map[string][]byte{"go.mod": []byte("module example.com/control\n\ngo 1.25.0\n"), "main.go": []byte("package main\n\nfunc main() {}\n")})
		exe, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command("go", "build", "-o", filepath.Join(dir, "out.exe"), "-toolexec", `"`+exe+`"`, ".")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), envChildMode+"="+childWait)
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		// go build が、コンパイラーの代わりに起動したプログラムを待っている間に止める。
		pids.next(t, nil)
		if err := cmd.Process.Kill(); err != nil {
			t.Fatal(err)
		}
		_ = cmd.Wait() // 強制終了したので、必ずエラーになる
		if got := goBuildFolders(t, temp); len(got) == 0 {
			t.Error("go-build で始まるフォルダーが残らないので、この調べ方では見つけられない")
		}
	})
	t.Run("go コマンドが起動したプロセスも終わる", func(t *testing.T) {
		pids := listenForChildren(t)
		t.Setenv(envChildMode, childFakeGo)
		// PATH の先頭に、go の名前を付けたテストの実行ファイルを置く。
		bin := t.TempDir()
		exe, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(exe)
		if err != nil {
			t.Fatal(err)
		}
		name := "go"
		if runtime.GOOS == "windows" {
			name = "go.exe"
		}
		if err := os.WriteFile(filepath.Join(bin, name), data, 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

		w := newWorld(t, true)
		before := readTree(t, w.repo)
		w.gh.Publish(tagV120, upstreamFiles())
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		ended := make(chan struct{})
		var r result // ended が閉じてから読む
		go func() { r = w.runContext(ctx, "-tag", tagV120); close(ended) }()
		var running []func() bool
		for range 2 { // go コマンドの代わりと、それが起動したもの
			running = append(running, watchProcess(t, pids.next(t, ended)))
		}
		for i, alive := range running {
			if !alive() {
				t.Errorf("対照: %d 番目のプロセスが、中断の前に終わっている", i+1)
			}
		}
		cancel()
		<-ended
		for i, alive := range running {
			if alive() {
				t.Errorf("%d 番目のプロセスが、関数が戻った後も動いている", i+1)
			}
		}
		expectInterrupted(t, w, r, stepGenerate, before)
	})
}

// useTempFolder は、OS の一時フォルダーを、テスト用の空のフォルダーに変える。
func useTempFolder(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(name, dir)
	}
	return dir
}

// goBuildFolders は、dir の直下の、go コマンドの一時フォルダーを返す。
func goBuildFolders(t testing.TB, dir string) []string {
	t.Helper()
	found, err := filepath.Glob(filepath.Join(dir, "go-build*"))
	if err != nil {
		t.Fatal(err)
	}
	return found
}

// children は、起動した子プロセスからの知らせを受け取る。
type children struct{ pids chan int }

// listenForChildren は、子プロセスの知らせを待ち、テストの終わりに接続を切って終わらせる。
func listenForChildren(t *testing.T) *children {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(envChildAddr, listener.Addr().String())
	c := &children{pids: make(chan int, 16)}
	var mu gosync.Mutex
	var conns []net.Conn
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			mu.Lock()
			conns = append(conns, conn)
			mu.Unlock()
			line, err := bufio.NewReader(conn).ReadString('\n')
			if err != nil {
				continue
			}
			if pid, err := strconv.Atoi(strings.TrimSpace(line)); err == nil {
				c.pids <- pid
			}
		}
	}()
	t.Cleanup(func() {
		_ = listener.Close()
		mu.Lock()
		defer mu.Unlock()
		for _, conn := range conns {
			_ = conn.Close()
		}
	})
	return c
}

// next は、次に知らせのあった子プロセスの番号を返す。ended が先に閉じたら失敗にする。
func (c *children) next(t testing.TB, ended <-chan struct{}) int {
	t.Helper()
	select {
	case pid := <-c.pids:
		return pid
	case <-ended:
		t.Fatal("子プロセスが始まる前に、同期が終わった")
	case <-time.After(limit):
		t.Fatal("子プロセスが始まらない")
	}
	return 0
}

// childProcess は、ソースの取得で応答が止まる mvksync の子プロセス。
type childProcess struct {
	cmd            *exec.Cmd
	stdout, stderr *strings.Builder
	read           chan struct{} // 標準出力を読み終えたら閉じる
}

// startChild は、mvksync を子プロセスで起動し、ダウンロードが始まるまで待つ。
func startChild(t *testing.T, repo string) *childProcess {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, exe)
	ownGroup(cmd)
	cmd.Env = append(os.Environ(), envChildMode+"="+childSync, envChildDir+"="+repo)
	c := &childProcess{cmd: cmd, stdout: &strings.Builder{}, stderr: &strings.Builder{}, read: make(chan struct{})}
	cmd.Stderr = c.stderr
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if cmd.ProcessState == nil { // 途中で失敗した場合だけ、残さないように止める
			_ = cmd.Process.Kill()
			<-c.read
			_ = cmd.Wait()
		}
	})
	started := make(chan struct{})
	go func() {
		defer close(c.read)
		lines := bufio.NewReader(pipe)
		for {
			line, err := lines.ReadString('\n')
			if strings.TrimSpace(line) == childDownloading {
				close(started)
			} else {
				c.stdout.WriteString(line)
			}
			if err != nil {
				if err != io.EOF {
					fmt.Fprintf(c.stdout, "（標準出力を読めない: %v）", err)
				}
				return
			}
		}
	}()
	select {
	case <-started:
	case <-c.read:
		err := cmd.Wait()
		t.Fatalf("ダウンロードが始まる前に、子プロセスが終わった: %v\n%s\n%s", err, c.stdout, c.stderr)
	}
	return c
}

// wait は、子プロセスの終わりを待ち、結果を返す。
func (c *childProcess) wait() result {
	<-c.read
	_ = c.cmd.Wait() // 終了コードは、下で調べる
	return result{c.cmd.ProcessState.ExitCode(), c.stdout.String(), c.stderr.String()}
}

// T-30: 端末からの中断の合図を受け取り、続けて2回受けても、後始末を最後まで行うことを確かめる。
func TestT30_SignalsInterruptTheProcess(t *testing.T) {
	t.Parallel()
	requireConsole(t)
	for _, signal := range interrupts {
		for _, count := range []int{1, 2} {
			t.Run(fmt.Sprintf("%s を%d回", signal.name, count), func(t *testing.T) {
				t.Parallel()
				repo := filepath.Join(t.TempDir(), "repo")
				writeTree(t, repo, repoFiles(true))
				before := readTree(t, repo)
				child := startChild(t, repo)
				if err := signal.send(child.cmd.Process); err != nil {
					t.Fatalf("合図を送れない: %v", err)
				}
				if count == 2 {
					// 1回目で終わっていれば送れないことがあるが、その場合も結果は同じでなければならない。
					if err := signal.send(child.cmd.Process); err != nil {
						t.Logf("2回目の合図を送れない: %v", err)
					}
				}
				r := child.wait()
				expectFailure(t, r, 130, stepDownload, detailInterrupted)
				expectTree(t, "中断した後に、リポジトリの内容が変わった", readTree(t, repo), before)
			})
		}
	}
}

// T-31: 入れ替えのどの位置で止まっても、復旧の処理だけで、元の内容か新しい内容のどちらかにそろうことを確かめる。
func TestT31_RecoverFromAnySwapStep(t *testing.T) {
	t.Parallel()
	for _, existing := range []bool{true, false} {
		for i, step := range swapSteps() {
			interrupted := i > 0 && i < len(swapSteps())-1 // 2 の後から、5 の前まで
			name := fmt.Sprintf("既存の生成物=%v/%s", existing, step.name)
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				repo := prepareSwap(t, existing)
				before := readTargets(t, repo)
				swapUntil(t, repo, step.name)
				restored, err := Recover(repo)
				if err != nil {
					t.Fatalf("復旧に失敗した: %v", err)
				}
				if restored != interrupted {
					t.Errorf("戻したか = %v, want %v", restored, interrupted)
				}
				want := before
				if step.name == "5 の後" {
					want = newSwapTargets()
				}
				expectTree(t, "復旧の後の4つの対象が違う", readTargets(t, repo), want)
				if exists(t, filepath.Join(repo, ".mvksync", "journal.json")) {
					t.Error("復旧の後に journal.json が残っている")
				}
			})
			if !interrupted {
				continue
			}
			for _, target := range targetNames {
				t.Run(name+"/"+target+" だけを戻して止まる", func(t *testing.T) {
					t.Parallel()
					repo := prepareSwap(t, existing)
					before := readTargets(t, repo)
					swapUntil(t, repo, step.name)
					if err := RestoreTarget(repo, target); err != nil {
						t.Fatalf("%s を戻せない: %v", target, err)
					}
					if !exists(t, filepath.Join(repo, "go.mod")) {
						t.Error("復旧の途中で、go.mod がない")
					}
					if _, err := Recover(repo); err != nil {
						t.Fatalf("2回目の復旧に失敗した: %v", err)
					}
					expectTree(t, "2回目の復旧の後の4つの対象が違う", readTargets(t, repo), before)
				})
			}
		}
	}
}

// restoredMessage は、前回の入れ替えを元に戻したときの表示（U-14）。
const restoredMessage = "前回の同期が途中で終わっていたため、生成物を元に戻しました。\n"

// T-32: 前回の入れ替えの途中の状態から復旧した後に、今回の失敗を扱うことを確かめる。
func TestT32_RecoveryHappensEvenIfSyncFails(t *testing.T) {
	t.Parallel()
	repo := prepareSwap(t, true)
	before := readTargets(t, repo)
	swapUntil(t, repo, "4 で1つ目を上書きした後")
	if len(diffTree(readTargets(t, repo), before)) == 0 {
		t.Fatal("対照: 入れ替えの途中の状態になっていない")
	}
	w := worldAt(t, repo)
	w.gh.Handle(githubtest.ReleaseURL(tagV120), githubtest.StatusHandler(404, nil))
	r := w.sync(tagV120)
	expectFailure(t, r, 1, stepTag, detailNoRelease)
	if !strings.Contains(r.out, "同期元: go_MarkView v1.2.0\n") || !strings.Contains(r.out, restoredMessage) ||
		strings.Index(r.out, restoredMessage) > strings.Index(r.out, "[1/7]") {
		t.Errorf("「同期元」の行の後、[1/7] の前に、元に戻した表示がない:\n%s", r.out)
	}
	expectTree(t, "4つの対象が、入れ替えを始める前の内容ではない", readTargets(t, repo), before)
	expectNoTemp(t, repo)
}

// T-33: 元に戻せない場合は、元の内容を消さずに知らせ、原因がなくなった次の同期で元に戻すことを確かめる。
func TestT33_FailedRecoveryKeepsBackup(t *testing.T) {
	useGoProxy(t)
	repo := prepareSwap(t, true)
	before := readTargets(t, repo)
	swapUntil(t, repo, "4 で2つ目を上書きした後")
	temp := filepath.Join(repo, ".mvksync")
	scratch := []string{"download", "source", "work", "tmp"}
	for _, name := range scratch {
		writeFile(t, filepath.Join(temp, name, "left.txt"), []byte("前回の途中のファイル\n"))
	}
	release := blockRestore(t, repo)
	w := worldAt(t, repo)
	r := w.sync(tagV120)
	if r.code != 1 {
		t.Errorf("終了コード = %d, want 1", r.code)
	}
	const notice = "生成物を元に戻せませんでした。.mvksync/ に元の内容が残っています。削除しないでください。\n" +
		"markview/ のファイルを使っているプログラムを閉じてから、もう一度同期を実行すると、元に戻ります。\n"
	if !strings.HasSuffix(r.err, "\n"+notice) {
		t.Errorf("削除しないことの案内で終わっていない: %s", r)
	}
	if strings.Contains(r.err, "既存の生成ライブラリは変更していません。") {
		t.Errorf("元に戻せていないのに、変更していないと表示した:\n%s", r.err)
	}
	if urls := w.gh.URLs(); len(urls) != 0 {
		t.Errorf("元に戻せていないのに、同期を続けた: %q", urls)
	}
	for _, name := range scratch {
		if exists(t, filepath.Join(temp, name)) {
			t.Errorf(".mvksync/%s が残っている", name)
		}
	}
	if !exists(t, filepath.Join(temp, "journal.json")) {
		t.Error("journal.json がない")
	}
	backup := readTree(t, filepath.Join(temp, "backup"))
	expectTree(t, "backup/ の内容が、元の内容ではない", backup, before)

	release()
	w.gh.Publish(tagV120, upstreamFiles())
	w.gh.Handle(githubtest.ReleaseURL(tagV120), func(rw http.ResponseWriter, req *http.Request) {
		// リリースの確認は復旧の後なので、この時点で元の内容に戻っている。
		if diff := diffTree(readTargets(t, repo), before); len(diff) != 0 {
			t.Errorf("2回目の初めに、元の内容に戻っていない:\n  %s", strings.Join(diff, "\n  "))
		}
		githubtest.ReleaseHandler(tagV120, false, false)(rw, req)
	})
	second := w.sync(tagV120)
	mustSucceed(t, second)
	if !strings.Contains(second.out, restoredMessage) {
		t.Errorf("2回目に、元に戻した表示がない:\n%s", second.out)
	}
	expectNoTemp(t, repo)
}

// T-34: 前回の途中のファイルが残っていても、残っていない場合と同じ結果になることを確かめる。
func TestT34_LeftoverFilesAreIgnored(t *testing.T) {
	useGoProxy(t)
	clean := readTargets(t, syncOnce(t, upstreamFiles()).repo)

	w := newWorld(t, true)
	w.gh.Publish(tagV120, upstreamFiles())
	temp := filepath.Join(w.repo, ".mvksync")
	old := markedFiles("v1.3.0")
	writeFile(t, filepath.Join(temp, "download", "v1.2.0.tar.gz"), githubtest.Archive("v1.3.0", old))
	writeTree(t, filepath.Join(temp, "source"), old)
	writeTree(t, filepath.Join(temp, "work"), newSwapFiles())
	writeFile(t, filepath.Join(temp, "work", "markview", "assets", "lib", "left.js"), []byte("left\n"))
	writeFile(t, filepath.Join(temp, "tmp", "go-build1", "left.txt"), []byte("left\n"))
	writeTree(t, filepath.Join(temp, "backup"), newSwapFiles())
	r := w.sync(tagV120)
	mustSucceed(t, r)
	if strings.Contains(r.out, restoredMessage) {
		t.Errorf("入れ替えは始まっていなかったのに、元に戻したと表示した:\n%s", r.out)
	}
	expectTree(t, "残ったファイルで、4つの対象が変わった", readTargets(t, w.repo), clean)
	expectNoTemp(t, w.repo)
}

// T-35: 同時に2つの同期を実行せず、強制終了の後は、また始められることを確かめる。
func TestT35_OnlyOneSyncRunsAtATime(t *testing.T) {
	useGoProxy(t)
	t.Run("実行中にもう1つを始める", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t, true)
		archive := githubtest.Archive(tagV120, upstreamFiles())
		downloading, resume := make(chan struct{}), make(chan struct{})
		release := gosync.OnceFunc(func() { close(resume) })
		defer release()
		w.gh.Handle(githubtest.ReleaseURL(tagV120), githubtest.ReleaseHandler(tagV120, false, false))
		w.gh.Handle(githubtest.ArchiveURL(tagV120), func(rw http.ResponseWriter, r *http.Request) {
			close(downloading)
			<-resume
			githubtest.BytesHandler("application/x-gzip", archive)(rw, r)
		})
		first := make(chan result, 1)
		go func() { first <- w.sync(tagV120) }()
		select {
		case <-downloading:
		case r := <-first:
			t.Fatalf("1つ目が、ソースの取得の前に終わった: %s", r)
		}
		// lock は共有なしで開かれていて読めないので、ほかのファイルの内容と、lock があることを調べる。
		readTemp := func() tree { return readTree(t, filepath.Join(w.repo, ".mvksync"), "lock") }
		before, requests := readTemp(), len(w.gh.Requests())

		second := worldAt(t, w.repo) // 要求がないことを調べるため、別のサーバーにつなぐ
		r := second.sync(tagV120)
		expectFailure(t, r, 1, stepGenerate, detailOtherRunning)
		if got, want := field(r.err, "対処方法"), "実行中の同期が終わってから再実行してください。"; got != want {
			t.Errorf("対処方法 = %q, want %q", got, want)
		}
		for _, last := range []string{"既存の生成ライブラリは変更していません。", "生成ライブラリは出力していません。"} {
			if strings.Contains(r.err, last) {
				t.Errorf("最後の1行 %q を表示した", last)
			}
		}
		if urls := second.gh.URLs(); len(urls) != 0 || len(w.gh.Requests()) != requests {
			t.Errorf("2つ目が要求を送った: %q", urls)
		}
		expectTree(t, "2つ目が .mvksync/ を変えた", readTemp(), before)
		if !exists(t, filepath.Join(w.repo, ".mvksync", "lock")) {
			t.Error("2つ目が lock を消した")
		}
		release()
		mustSucceed(t, <-first)
		expectNoTemp(t, w.repo)
	})
	t.Run("強制終了した後に始める", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t, true)
		child := startChild(t, w.repo)
		if !exists(t, filepath.Join(w.repo, ".mvksync", "lock")) {
			t.Error("対照: 子プロセスがロックを持っていない")
		}
		if err := child.cmd.Process.Kill(); err != nil {
			t.Fatal(err)
		}
		child.wait()
		if !exists(t, filepath.Join(w.repo, ".mvksync")) {
			t.Error("対照: 強制終了した後に .mvksync/ が残っていない")
		}
		w.gh.Publish(tagV120, upstreamFiles())
		mustSucceed(t, w.sync(tagV120))
		expectNoTemp(t, w.repo)
	})
	t.Run("短い同期を繰り返す", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t, true)
		before := readTree(t, w.repo)
		const loops, times = 2, 20
		var mu gosync.Mutex
		changed := gosync.NewCond(&mu)
		holding, attempts, finished := 0, 0, 0
		// リリースの確認は、ロックを持っている間に行われる。もう1つの同期が1回終わるか、
		// 同時にここへ来るか、残りがなくなるまで待ち、2つが重なる状態を必ず作る。
		w.gh.Handle(githubtest.ReleaseURL(tagV120), func(rw http.ResponseWriter, r *http.Request) {
			mu.Lock()
			holding++
			if holding > 1 {
				t.Errorf("%d 個の同期が、同時にロックを持っている", holding)
			}
			changed.Broadcast()
			start, expired := attempts, false
			timer := time.AfterFunc(30*time.Second, func() {
				mu.Lock()
				defer mu.Unlock()
				expired = true
				changed.Broadcast()
			})
			for holding < 2 && attempts == start && finished < loops-1 && !expired {
				changed.Wait()
			}
			timer.Stop()
			if expired {
				t.Error("もう1つの同期が、ロックを待ったまま終わらない")
			}
			holding--
			mu.Unlock()
			githubtest.StatusHandler(404, nil)(rw, r)
		})
		results := make(chan result, loops*times)
		var group gosync.WaitGroup
		for range loops {
			group.Go(func() {
				for range times {
					results <- w.sync(tagV120)
					mu.Lock()
					attempts++
					changed.Broadcast()
					mu.Unlock()
				}
				mu.Lock()
				finished++
				changed.Broadcast()
				mu.Unlock()
			})
		}
		group.Wait()
		close(results)
		count := map[string]int{}
		for r := range results {
			detail := field(r.err, "エラーの詳細")
			count[detail]++
			if r.code != 1 || detail != detailNoRelease && detail != detailOtherRunning {
				t.Errorf("決めた2つのどちらの失敗でもない: %s", r)
			}
			if strings.Contains(r.out+r.err, "削除") {
				t.Errorf("一時ファイルを削除できなかったと表示した: %s", r)
			}
		}
		if count[detailNoRelease] == 0 || count[detailOtherRunning] == 0 {
			t.Errorf("結果の数 = %v, want どちらも1以上", count)
		}
		// 最後に1つだけで実行すると、残ったものも片付く。
		expectFailure(t, w.sync(tagV120), 1, stepTag, detailNoRelease)
		expectTree(t, "繰り返した後に、リポジトリの内容が変わった", readTree(t, w.repo), before)
	})
}

// T-36: 一時ファイルを削除できない場合に、同期の結果を変えずに、残った場所を知らせることを確かめる。
func TestT36_UndeletableTempIsReported(t *testing.T) {
	useGoProxy(t)
	// expectNotice は、残った場所と、手で削除してよいことの表示を確かめる。
	expectNotice := func(t *testing.T, text string) {
		t.Helper()
		if !strings.Contains(text, ".mvksync") || !strings.Contains(text, "削除して") {
			t.Errorf("残ったフォルダーの場所と、手で削除してよいことの表示がない:\n%s", text)
		}
		if strings.Contains(text, "削除しないでください") {
			t.Errorf("手で削除してはいけないと表示した:\n%s", text)
		}
	}
	prepare := func(t *testing.T, status int) (*world, func()) {
		requireLockable(t)
		w := newWorld(t, true)
		w.gh.Publish(tagV120, upstreamFiles())
		// 応答の処理は、mvksync が応答を待つ間に終わるので、unlock は同期の後に使える。
		unlock := func() {}
		w.gh.Handle(githubtest.ReleaseURL(tagV120), func(rw http.ResponseWriter, r *http.Request) {
			unlock = makeUndeletable(t, filepath.Join(w.repo, ".mvksync", "keep"))
			if status != http.StatusOK {
				githubtest.StatusHandler(status, nil)(rw, r)
				return
			}
			githubtest.ReleaseHandler(tagV120, false, false)(rw, r)
		})
		return w, func() { unlock() }
	}
	t.Run("成功", func(t *testing.T) {
		t.Parallel()
		w, release := prepare(t, http.StatusOK)
		defer release()
		r := w.sync(tagV120)
		mustSucceed(t, r)
		expectNotice(t, r.out)
		if got := upstreamTag(t, w.repo); got != tagV120 {
			t.Errorf("記録したタグ = %q, want %q", got, tagV120)
		}
		if mod := readFile(t, w.repo, "go.mod"); !strings.Contains(mod, "example.com/direct v1.2.0") {
			t.Errorf("go.mod が新しい内容ではない:\n%s", mod)
		}
		if !exists(t, filepath.Join(w.repo, ".mvksync", "keep", "locked.txt")) {
			t.Error("対照: 削除できないはずのファイルがない")
		}
	})
	t.Run("失敗", func(t *testing.T) {
		t.Parallel()
		w, release := prepare(t, http.StatusNotFound)
		defer release()
		before := readTargets(t, w.repo)
		r := w.sync(tagV120)
		expectFailure(t, r, 1, stepTag, detailNoRelease)
		expectNotice(t, r.err)
		expectTree(t, "4つの対象が変わった", readTargets(t, w.repo), before)
		if !exists(t, filepath.Join(w.repo, ".mvksync", "keep", "locked.txt")) {
			t.Error("対照: 削除できないはずのファイルがない")
		}
	})
}
