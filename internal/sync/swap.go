package sync

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// 入れ替える対象（D-15）。ルートからの相対パス。
const (
	TargetLibrary  = "markview"
	TargetLicenses = "THIRD-PARTY-LICENSES.txt"
	TargetGoMod    = "go.mod"
	TargetGoSum    = "go.sum"
)

// targetFiles は、入れ替える対象のうちのファイル。上書きする順に並べる。
var targetFiles = []string{TargetLicenses, TargetGoMod, TargetGoSum}

// journal は、入れ替えの途中であることを示す journal.json の内容。
type journal struct {
	Existed map[string]bool `json:"existed"` // 対象ごとの、入れ替える前にあったかどうか
}

// Swap は、.mvksync/work/ の生成結果を、root の今の生成物と入れ替える（D-15）。
// 手順ごとの関数を、Backup から順に呼ぶ。
type Swap struct {
	root string
}

// NewSwap は、root（リポジトリのルート）の入れ替えを用意する。
func NewSwap(root string) *Swap { return &Swap{root: root} }

// temp は、作業用フォルダーの中のパスを返す。
func (s *Swap) temp(elem ...string) string {
	return filepath.Join(append([]string{s.root, tempDir}, elem...)...)
}

// Backup は、手順 1 を行う。今ある3つのファイルを backup/ にコピーし、確定させる。
func (s *Swap) Backup(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.MkdirAll(s.temp(backupDir), 0o755); err != nil {
		return err
	}
	for _, name := range targetFiles {
		err := copyFile(s.temp(backupDir, name), filepath.Join(s.root, name))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	if err := syncDir(s.temp(backupDir)); err != nil {
		return err
	}
	return syncTree(ctx, s.temp(workDir))
}

// WriteJournal は、手順 2 を行う。journal.json を書く。
func (s *Swap) WriteJournal(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	j := journal{Existed: map[string]bool{}}
	for _, name := range append([]string{TargetLibrary}, targetFiles...) {
		found, err := pathExists(filepath.Join(s.root, name))
		if err != nil {
			return err
		}
		j.Existed[name] = found
	}
	data, err := json.MarshalIndent(j, "", "  ")
	if err != nil {
		return err
	}
	temporary := s.temp(journalFile + ".new")
	if err := writeSynced(temporary, func(w io.Writer) error { _, err := w.Write(append(data, '\n')); return err }); err != nil {
		return err
	}
	if err := rename(temporary, s.temp(journalFile)); err != nil {
		return err
	}
	return syncDir(s.temp())
}

// MoveOldLibrary は、手順 3 の前半を行う。今ある markview/ を backup/ に移す。
func (s *Swap) MoveOldLibrary(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	current := filepath.Join(s.root, TargetLibrary)
	if found, err := pathExists(current); err != nil || !found {
		return err
	}
	return rename(current, s.temp(backupDir, TargetLibrary))
}

// MoveNewLibrary は、手順 3 の後半を行う。新しい markview/ を生成先に移す。
func (s *Swap) MoveNewLibrary(ctx context.Context) error {
	return s.ReplaceFile(ctx, TargetLibrary)
}

// ReplaceFile は、手順 4 のうち1つのファイルを上書きする。name は TargetLibrary のほかの対象。
func (s *Swap) ReplaceFile(ctx context.Context, name string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return rename(s.temp(workDir, name), filepath.Join(s.root, name))
}

// Commit は、手順 5 を行う。journal.json を削除し、成功を確定させる。
func (s *Swap) Commit(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	// 名前の変更より先に、記録の削除だけが確定しないようにする。
	if err := syncDir(s.root); err != nil {
		return err
	}
	return retry(func() error { return os.Remove(s.temp(journalFile)) })
}

// Run は、手順 1〜5 を続けて行う。途中で失敗したら、元に戻してからエラーを返す。
// 元に戻せなかった場合は、そのことを示す失敗を返す。
func (s *Swap) Run(ctx context.Context) error {
	steps := []func(context.Context) error{s.Backup, s.WriteJournal, s.MoveOldLibrary, s.MoveNewLibrary}
	for _, name := range targetFiles {
		steps = append(steps, func(ctx context.Context) error { return s.ReplaceFile(ctx, name) })
	}
	for _, step := range append(steps, s.Commit) {
		if err := step(ctx); err != nil {
			if _, restoreErr := Recover(s.root); restoreErr != nil {
				return failUnrestored(err, restoreErr)
			}
			return err
		}
	}
	return nil
}

// Recover は、journal.json が残っていれば4つの対象を元に戻し、戻したかどうかを返す。
// 戻せない対象があっても、ほかの対象は戻す。
func Recover(root string) (restored bool, err error) {
	s := NewSwap(root)
	found, err := pathExists(s.temp(journalFile))
	if err != nil || !found {
		return false, err
	}
	var problems []error
	for _, name := range append([]string{TargetLibrary}, targetFiles...) {
		problems = append(problems, RestoreTarget(root, name))
	}
	if err := errors.Join(problems...); err != nil {
		return false, err
	}
	if err := syncDir(root); err != nil {
		return false, err
	}
	if err := retry(func() error { return os.Remove(s.temp(journalFile)) }); err != nil {
		return false, err
	}
	return true, nil
}

// RestoreTarget は、journal.json の記録に従って、1つの対象だけを元に戻す。
// journal.json は削除しない。
func RestoreTarget(root, name string) error {
	s := NewSwap(root)
	data, err := os.ReadFile(s.temp(journalFile))
	if err != nil {
		return err
	}
	var j journal
	if err := json.Unmarshal(data, &j); err != nil {
		return fmt.Errorf("%s を読めません: %w", journalFile, err)
	}
	existed, ok := j.Existed[name]
	if !ok {
		return fmt.Errorf("%s に %s の記録がありません", journalFile, name)
	}
	current, backup := filepath.Join(root, name), s.temp(backupDir, name)
	if !existed {
		return s.discard(current)
	}
	found, err := pathExists(backup)
	if err != nil {
		return err
	}
	if name == TargetLibrary {
		if !found { // まだ移していないか、もう戻した
			return nil
		}
		if err := s.discard(current); err != nil {
			return err
		}
		return rename(backup, current)
	}
	// ファイルは、ない時点ができないように、上書きで戻す。
	temporary := s.temp("restore-" + name)
	if err := copyFile(temporary, backup); err != nil {
		return err
	}
	return rename(temporary, current)
}

// discard は、path を作業用フォルダーの中へ移して除く。中身は、作業用フォルダーと一緒に削除する。
// 途中まで削除した状態ができないように、削除ではなく名前の変更を使う。
func (s *Swap) discard(path string) error {
	if found, err := pathExists(path); err != nil || !found {
		return err
	}
	dir, err := os.MkdirTemp(s.temp(), "discard-")
	if err != nil {
		return err
	}
	return rename(path, filepath.Join(dir, filepath.Base(path)))
}

// ---- ファイルの操作 ----

// 名前の変更と削除を試す回数と間隔（D-15）。
const (
	retryCount    = 10
	retryInterval = 200 * time.Millisecond
)

// retry は、ほかのプログラムがファイルを使っている場合に備えて、op を決めた回数まで試す。
// 対象がない場合は、待っても変わらないので、すぐに返す。
func retry(op func() error) error {
	for i := 1; ; i++ {
		err := op()
		if err == nil || i == retryCount || errors.Is(err, fs.ErrNotExist) {
			return err
		}
		time.Sleep(retryInterval)
	}
}

func rename(from, to string) error { return retry(func() error { return os.Rename(from, to) }) }

// pathExists は、path があるかを返す。
func pathExists(path string) (bool, error) {
	_, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

// writeSynced は、ファイルを書き、ディスクに確定させる。
func writeSynced(path string, write func(io.Writer) error) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := errors.Join(write(f), f.Sync()); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// copyFile は、from を to にコピーし、ディスクに確定させる。
func copyFile(to, from string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	return writeSynced(to, func(w io.Writer) error { _, err := io.Copy(w, in); return err })
}

// syncTree は、dir の下のすべてを、ディスクに確定させる。
func syncTree(ctx context.Context, dir string) error {
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if d.IsDir() {
			return syncDir(path)
		}
		f, err := os.OpenFile(path, os.O_RDWR, 0) // Windows では、書き込みの権限が要る
		if err != nil {
			return err
		}
		if err := f.Sync(); err != nil {
			_ = f.Close()
			return err
		}
		return f.Close()
	})
}

// syncDir は、フォルダーの中の名前の変更を、ディスクに確定させる。Windows には、この操作がない。
func syncDir(dir string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	f, err := os.Open(dir)
	if err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}
