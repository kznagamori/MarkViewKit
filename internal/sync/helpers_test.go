package sync

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kznagamori/MarkViewKit/internal/githubtest"
)

// 子プロセスとして起動し直したときの、入口の種類と引数を渡す環境変数。
const (
	envChildMode = "MVKSYNC_TEST_MODE" // childSync、childFakeGo、childWait
	envChildDir  = "MVKSYNC_TEST_DIR"  // childSync が実行するフォルダー
	envChildAddr = "MVKSYNC_TEST_ADDR" // childFakeGo、childWait が知らせる先

	childSync   = "sync"   // ソースの取得で応答が止まる同期
	childFakeGo = "fakego" // 自分をもう1つ起動して待つ、go コマンドの代わり
	childWait   = "wait"   // 知らせた後、接続が切れるまで待つ

	childDownloading = "@@download-started" // ダウンロードが始まったことを知らせる行
)

// limit は、終わらない処理を打ち切るまでの時間。合否の判断には使わない。
const limit = 3 * time.Minute

// TestMain は、子プロセスとして起動された場合だけ、テストの代わりにその処理を行う。
func TestMain(m *testing.M) {
	switch mode := os.Getenv(envChildMode); mode {
	case "":
		os.Exit(m.Run())
	case childSync:
		runChildSync()
	case childFakeGo:
		exe, err := os.Executable()
		if err == nil {
			cmd := exec.Command(exe)
			cmd.Env = append(os.Environ(), envChildMode+"="+childWait)
			err = cmd.Start()
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(98)
		}
		waitForDisconnect()
	case childWait:
		waitForDisconnect()
	default:
		fmt.Fprintf(os.Stderr, "知らない入口: %s\n", mode)
		os.Exit(98)
	}
}

// waitForDisconnect は、プロセスの番号を知らせ、接続が切れるまで待つ。
// テストが先に終わっても、接続が切れるので残らない。
func waitForDisconnect() {
	conn, err := net.Dial("tcp", os.Getenv(envChildAddr))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(98)
	}
	fmt.Fprintf(conn, "%d\n", os.Getpid())
	_ = conn.SetReadDeadline(time.Now().Add(limit))
	_, _ = io.Copy(io.Discard, conn)
	os.Exit(97)
}

// childTB は、子プロセスの中で githubtest を使うための testing.TB。
type childTB struct{ testing.TB }

func (childTB) Helper()        {}
func (childTB) Cleanup(func()) {}
func (childTB) Errorf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(99)
}
func (c childTB) Fatal(args ...any) { c.Errorf("%s", fmt.Sprint(args...)) }

// runChildSync は、合図の受け取りを含む入口を、応答の止まるサーバーにつないで呼ぶ。
func runChildSync() {
	time.AfterFunc(limit, func() { os.Exit(96) })
	gh := githubtest.New(childTB{})
	gh.Handle(githubtest.ReleaseURL(tagV120), githubtest.ReleaseHandler(tagV120, false, false))
	gh.Handle(githubtest.ArchiveURL(tagV120), func(w http.ResponseWriter, r *http.Request) {
		startBody(w)
		fmt.Fprintf(os.Stdout, "\n%s\n", childDownloading)
		<-r.Context().Done()
	})
	cfg := baseConfig(os.Getenv(envChildDir), gh)
	cfg.Args = []string{"-tag", tagV120}
	cfg.Stdout, cfg.Stderr = os.Stdout, os.Stderr
	os.Exit(MainWithSignals(cfg))
}

// result は、mvksync の1回の実行の結果。
type result struct {
	code     int
	out, err string
}

// String は、失敗の表示に使う。
func (r result) String() string {
	return fmt.Sprintf("終了コード %d\n--- 標準出力\n%s\n--- 標準エラー出力\n%s", r.code, r.out, r.err)
}

// world は、1つのリポジトリと、代わりの GitHub の組。
type world struct {
	t    testing.TB
	repo string
	gh   *githubtest.Server
	cfg  Config
}

// newWorld は、リポジトリと代わりの GitHub を用意する。existing は、既存の生成物を置くかを示す。
func newWorld(t testing.TB, existing bool) *world {
	t.Helper()
	repo := filepath.Join(t.TempDir(), "repo")
	writeTree(t, repo, repoFiles(existing))
	return worldAt(t, repo)
}

// worldAt は、repo を実行するフォルダーとする world を作る。
func worldAt(t testing.TB, repo string) *world {
	t.Helper()
	gh := githubtest.New(t)
	return &world{t: t, repo: repo, gh: gh, cfg: baseConfig(repo, gh)}
}

// baseConfig は、検証用の一覧とひな形を使う Config を作る。
func baseConfig(repo string, gh *githubtest.Server) Config {
	return Config{
		Version: "v0.0.1", Dir: repo,
		DialContext: gh.DialContext, RootCAs: gh.RootCAs,
		Plan: testPlan(), Templates: testTemplates(),
	}
}

// sync は、tag を指定して同期する。
func (w *world) sync(tag string) result { w.t.Helper(); return w.run("-tag", tag) }

// run は、args を引数として実行する。
func (w *world) run(args ...string) result {
	w.t.Helper()
	return w.runContext(context.Background(), args...)
}

// runContext は、中断を伝える ctx を渡して実行する。
func (w *world) runContext(ctx context.Context, args ...string) result {
	w.t.Helper()
	cfg := w.cfg
	cfg.Args = args
	return runMain(w.t, ctx, cfg)
}

// runMain は、Main を呼んで結果を集める。終わらない場合と異常終了は、テストの失敗にする。
func runMain(t testing.TB, ctx context.Context, cfg Config) result {
	t.Helper()
	var out, errOut bytes.Buffer
	if cfg.Stdout == nil {
		cfg.Stdout = &out
	}
	cfg.Stderr = &errOut
	done := make(chan int, 1)
	go func() {
		defer func() {
			if v := recover(); v != nil {
				t.Errorf("mvksync が異常終了した: %v", v)
				done <- -1
			}
		}()
		done <- Main(ctx, cfg)
	}()
	select {
	case code := <-done:
		return result{code, out.String(), errOut.String()}
	case <-time.After(limit):
		t.Errorf("mvksync が %v たっても終わらない", limit)
		return result{code: -2}
	}
}

// mustSucceed は、同期の成功を確かめる。
func mustSucceed(t testing.TB, r result) {
	t.Helper()
	if r.code != 0 {
		t.Fatalf("同期に成功しない: %s", r)
	}
	if !strings.Contains(r.out, "同期に成功しました。") {
		t.Fatalf("標準出力に成功の表示がない: %s", r)
	}
}

// 失敗した処理の名前（D-09）。
const (
	stepTag      = "タグの確認"
	stepDownload = "ソースのダウンロード"
	stepSettings = "設定の対応状況の確認"
	stepGenerate = "ライブラリの生成"
	stepLicenses = "ライセンスの走査"
)

// エラーの詳細の文（U-14 の「失敗の文」）。
const (
	detailNoRelease    = "公開済みのリリースがありません"
	detailNetwork      = "GitHub に接続できないか、通信が途中で切れました"
	detailBroken       = "取得したソースが壊れていて展開できません"
	detailSettings     = "次の表示設定に対応していません"
	detailWrite        = "一時ファイルの保存先か生成先に書き込めません"
	detailPackages     = "Go のパッケージをダウンロードできません"
	detailCannotBuild  = "描画に必要な処理を取り出せないか、ビルドできません"
	detailInterrupted  = "開発者が中断しました"
	detailOtherRunning = "別の同期が実行中です"
)

// expectFailure は、失敗の案内の、終了コード、処理の名前、エラーの詳細の1行目を確かめる。
func expectFailure(t testing.TB, r result, code int, step, detail string) {
	t.Helper()
	if r.code != code {
		t.Errorf("終了コード = %d, want %d", r.code, code)
	}
	if got := field(r.err, "失敗した処理"); got != step {
		t.Errorf("失敗した処理 = %q, want %q", got, step)
	}
	if got := field(r.err, "エラーの詳細"); got != detail {
		t.Errorf("エラーの詳細 = %q, want %q", got, detail)
	}
	if t.Failed() {
		t.Logf("実行の結果: %s", r)
	}
}

// field は、失敗の案内の項目の値を返す。項目がちょうど1つでなければ、そのことを返す。
func field(text, name string) string {
	var found []string
	for line := range strings.Lines(text) {
		if v, ok := strings.CutPrefix(strings.TrimRight(line, "\r\n"), "  "+name+": "); ok {
			found = append(found, v)
		}
	}
	if len(found) != 1 {
		return fmt.Sprintf("（項目が %d 個）", len(found))
	}
	return found[0]
}

// detailLines は、エラーの詳細に続く、4文字下げた行を返す。
func detailLines(text string) []string {
	var lines []string
	in := false
	for line := range strings.Lines(text) {
		line = strings.TrimRight(line, "\r\n")
		switch {
		case strings.HasPrefix(line, "  エラーの詳細: "):
			in = true
		case strings.HasPrefix(line, "  対処方法: "):
			in = false
		case in:
			lines = append(lines, line)
		}
	}
	return lines
}

// bullets は、エラーの詳細に1行に1つずつ並べたものを返す。
func bullets(text string) []string {
	var list []string
	for _, line := range detailLines(text) {
		if v, ok := strings.CutPrefix(line, "    - "); ok {
			list = append(list, v)
		}
	}
	return list
}

// tree は、フォルダーの内容。キーは / 区切りの相対パスで、フォルダーは末尾に / を付ける。
type tree map[string]string

// readTree は、dir の下のすべてを読む。skip に挙げた、dir の直下のものは除く。
func readTree(t testing.TB, dir string, skip ...string) tree {
	t.Helper()
	result := tree{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == dir {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if slices.Contains(skip, rel) {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			result[rel+"/"] = ""
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		result[rel] = string(data)
		return nil
	})
	if err != nil {
		t.Fatalf("フォルダーを読めない: %v", err)
	}
	return result
}

// targetNames は、入れ替える4つの対象（D-15）。
var targetNames = []string{"markview", "THIRD-PARTY-LICENSES.txt", "go.mod", "go.sum"}

// readTargets は、4つの対象の内容を返す。ないものは含まない。
func readTargets(t testing.TB, repo string) tree {
	t.Helper()
	all := readTree(t, repo, ".mvksync")
	for name := range all {
		if top, _, _ := strings.Cut(name, "/"); !slices.Contains(targetNames, top) {
			delete(all, name)
		}
	}
	return all
}

// expectTree は、2つの内容が同じことを確かめる。違うものの名前を表示する。
func expectTree(t testing.TB, what string, got, want tree) {
	t.Helper()
	if diff := diffTree(got, want); len(diff) != 0 {
		t.Errorf("%s:\n  %s", what, strings.Join(diff, "\n  "))
	}
}

// diffTree は、違うものを名前の順に並べる。
func diffTree(got, want tree) []string {
	var diff []string
	for name, data := range want {
		if g, ok := got[name]; !ok {
			diff = append(diff, name+": ない")
		} else if g != data {
			diff = append(diff, fmt.Sprintf("%s: 内容が違う（%d バイト, want %d バイト）", name, len(g), len(data)))
		}
	}
	for name := range got {
		if _, ok := want[name]; !ok {
			diff = append(diff, name+": 余分")
		}
	}
	slices.Sort(diff)
	return diff
}

// expectNoTemp は、作業用フォルダーが残っていないことを確かめる。
func expectNoTemp(t testing.TB, repo string) {
	t.Helper()
	if exists(t, filepath.Join(repo, ".mvksync")) {
		t.Errorf(".mvksync/ が残っている: %v", slices.Sorted(maps.Keys(readTree(t, repo, "markview"))))
	}
}

// exists は、path があるかを返す。
func exists(t testing.TB, path string) bool {
	t.Helper()
	_, err := os.Lstat(path)
	if err != nil && !os.IsNotExist(err) {
		t.Fatalf("有無を調べられない: %v", err)
	}
	return err == nil
}

// writeTree は、files を dir の下に書く。
func writeTree(t testing.TB, dir string, files map[string][]byte) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, data := range files {
		writeFile(t, filepath.Join(dir, filepath.FromSlash(name)), data)
	}
}

// writeFile は、フォルダーを作ってからファイルを書く。
func writeFile(t testing.TB, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// readFile は、ファイルを読む。
func readFile(t testing.TB, elem ...string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(elem...))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// golden は、期待する文のファイルを読む。
func golden(t testing.TB, name string) string {
	t.Helper()
	return strings.ReplaceAll(readFile(t, "testdata", name), "\r\n", "\n")
}

// stateContext は、reached が真になった時点で取り消しを返す context.Context。
// 決めた時点で中断した状態を、待ち時間に頼らずに作る。
type stateContext struct {
	context.Context
	cancel  context.CancelFunc
	reached func() bool
}

func newStateContext(t testing.TB, reached func() bool) *stateContext {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	return &stateContext{ctx, cancel, reached}
}

func (c *stateContext) check() {
	if c.Context.Err() == nil && c.reached() {
		c.cancel()
	}
}

func (c *stateContext) Done() <-chan struct{} { c.check(); return c.Context.Done() }
func (c *stateContext) Err() error            { c.check(); return c.Context.Err() }
