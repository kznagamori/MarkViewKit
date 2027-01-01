// Package upstream は、比較用の同期元の画面（docs/specs/testing/system.md）を用意する。
//
// 取得済みのソース（task upstream）の写しに、compare/ の小さなプログラムを加えて動かす。
// プログラムは同期元のパッケージを使うので、MarkViewKit のビルドに混ざらないように .tmpl で持つ。
// インターネットには接続しない。同期元が使う Go のモジュールは、開発者のキャッシュから読む。
package upstream

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kznagamori/MarkViewKit/internal/testenv"
	"github.com/kznagamori/MarkViewKit/markview"
)

//go:embed compare/*.tmpl
var program embed.FS

// programDir は、ソースの写しの中で、プログラムを置くフォルダー。
const programDir = "scripts/mvkcompare"

var (
	hashMu sync.Mutex
	hashes = map[string]string{} // 確かめ終えたフォルダーと、そのハッシュ
)

// Dir は、生成ライブラリに記録されたタグの、取得済みのソースのフォルダー（tests/.upstream/<タグ>）を返す。
// 取得していなければ、環境が足りないものとして扱う。内容が記録したハッシュと違えば失敗にする。
func Dir(t testing.TB) string {
	t.Helper()
	tag := markview.UpstreamVersion()
	if tag == "" {
		t.Fatal("生成ライブラリに、同期元のタグの記録がない")
	}
	tests := filepath.Join(testenv.Root(t), "tests")
	dir := filepath.Join(tests, ".upstream", tag)
	if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		testenv.Missing(t, "同期元 %s のソースがない（task upstream を実行する）", tag)
	}

	data, err := os.ReadFile(filepath.Join(tests, "testdata", "upstream.json"))
	if err != nil {
		t.Fatal(err)
	}
	var recorded map[string]string
	if err := json.Unmarshal(data, &recorded); err != nil {
		t.Fatalf("upstream.json を読めない: %v", err)
	}
	hashMu.Lock()
	defer hashMu.Unlock()
	if hashes[dir] == "" {
		if hashes[dir], err = hashTree(dir); err != nil {
			t.Fatalf("同期元のソースを読めない: %v", err)
		}
	}
	if got, want := hashes[dir], recorded[tag]; got != want {
		t.Fatalf("同期元 %s のソースのハッシュ = %s、upstream.json の記録 = %q", tag, got, want)
	}
	return dir
}

// Start は、dir のソースの写しで同期元の画面を配信し、その URL（末尾の / なし）を返す。
// dir は変えない。テストの終わりに、プログラムを止めて写しを消す。
func Start(t testing.TB, dir string) string {
	t.Helper()
	work, err := os.MkdirTemp("", "mvk-upstream-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := removeAll(work); err != nil {
			t.Errorf("同期元の写しを消せない: %v", err)
		}
	})
	if err := os.CopyFS(work, os.DirFS(dir)); err != nil {
		t.Fatalf("同期元のソースを写せない: %v", err)
	}
	if err := addProgram(filepath.Join(work, filepath.FromSlash(programDir))); err != nil {
		t.Fatalf("比較用のプログラムを置けない: %v", err)
	}

	exe := filepath.Join(work, "mvkcompare.exe")
	build := exec.Command("go", "build", "-o", exe, "./"+programDir)
	build.Dir = work
	// 足りないモジュールがあっても、インターネットから取得せずに失敗させる。
	build.Env = append(os.Environ(), "GOFLAGS=-mod=readonly", "GOPROXY=off", "GOWORK=off", "GOOS=", "GOARCH=", "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("同期元の画面のプログラムをビルドできない（同期元が使う Go のモジュールは、先にキャッシュに必要）: %v\n%s", err, out)
	}

	cmd := exec.Command(exe, work)
	cmd.Dir = work
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("同期元の画面のプログラムを起動できない: %v", err)
	}
	stop := sync.OnceFunc(func() {
		_ = stdin.Close() // 標準入力が閉じると終わる。テストが途中で終わった場合も同じ
		timer := time.AfterFunc(10*time.Second, func() { _ = cmd.Process.Kill() })
		defer timer.Stop()
		_ = cmd.Wait()
	})
	t.Cleanup(stop)

	line := make(chan string, 1)
	go func() {
		text, _ := bufio.NewReader(stdout).ReadString('\n')
		line <- strings.TrimSpace(text)
	}()
	select {
	case url := <-line:
		if !regexp.MustCompile(`^http://127\.0\.0\.1:\d+$`).MatchString(url) {
			stop()
			t.Fatalf("同期元の画面の URL を読めない: %q\n%s", url, stderr.String())
		}
		return url
	case <-time.After(30 * time.Second):
		stop()
		t.Fatalf("同期元の画面の配信が始まらない\n%s", stderr.String())
	}
	return ""
}

func addProgram(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	list, err := program.ReadDir("compare")
	if err != nil {
		return err
	}
	for _, e := range list {
		data, err := program.ReadFile("compare/" + e.Name())
		if err == nil {
			err = os.WriteFile(filepath.Join(dir, strings.TrimSuffix(e.Name(), ".tmpl")), data, 0o644)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// removeAll は、フォルダーを消す。Windows では、終わった直後の実行ファイルを消せないことがあるので、上限まで繰り返す。
func removeAll(dir string) error {
	end := time.Now().Add(10 * time.Second)
	for {
		err := os.RemoveAll(dir)
		if err == nil || runtime.GOOS != "windows" || time.Now().After(end) {
			return err
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// hashTree は、dir の下のファイルの「<SHA-256>  <名前>」と改行を、名前の順に並べた一覧の SHA-256 を返す。
// 名前は dir からの / 区切りの相対パスとし、順序はバイトの順とする。
// scripts/upstream の hashTree と同じ計算にする。
func hashTree(dir string) (string, error) {
	var lines []string // 名前の順に並べるため、名前を先に置く
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("ふつうのファイルではない: %s", p)
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		lines = append(lines, fmt.Sprintf("%s\x00%x", filepath.ToSlash(rel), sha256.Sum256(data)))
		return nil
	})
	if err != nil {
		return "", err
	}
	slices.Sort(lines)
	h := sha256.New()
	for _, l := range lines {
		name, sum, _ := strings.Cut(l, "\x00")
		fmt.Fprintf(h, "%s  %s\n", sum, name)
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
