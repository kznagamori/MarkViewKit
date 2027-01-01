//go:build !windows

package sync

import (
	"errors"
	"os"
	"syscall"
)

// openLock は、path を開いて flock でロックする。別の同期がロックしていれば errLocked を返す。
func openLock(path string) (*os.File, error) {
	for {
		f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
		if err != nil {
			return nil, err
		}
		if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
			_ = f.Close()
			if errors.Is(err, syscall.EWOULDBLOCK) {
				return nil, errLocked
			}
			return nil, &os.PathError{Op: "flock", Path: path, Err: err}
		}
		// 開いた後に前の同期が削除していれば、同じ場所の新しいファイルを開き直す。
		opened, err := f.Stat()
		if err == nil {
			if current, statErr := os.Lstat(path); statErr == nil && os.SameFile(opened, current) {
				return f, nil
			}
		}
		_ = f.Close()
		if err != nil {
			return nil, err
		}
	}
}

// remove は、ロックを持ったまま、lock とフォルダーを削除してから閉じる（D-09）。
// 削除した後に別の同期が新しい lock を作っていれば、フォルダーは空ではないので残る。
func (w *workspace) remove() {
	if os.Remove(w.path(lockName)) == nil {
		_ = os.Remove(w.dir)
	}
	_ = w.lock.Close()
}
