//go:build realsync

package browser

import (
	"os"
	"testing"

	"github.com/kznagamori/MarkViewKit/markview"
)

// T-150 のために、tests/apptest/change_test.go が起動した同期元の画面の URL を渡す環境変数。
const (
	changedURL  = "MVK_T150_CHANGED_URL"  // 変更したソース
	originalURL = "MVK_T150_ORIGINAL_URL" // 変更する前のソース
)

// TestT150_InSyncedCopy は、変更したソースから同期したリポジトリの写しの中で、表示を確かめる。
// tests/apptest の TestT150_ChangedSourceAppears だけが実行する。
func TestT150_InSyncedCopy(t *testing.T) {
	changed, original := os.Getenv(changedURL), os.Getenv(originalURL)
	if changed == "" || original == "" {
		t.Fatalf("%s と %s がない（task test:sync から実行する）", changedURL, originalURL)
	}
	if got, want := markview.UpstreamVersion(), "v1.3.0-rc.1"; got != want {
		t.Errorf("UpstreamVersion() = %q、期待する値 = %q", got, want)
	}
	runComparison(t, "T-150", changed, func(part string) bool { return part == "変更した同期元" })
	runComparison(t, "T-150", original, func(part string) bool { return part == "元の同期元" })
}
