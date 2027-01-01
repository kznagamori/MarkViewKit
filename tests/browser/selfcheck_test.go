package browser

import "testing"

// TestHarness は、テストの実行環境そのものを確かめる。生成ライブラリの実装によらず、成功しなければならない。
func TestHarness(t *testing.T) { runChecks(t, "T-00") }
