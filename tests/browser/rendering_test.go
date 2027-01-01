package browser

import "testing"

// 確かめる内容は tests/apps/shared/web/checks/rendering.js に書く。T-103 はアプリだけで行う。

// TestT102_SettingsAreApplied は、渡した設定が表示に反映され、不正な値がほかの設定に影響しないことを確かめる。
func TestT102_SettingsAreApplied(t *testing.T) { runChecks(t, "T-102") }

// TestT104_OneSettingChangesOnlyItself は、1項目だけを変えると、ほかの表示が変わらないことを確かめる。
func TestT104_OneSettingChangesOnlyItself(t *testing.T) { runChecks(t, "T-104") }

// TestT107_NoOperationParts は、操作部品がなく、残す操作は使えることを確かめる。同期元の画面を対照にする。
func TestT107_NoOperationParts(t *testing.T) { runChecksWith(t, "T-107", upstreamURL(t)) }

// TestT108_ErrorsStayInPlace は、描けない図と数式の場所にエラーを表示し、ほかの部分を表示することを確かめる。
func TestT108_ErrorsStayInPlace(t *testing.T) { runChecks(t, "T-108") }

// TestT109_TwoWindowsDoNotMix は、1つの Kit を使う2つのウィンドウで、表示と通知が混ざらないことを確かめる。
func TestT109_TwoWindowsDoNotMix(t *testing.T) { runChecks(t, "T-109") }

// TestT110_ScrollPosition は、描画し直すと先頭を表示し、指定すれば位置を保つことを確かめる。
func TestT110_ScrollPosition(t *testing.T) { runChecks(t, "T-110") }

// TestT111_GitHubViewKeepsSettings は、GitHub view を切り替えても、個別の設定が戻ることを確かめる。
func TestT111_GitHubViewKeepsSettings(t *testing.T) { runChecks(t, "T-111") }

// TestT112_ShowRendersWithoutNetwork は、show だけで4種類の記法をネットワークなしで描画することと、戻り値を確かめる。
func TestT112_ShowRendersWithoutNetwork(t *testing.T) { runChecks(t, "T-112") }
