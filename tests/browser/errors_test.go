package browser

import "testing"

// 確かめる内容は tests/apps/shared/web/checks/errors.js にあり、確認用アプリと共有する。

// TestT124_ErrorDetails は、エラーの種類、行、コード、詳細が、箇所ごとに正しく届くことを確かめる。
func TestT124_ErrorDetails(t *testing.T) { runChecks(t, "T-124") }

// TestT125_SourceViewIsNotError は、GitHub view で原文を表示する図を、エラーにせず、部品も待たないことを確かめる。
func TestT125_SourceViewIsNotError(t *testing.T) { runChecks(t, "T-125") }

// TestT126_FrontMatterErrors は、Front Matter のエラーが、表示される場合だけ届くことを確かめる。
func TestT126_FrontMatterErrors(t *testing.T) { runChecks(t, "T-126") }

// TestT127_BlockedImages は、読み込まなかった画像の理由と URL が、重複せずに届くことを確かめる。
func TestT127_BlockedImages(t *testing.T) { runChecks(t, "T-127") }

// TestT128_MissingRenderers は、描画部品を読み込めないと、使う箇所ごとにエラーが届き、ほかの記法は描かれることを確かめる。
func TestT128_MissingRenderers(t *testing.T) { runChecks(t, "T-128") }

// TestT129_HostExceptions は、利用アプリの関数で例外が起きても、残りの通知と次の描画が続くことを確かめる。
func TestT129_HostExceptions(t *testing.T) { runChecks(t, "T-129") }
