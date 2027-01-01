//go:build !windows

package sync

import (
	"errors"
	"os/exec"
	"syscall"
	"time"
)

// processTree は、起動したプロセスと、その子孫。プロセスグループでまとめる。
type processTree struct {
	group int
}

// startTree は、cmd を新しいプロセスグループで起動する。端末の Ctrl+C は、mvksync だけが受け取る。
func startTree(cmd *exec.Cmd) (*processTree, error) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return &processTree{group: cmd.Process.Pid}, nil
}

// stop は、プロセスをすべて止め、終わるまで待つ。起動したプロセスの Wait は、呼ぶ側が並行して行う。
func (t *processTree) stop() {
	// 終了の途中のプロセスだけが残ると EPERM になる OS があるので、ESRCH になるまで繰り返す。
	for deadline := time.Now().Add(stopLimit); time.Now().Before(deadline); time.Sleep(stopInterval) {
		if errors.Is(syscall.Kill(-t.group, syscall.SIGKILL), syscall.ESRCH) {
			return
		}
	}
}

// close は、何もしない。Windows だけで、ハンドルを閉じる必要がある。
func (t *processTree) close() {}
