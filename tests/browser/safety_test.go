package browser

import "testing"

// 本文に書かれたコードが実行されないことを確かめる。
func TestT143_WrittenCodeDoesNotRun(t *testing.T) { runChecks(t, "T-143") }

// 外部の画像の許可がなければ、どの記法と見た目でも外部と通信しないことを確かめる。
func TestT144_NoExternalRequestWithoutPermission(t *testing.T) { runChecks(t, "T-144") }

// PlantUML の !include に書かれた URL に、許可があっても接続しないことを確かめる。
func TestT145_IncludeURLIsNotFetched(t *testing.T) { runChecks(t, "T-145") }
