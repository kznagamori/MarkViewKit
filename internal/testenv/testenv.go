// Package testenv は、環境が足りない場合の扱いと、リポジトリの場所を、テストで共有する。
// 生成ライブラリと mvksync からは使わない。
package testenv

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// Missing は、環境が足りないことを扱う。手元では理由を表示してスキップし、
// GitHub Actions では失敗にする（Q-93）。
func Missing(t testing.TB, format string, args ...any) {
	t.Helper()
	if os.Getenv("GITHUB_ACTIONS") == "true" {
		t.Fatalf("環境が足りない: "+format, args...)
	}
	t.Skipf("環境が足りない: "+format, args...)
}

// Root は、リポジトリのルートの絶対パスを返す。
func Root(t testing.TB) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("ソースの場所が分からない")
	}
	root := filepath.Dir(filepath.Dir(filepath.Dir(file)))
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("リポジトリのルートが見つからない: %v", err)
	}
	return root
}

// Symlink は、シンボリックリンクを作る。権限がなければ Missing とする。
func Symlink(t testing.TB, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		if runtime.GOOS == "windows" {
			Missing(t, "シンボリックリンクを作れない（開発者モードか管理者の権限が必要）: %v", err)
		}
		t.Fatal(err)
	}
}
