// version は、Git の情報から、埋め込むバージョンを決めて表示する（D-04）。
//
//	go run ./scripts/version
//	go run ./scripts/version -info tests/apps/wailsv2/build/windows/info.json
//
// -info を付けると、Wails v2 の確認用アプリのプロパティ（info.json）を作る。
//
// resolveVersion と windowsVersion は、定義だけで、処理は実装していない。
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	info := flag.String("info", "", "Wails v2 の info.json を作る場所")
	flag.Parse()

	v := resolveVersion(".")
	if *info == "" {
		fmt.Println(v)
		return
	}
	if err := writeInfo(*info, v); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// resolveVersion は、dir のコミットとタグから、バージョンを決める。
func resolveVersion(dir string) string { return "dev" }

// windowsVersion は、Windows のプロパティに入れる、ファイルの版と製品バージョンを返す。
func windowsVersion(v string) (file, product string) { return "0.0.0.0", "" }

// writeInfo は、Wails v2 の CLI が読む info.json を書く。
func writeInfo(path, v string) error {
	file, product := windowsVersion(v)
	data, err := json.MarshalIndent(map[string]any{
		"fixed": map[string]string{"file_version": file},
		"info": map[string]any{"0000": map[string]string{
			"ProductVersion":  product,
			"CompanyName":     "kznagamori",
			"FileDescription": "MarkViewKit 確認用アプリ（Wails v2）",
			"LegalCopyright":  "MIT License",
			"ProductName":     "MarkViewKit 確認用アプリ",
		}},
	}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}
