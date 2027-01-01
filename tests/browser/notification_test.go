package browser

import "testing"

// 確かめる内容は tests/apps/shared/web/checks/notification.js にあり、確認用アプリと共有する。

// TestT119_ErrorsThenSingleComplete は、エラーを1件ずつ通知し、すべて終わってから完了を1回だけ通知することを確かめる。
func TestT119_ErrorsThenSingleComplete(t *testing.T) { runChecks(t, "T-119") }

// TestT120_NextRequestStopsPrevious は、次の描画を依頼すると、前の依頼の通知が届かなくなることを確かめる。
func TestT120_NextRequestStopsPrevious(t *testing.T) { runChecks(t, "T-120") }

// TestT121_RemovedAreaStopsEvents は、表示領域を取り除いた後に、通知が届かないことを確かめる。
func TestT121_RemovedAreaStopsEvents(t *testing.T) { runChecks(t, "T-121") }

// TestT122_FailedRequestKeepsPrevious は、次の変換や iframe の用意に失敗しても、前の描画と通知が続くことを確かめる。
func TestT122_FailedRequestKeepsPrevious(t *testing.T) { runChecks(t, "T-122") }

// TestT123_SwitchesInOneStep は、白い画面や書式のない本文を見せずに、次の本文に1回で切り替わることを確かめる。
func TestT123_SwitchesInOneStep(t *testing.T) { runChecks(t, "T-123") }

// TestT130_CompletesWithoutDiagrams は、図、数式、画像がない文書でも、本文が表示された後に完了が1回届くことを確かめる。
func TestT130_CompletesWithoutDiagrams(t *testing.T) { runChecks(t, "T-130") }

// TestT131_CompletesDespiteHangingResources は、応答しない画像やフォントがあっても、3秒で完了が届くことを確かめる。
func TestT131_CompletesDespiteHangingResources(t *testing.T) { runChecks(t, "T-131") }

// TestT132_StopsEndlessMermaid は、終わらない Mermaid の図を10秒で打ち切り、次の図を描くことを確かめる。
func TestT132_StopsEndlessMermaid(t *testing.T) { runChecks(t, "T-132") }

// TestT133_StopsSilentPlantUML は、応答しない PlantUML の処理系を打ち切り、完了が届くことを確かめる。
func TestT133_StopsSilentPlantUML(t *testing.T) { runChecks(t, "T-133") }
