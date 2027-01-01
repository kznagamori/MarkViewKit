package sync

import (
	"os"
	"syscall"
)

// errSharingViolation は、ほかのプログラムが共有なしで開いていることを示す ERROR_SHARING_VIOLATION。
const errSharingViolation = syscall.Errno(32)

// openLock は、path を共有なしで開く。別の同期が開いていれば errLocked を返す。
func openLock(path string) (*os.File, error) {
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	h, err := syscall.CreateFile(name, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil,
		syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	switch err {
	case nil:
		return os.NewFile(uintptr(h), path), nil
	case errSharingViolation:
		return nil, errLocked
	}
	return nil, &os.PathError{Op: "open", Path: path, Err: err}
}

// remove は、ロックを解いてから、lock とフォルダーを削除する（D-09）。
// その間に別の同期が lock を開いていれば削除できないが、その同期が片付けるので、そのままにする。
func (w *workspace) remove() {
	_ = w.lock.Close()
	if os.Remove(w.path(lockName)) == nil {
		_ = os.Remove(w.dir)
	}
}
