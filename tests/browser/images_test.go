package browser

import (
	"path/filepath"
	"testing"

	"github.com/kznagamori/MarkViewKit/internal/testenv"
)

// 確かめる内容は tests/apps/shared/web/checks/images.js に書く。T-116 はアプリ（Windows）だけで行う。

// TestT113_LocalImagesFollowPermission は、ローカル画像を、許可に合わせて表示することを確かめる。
func TestT113_LocalImagesFollowPermission(t *testing.T) {
	// 画面の側からはスキップできないので、リンクを作る権限を先に調べる。
	dir := t.TempDir()
	testenv.Symlink(t, filepath.Join(dir, "target.png"), filepath.Join(dir, "link.png"))
	runChecks(t, "T-113")
}

// TestT114_RewrittenImageIsReloaded は、画像を書き換えると、新しい内容を表示することを確かめる。
func TestT114_RewrittenImageIsReloaded(t *testing.T) { runChecks(t, "T-114") }

// TestT115_PictureCandidates は、<picture> の読み込める候補を、テーマに合わせて表示することを確かめる。
func TestT115_PictureCandidates(t *testing.T) { runChecks(t, "T-115") }

// TestT117_ExternalImagesAreBlocked は、許可がなければ外部の画像を読み込まず、ほかの部分を表示することを確かめる。
func TestT117_ExternalImagesAreBlocked(t *testing.T) { runChecks(t, "T-117") }

// TestT118_ExternalImagesAreLoaded は、許可があれば外部の画像を表示し、書かれた場所だけに接続することを確かめる。
func TestT118_ExternalImagesAreLoaded(t *testing.T) { runChecks(t, "T-118") }
