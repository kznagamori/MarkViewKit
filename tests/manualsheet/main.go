// manualsheet は、システムテスト（手動）か E2E テスト（手動）の仕様書から、テスト仕様と
// 結果を記録するエクセルファイルを作り、tests/results/ に出力する。
// 同じ名前のファイルは上書きしない。
//
//	go -C tests run ./manualsheet
//	go -C tests run ./manualsheet -kind e2e
//	go -C tests run ./manualsheet -kind e2e -version v0.1.0-rc.1
//
// -kind を省略すると、システムテスト（system）になる。
// -version を省略すると、HEAD のタグ、タグがなければコミットを、ソフトウェアバージョンにする。
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	kindName := flag.String("kind", "system", "テストの種類（system か e2e）")
	version := flag.String("version", "", "ソフトウェアバージョン（省略すると Git から決める）")
	flag.Parse()
	if flag.NArg() > 0 {
		fmt.Fprintln(os.Stderr, "余分な引数があります:", strings.Join(flag.Args(), " "))
		os.Exit(2)
	}
	kind, ok := kinds[*kindName]
	if !ok {
		fmt.Fprintf(os.Stderr, "-kind は system か e2e を指定してください: %q\n", *kindName)
		os.Exit(2)
	}
	if err := run(kind, *version); err != nil {
		fmt.Fprintln(os.Stderr, "エクセルファイルを作れませんでした:", err)
		os.Exit(1)
	}
}

func run(kind testKind, version string) error {
	root, err := findRoot(kind.Spec)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(kind.Spec)))
	if err != nil {
		return err
	}
	tests, err := parseSpec(string(data))
	if err != nil {
		return fmt.Errorf("%s: %w", kind.Spec, err)
	}

	now := time.Now()
	commit := gitCommit(root)
	if version == "" {
		version = gitVersion(root, commit)
	}
	book, err := buildWorkbook(kind, tests, bookInfo{Version: version, Commit: commit, Created: now})
	if err != nil {
		return err
	}
	defer book.Close()

	name := version
	if name == "" {
		name = now.Format("20060102")
	}
	path, err := writeNew(filepath.Join(root, "tests", "results"),
		kind.FilePrefix+safeName(name), ".xlsx",
		func(w io.Writer) error { return book.Write(w) })
	if err != nil {
		return err
	}
	fmt.Println(path)
	return nil
}

// findRoot は、今のフォルダーから上にたどり、仕様書のあるリポジトリのルートを返す。
func findRoot(specPath string) (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(specPath))); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("%s が見つかりません。リポジトリの中で実行してください", specPath)
		}
		dir = parent
	}
}

func git(dir string, args ...string) (string, error) {
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).Output()
	return strings.TrimSpace(string(out)), err
}

// gitCommit は、HEAD のコミットを返す。未コミットの変更があれば -dirty を付ける。
// Git を使えない場合は、空の文字列を返す。
func gitCommit(root string) string {
	commit, err := git(root, "rev-parse", "--short=12", "HEAD")
	if err != nil {
		return ""
	}
	status, err := git(root, "status", "--porcelain")
	if err != nil || status != "" {
		commit += "-dirty"
	}
	return commit
}

// gitVersion は、HEAD の v で始まるタグを返す。タグがなければ commit を返す。
func gitVersion(root, commit string) string {
	tags, err := git(root, "tag", "--points-at", "HEAD", "--list", "v*", "--sort=-v:refname")
	if err != nil || tags == "" {
		return commit
	}
	tag, _, _ := strings.Cut(tags, "\n")
	if strings.HasSuffix(commit, "-dirty") {
		tag += "-dirty"
	}
	return tag
}

// safeName は、ファイル名に使えない文字を _ に置き換える。
func safeName(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 0x20 || strings.ContainsRune(`<>:"/\|?*`, r) {
			return '_'
		}
		return r
	}, s)
}

// writeNew は、dir に新しいファイルを作って書く。同じ名前があれば _2、_3 と連番を付ける。
func writeNew(dir, base, ext string, write func(io.Writer) error) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	for i := 1; ; i++ {
		path := filepath.Join(dir, base+ext)
		if i > 1 {
			path = filepath.Join(dir, fmt.Sprintf("%s_%d%s", base, i, ext))
		}
		file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		err = errors.Join(write(file), file.Close())
		if err != nil {
			// 今回作ったファイルだけを消す。
			return "", errors.Join(err, os.Remove(path))
		}
		return path, nil
	}
}
