package browser

import "testing"

// 描画しても、表示領域の外の見た目と動作が変わらないことを確かめる。
func TestT140_HostPageIsUnchanged(t *testing.T) { runChecks(t, "T-140") }

// Light の画面の中で、表示領域の全体だけが Dark になることを確かめる。
func TestT141_DarkAreaInLightPage(t *testing.T) { runChecks(t, "T-141") }

// 本文で押されたキーが利用アプリに1回だけ伝わり、既定の動作を止められることを確かめる。
func TestT142_KeysReachHostOnce(t *testing.T) { runChecks(t, "T-142") }

// 別の表示領域に描画すると、前の表示領域の本文と通知がなくなることを確かめる。
func TestT160_AnotherAreaReplacesPrevious(t *testing.T) { runChecks(t, "T-160") }

// 描画し直しても、フォーカスの場所が保たれることを確かめる。
func TestT161_FocusSurvivesRedraw(t *testing.T) { runChecks(t, "T-161") }

// ファイルを本文にドロップしても、画面が移らないことを確かめる。
func TestT162_DroppedFileDoesNotNavigate(t *testing.T) { runChecks(t, "T-162") }
