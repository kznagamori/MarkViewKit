package browser

import "testing"

// ページ内リンクを押すと、移動先が表示領域の上端に来ることを確かめる。
func TestT134_InPageLinkShowsTarget(t *testing.T) { runChecks(t, "T-134") }

// 移動先がないページ内リンクが、onMissingAnchor だけに伝わることを確かめる。
func TestT135_MissingAnchorIsReported(t *testing.T) { runChecks(t, "T-135") }

// そのほかのリンクが、書かれたとおりに onLink へ渡され、画面が移らないことを確かめる。
func TestT136_OtherLinksGoToHostAsWritten(t *testing.T) { runChecks(t, "T-136") }

// 左ボタン以外でリンクを押しても、何も起こらないことを確かめる。
func TestT137_NonLeftButtonsDoNothing(t *testing.T) { runChecks(t, "T-137") }

// Tab キーでリンクに移り、Enter キーで開けることを確かめる。
func TestT138_KeyboardOpensLinks(t *testing.T) { runChecks(t, "T-138") }

// 図を描いている途中で移動しても、移動先がずれないことを確かめる。
func TestT139_TargetStaysWhileDrawing(t *testing.T) { runChecks(t, "T-139") }
