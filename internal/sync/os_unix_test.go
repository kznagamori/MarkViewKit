//go:build !windows

package sync

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	gosync "sync"
	"syscall"
	"testing"

	"github.com/kznagamori/MarkViewKit/internal/testenv"
)

// requireLockable は、書き込みの権限を外して、失敗を起こせることを確かめる。
func requireLockable(t testing.TB) {
	t.Helper()
	if os.Geteuid() == 0 {
		testenv.Missing(t, "管理者で実行しているため、書き込みの権限を外しても書き込める")
	}
}

// lockDir は、フォルダーの書き込みの権限を外す。返した関数で戻す。テストの終わりにも戻す。
func lockDir(t testing.TB, dir string) (release func()) {
	t.Helper()
	requireLockable(t)
	release = gosync.OnceFunc(func() { _ = os.Chmod(dir, 0o755) })
	t.Cleanup(release)
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	return release
}

// blockSwap は、今の markview/ を移せないようにする。
func blockSwap(t testing.TB, repo string) (release func()) {
	t.Helper()
	return lockDir(t, filepath.Join(repo, "markview"))
}

// blockRestore は、入れ替えの途中の状態から、元に戻せないようにする。
func blockRestore(t testing.TB, repo string) (release func()) {
	t.Helper()
	return lockDir(t, repo)
}

// makeUndeletable は、dir の中に、削除できないファイルを作る。
func makeUndeletable(t testing.TB, dir string) (release func()) {
	t.Helper()
	writeFile(t, filepath.Join(dir, "locked.txt"), []byte("locked"))
	return lockDir(t, dir)
}

// interrupts は、子プロセスに送る中断の合図。
var interrupts = []struct {
	name string
	send func(*os.Process) error
}{
	{"SIGINT", func(p *os.Process) error { return p.Signal(syscall.SIGINT) }},
	{"SIGTERM", func(p *os.Process) error { return p.Signal(syscall.SIGTERM) }},
}

// ownGroup は、合図がテスト自体に届かないように、新しいプロセスのグループで起動させる。
func ownGroup(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }

// requireConsole は、Windows だけで必要な確認。合図を送るのにコンソールは要らない。
func requireConsole(testing.TB) {}

// watchProcess は、pid のプロセスが今も動いているかを返す関数を作る。
// 終わった後、親が片付けるのを待っているもの（ゾンビ）は、動いていないとみなす。
func watchProcess(t testing.TB, pid int) (running func() bool) {
	return func() bool {
		if err := syscall.Kill(pid, 0); errors.Is(err, syscall.ESRCH) {
			return false
		}
		out, err := exec.Command("ps", "-o", "stat=", "-p", strconv.Itoa(pid)).Output()
		stat := strings.TrimSpace(string(out))
		var exit *exec.ExitError
		if err != nil && !errors.As(err, &exit) {
			t.Errorf("プロセス %d の状態が分からない: %v", pid, err)
		}
		return stat != "" && !strings.HasPrefix(stat, "Z")
	}
}
