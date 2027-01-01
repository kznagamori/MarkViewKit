// copyicons は、assets/ のアイコンを、確認用アプリの決まった場所に写す（D-05）。
//
//	go run ./scripts/copyicons
//	go run ./scripts/copyicons -icns <アプリの中の icns の場所>
//
// リポジトリのルートで実行する。-icns は、macOS で Wails v2 のアプリをビルドした後に、
// アプリの中のアイコンを assets/icon.icns に置き換える。
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

// targets は、写す元（assets/ の中）と写す先（tests/apps/ の中）。
var targets = [][2]string{
	{"icon.png", "shared/web/icon.png"}, // About の表示
	{"icon.png", "wailsv3/appicon.png"}, // Linux のウィンドウ
	{"icon.ico", "wailsv3/icon.ico"},
	{"icon.png", "wailsv2/appicon.png"},
	{"icon.png", "wailsv2/build/appicon.png"}, // Wails v2 の CLI が読む場所
	{"icon.ico", "wailsv2/build/windows/icon.ico"},
}

func main() {
	icns := flag.String("icns", "", "置き換える icns の場所")
	flag.Parse()
	if err := run(".", *icns); err != nil {
		fmt.Fprintln(os.Stderr, "アイコンを写せない:", err)
		os.Exit(1)
	}
}

func run(root, icns string) error {
	assets := filepath.Join(root, "assets")
	if icns != "" {
		// ない場所に書くと、置き換えたつもりになるため、先にあることを確かめる。
		if _, err := os.Stat(icns); err != nil {
			return err
		}
		return copyFile(filepath.Join(assets, "icon.icns"), icns)
	}
	for _, t := range targets {
		if err := copyFile(filepath.Join(assets, t[0]), filepath.Join(root, "tests", "apps", filepath.FromSlash(t[1]))); err != nil {
			return err
		}
	}
	return nil
}

func copyFile(from, to string) error {
	data, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	return os.WriteFile(to, data, 0o644)
}
