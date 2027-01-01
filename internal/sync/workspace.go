package sync

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

// 作業用フォルダーと、その中の名前（D-09）。
const (
	tempDir     = ".mvksync"
	lockName    = "lock"
	goTempDir   = "tmp"
	downloadDir = "download"
	sourceDir   = "source"
	workDir     = "work"
	backupDir   = "backup"
	journalFile = "journal.json"
)

// errLocked は、別の同期がロックを持っていることを示す。
var errLocked = errors.New("別の同期がロックを持っています")

// workspace は、ロックを取った作業用フォルダー。
type workspace struct {
	dir  string // .mvksync/ のパス
	lock *os.File
}

// openWorkspace は、作業用フォルダーを作り、ロックを取る。中のほかのものには触れない。
func openWorkspace(root string) (*workspace, error) {
	w := &workspace{dir: filepath.Join(root, tempDir)}
	// 別の同期が終わるところなら、フォルダーや lock が途中で消えることがあるので、試し直す。
	var permanent error
	err := retry(func() error {
		if err := os.Mkdir(w.dir, 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
			return err
		}
		if info, err := os.Lstat(w.dir); err == nil && !info.IsDir() {
			permanent = failWrite(fmt.Errorf("%s がフォルダーではありません", w.dir))
			return nil
		}
		lock, err := openLock(filepath.Join(w.dir, lockName))
		switch {
		case errors.Is(err, errLocked):
			permanent = failRunning()
			return nil
		case errors.Is(err, fs.ErrNotExist):
			return fmt.Errorf("%s が消えました", w.dir) // retry がすぐに終わらないように、別のエラーにする
		case err != nil:
			return err
		}
		w.lock = lock
		return nil
	})
	if permanent != nil {
		return nil, permanent
	}
	if err != nil {
		return nil, failWrite(err)
	}
	return w, nil
}

// path は、作業用フォルダーの中のパスを返す。
func (w *workspace) path(elem ...string) string {
	return filepath.Join(append([]string{w.dir}, elem...)...)
}

// prepare は、前回の残りを削除し、空のフォルダーを作る。復旧が済んだ後に呼ぶ。
func (w *workspace) prepare() error {
	if err := w.clean(lockName); err != nil {
		return err
	}
	for _, name := range []string{goTempDir, downloadDir, sourceDir, workDir} {
		if err := retry(func() error { return os.Mkdir(w.path(name), 0o755) }); err != nil {
			return err
		}
	}
	return nil
}

// clean は、keep のほかをすべて削除する。削除できないものがあっても、ほかは削除する。
func (w *workspace) clean(keep ...string) error {
	// 前の同期がフォルダーの削除を試みている間は、ロックを取った後でも、一時的に読めないことがある。
	var entries []os.DirEntry
	err := retry(func() (err error) {
		entries, err = os.ReadDir(w.dir)
		return err
	})
	if err != nil {
		return err
	}
	var problems []error
	for _, e := range entries {
		if !slices.Contains(keep, e.Name()) {
			problems = append(problems, retry(func() error { return os.RemoveAll(w.path(e.Name())) }))
		}
	}
	return errors.Join(problems...)
}

// release は、何も削除せずにロックを解く。
func (w *workspace) release() { _ = w.lock.Close() }
