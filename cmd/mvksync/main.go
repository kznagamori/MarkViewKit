// mvksync は、go_MarkView の指定版から生成ライブラリを作るツール（D-08）。
//
//	go run ./cmd/mvksync -tag v1.2.0
package main

import (
	"fmt"
	"os"

	"github.com/kznagamori/MarkViewKit/internal/sync"
)

// version は、ビルドのときに -ldflags "-X main.version=<値>" で埋め込む（D-04）。
var version string

func main() {
	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(sync.ExitFailed)
	}
	os.Exit(sync.MainWithSignals(sync.Config{
		Args:      os.Args[1:],
		Version:   version,
		Dir:       dir,
		Plan:      sync.DefaultPlan(),
		Templates: sync.DefaultTemplates(),
		Stdout:    os.Stdout,
		Stderr:    os.Stderr,
	}))
}
