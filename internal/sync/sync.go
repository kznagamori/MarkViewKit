// Package sync は、go_MarkView の指定版から生成ライブラリを作る（D-08〜D-17）。
//
// 今は、テストをビルドするための定義だけを持つ。処理は実装していない。
package sync

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
)

// errNotImplemented は、処理を実装していないことを示す。
var errNotImplemented = errors.New("sync: not implemented")

// 終了コード（D-08）。
const (
	ExitOK          = 0
	ExitFailed      = 1
	ExitUsage       = 2
	ExitInterrupted = 130
)

// Config は、mvksync の1回の実行に渡すもの。接続先の URL は変えられない。
type Config struct {
	Args    []string // プログラムの名前を除いた引数
	Version string   // 埋め込んだ mvksync のバージョン。空なら dev
	Dir     string   // 実行するフォルダー

	// DialContext は、ネットワークの接続を作る。nil なら通常の接続を使う。
	DialContext func(ctx context.Context, network, addr string) (net.Conn, error)
	// RootCAs は、信頼する証明書。nil なら OS のものを使う。
	RootCAs *x509.CertPool

	Plan      Plan  // 取り込みの一覧（D-12）
	Templates fs.FS // 生成ライブラリに入れるひな形（*.tmpl）

	Stdout io.Writer // 進み具合と結果
	Stderr io.Writer // 失敗の案内
}

// Main は、引数を調べて同期を行い、終了コードを返す。ctx の取り消しを中断とみなす。
func Main(ctx context.Context, cfg Config) int {
	fmt.Fprintln(cfg.Stderr, errNotImplemented)
	return ExitFailed
}

// MainWithSignals は、端末からの中断の合図を受け取れるようにして Main を呼ぶ（D-16）。
func MainWithSignals(cfg Config) int {
	return Main(context.Background(), cfg)
}

// Extract は、ソースアーカイブ（tar.gz）を dir に展開する（D-10）。
func Extract(ctx context.Context, archive io.Reader, dir string) error {
	return errNotImplemented
}

// CheckGenerated は、入れ替える前の生成結果（work フォルダー）を確かめる（D-14 の 2〜7）。
func CheckGenerated(ctx context.Context, work string) error {
	return errNotImplemented
}
