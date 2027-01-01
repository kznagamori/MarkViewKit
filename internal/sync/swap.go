package sync

import "context"

// 入れ替える対象（D-15）。ルートからの相対パス。
const (
	TargetLibrary  = "markview"
	TargetLicenses = "THIRD-PARTY-LICENSES.txt"
	TargetGoMod    = "go.mod"
	TargetGoSum    = "go.sum"
)

// Swap は、.mvksync/work/ の生成結果を、root の今の生成物と入れ替える（D-15）。
// 手順ごとの関数を、Backup から順に呼ぶ。
type Swap struct {
	root string
}

// NewSwap は、root（リポジトリのルート）の入れ替えを用意する。
func NewSwap(root string) *Swap { return &Swap{root: root} }

// Backup は、手順 1 を行う。今ある3つのファイルを backup/ にコピーし、確定させる。
func (s *Swap) Backup(ctx context.Context) error { return errNotImplemented }

// WriteJournal は、手順 2 を行う。journal.json を書く。
func (s *Swap) WriteJournal(ctx context.Context) error { return errNotImplemented }

// MoveOldLibrary は、手順 3 の前半を行う。今ある markview/ を backup/ に移す。
func (s *Swap) MoveOldLibrary(ctx context.Context) error { return errNotImplemented }

// MoveNewLibrary は、手順 3 の後半を行う。新しい markview/ を生成先に移す。
func (s *Swap) MoveNewLibrary(ctx context.Context) error { return errNotImplemented }

// ReplaceFile は、手順 4 のうち1つのファイルを上書きする。name は TargetLibrary のほかの対象。
func (s *Swap) ReplaceFile(ctx context.Context, name string) error { return errNotImplemented }

// Commit は、手順 5 を行う。journal.json を削除し、成功を確定させる。
func (s *Swap) Commit(ctx context.Context) error { return errNotImplemented }

// Run は、手順 1〜5 を続けて行う。途中で失敗したら、元に戻してからエラーを返す。
func (s *Swap) Run(ctx context.Context) error { return errNotImplemented }

// Recover は、journal.json が残っていれば4つの対象を元に戻し、戻したかどうかを返す。
func Recover(root string) (restored bool, err error) { return false, errNotImplemented }

// RestoreTarget は、journal.json の記録に従って、1つの対象だけを元に戻す。
// journal.json は削除しない。
func RestoreTarget(root, name string) error { return errNotImplemented }
