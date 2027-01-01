package sync

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	gosync "sync"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kznagamori/MarkViewKit/internal/testenv"
)

// holdOpen は、ファイルを共有なしで開き、名前の変更と削除をできなくする。
// 返した関数で閉じる。テストの終わりにも閉じる。
func holdOpen(t testing.TB, path string) (release func()) {
	t.Helper()
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	h, err := syscall.CreateFile(name, syscall.GENERIC_READ, 0, nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatalf("ファイルを開けない: %v", err)
	}
	release = gosync.OnceFunc(func() { _ = syscall.CloseHandle(h) })
	t.Cleanup(release)
	return release
}

// requireLockable は、macOS と Linux だけで必要な確認。共有なしで開くのに権限は要らない。
func requireLockable(testing.TB) {}

// blockSwap は、今の markview/ を移せないようにする。
func blockSwap(t testing.TB, repo string) (release func()) {
	t.Helper()
	return holdOpen(t, filepath.Join(repo, "markview", "markview.go"))
}

// blockRestore は、入れ替えの途中の状態から、元に戻せないようにする。
func blockRestore(t testing.TB, repo string) (release func()) {
	t.Helper()
	return blockSwap(t, repo)
}

// makeUndeletable は、dir の中に、削除できないファイルを作る。
func makeUndeletable(t testing.TB, dir string) (release func()) {
	t.Helper()
	path := filepath.Join(dir, "locked.txt")
	writeFile(t, path, []byte("locked"))
	return holdOpen(t, path)
}

var generateConsoleCtrlEvent = syscall.NewLazyDLL("kernel32.dll").NewProc("GenerateConsoleCtrlEvent")

// interrupts は、子プロセスに送る中断の合図。
var interrupts = []struct {
	name string
	send func(*os.Process) error
}{
	{"Ctrl+Break", func(p *os.Process) error {
		if r, _, err := generateConsoleCtrlEvent.Call(syscall.CTRL_BREAK_EVENT, uintptr(p.Pid)); r == 0 {
			return err
		}
		return nil
	}},
}

// ownGroup は、子プロセスだけに合図を送れるように、新しいプロセスのグループで起動させる。
func ownGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP}
}

// requireConsole は、合図を送るためのコンソールがあることを確かめる。
func requireConsole(t testing.TB) {
	t.Helper()
	r, _, err := syscall.NewLazyDLL("kernel32.dll").NewProc("GetConsoleCP").Call()
	if r == 0 {
		testenv.Missing(t, "Ctrl+Break を送るためのコンソールがない: %v", err)
	}
}

// watchProcess は、pid のプロセスが今も動いているかを返す関数を作る。
func watchProcess(t testing.TB, pid int) (running func() bool) {
	t.Helper()
	h, err := syscall.OpenProcess(syscall.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		t.Fatalf("プロセス %d を開けない: %v", pid, err)
	}
	t.Cleanup(func() { _ = syscall.CloseHandle(h) })
	return func() bool {
		event, err := syscall.WaitForSingleObject(h, 0)
		if err != nil {
			t.Errorf("プロセス %d の状態が分からない: %v", pid, err)
		}
		return event != syscall.WAIT_OBJECT_0
	}
}

// T-26（Windows だけの行）: 入れ替えを始めるときに、markview/ の中のファイルが開かれていても、
// 0.5秒後に閉じられれば、試し直して成功することを、仮の時計で確かめる。
func TestT26_SwapRetriesWhileFileIsOpen(t *testing.T) {
	repo := prepareSwap(t, true)
	release := blockSwap(t, repo)
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		time.AfterFunc(500*time.Millisecond, release)
		if err := NewSwap(repo).Run(context.Background()); err != nil {
			t.Errorf("入れ替えに失敗した: %v", err)
		}
		// 0.2秒おきに最大10回まで試すので、閉じる前には終わらず、2秒より長くはかからない。
		if d := time.Since(start); d < 500*time.Millisecond || d > 2*time.Second {
			t.Errorf("かかった時間 = %v, want 0.5秒以上、2秒以下", d)
		}
	})
	expectTree(t, "4つの対象が新しい内容ではない", readTargets(t, repo), newSwapTargets())
}
