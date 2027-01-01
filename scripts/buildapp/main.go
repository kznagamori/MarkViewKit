// buildapp は、Wails v3・v2 の確認用アプリをビルドする（D-03〜D-05）。
//
//	go run ./scripts/buildapp -app wailsv3|wailsv2 [-dir <アプリのフォルダー>] [-version <版>]
//
// リポジトリのルートで、scripts/copyicons と scripts/testdocs の後に実行する。
// -dir を省くと tests/apps/<アプリ>/ を使う。go get で取り込んだ写しをビルドするときに指定する（T-147）。
// -version を省くと、scripts/version が決めた値を使う。
//
// 出力先は、Wails v3 が <アプリのフォルダー>/bin/、v2 が <アプリのフォルダー>/build/bin/ である。
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func main() {
	app := flag.String("app", "", "wailsv3 か wailsv2")
	dir := flag.String("dir", "", "アプリのフォルダー。省略すると tests/apps/<アプリ>/")
	version := flag.String("version", "", "埋め込む版。省略すると scripts/version の値")
	flag.Parse()
	if err := run(*app, *dir, *version); err != nil {
		fmt.Fprintln(os.Stderr, "確認用アプリをビルドできない:", err)
		os.Exit(1)
	}
}

func run(app, dir, version string) error {
	builders := map[string]func(dir, ldflags string) error{"wailsv3": buildV3, "wailsv2": buildV2}
	build := builders[app]
	if build == nil {
		return fmt.Errorf("-app には wailsv3 か wailsv2 を指定する: %q", app)
	}
	if dir == "" {
		dir = filepath.Join("tests", "apps", app)
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	for _, need := range []string{"go.mod", "appicon.png", "shared/docs", "shared/web/index.html"} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(need))); err != nil {
			return fmt.Errorf("先に go run ./scripts/copyicons と go run ./scripts/testdocs を実行する: %w", err)
		}
	}
	if version == "" {
		if version, err = output("go", "run", "./scripts/version"); err != nil {
			return err
		}
	}
	commit, err := output("git", "rev-parse", "HEAD")
	if err != nil {
		commit = "" // Git の情報がないソースでもビルドできるようにする
	}
	return build(dir, fmt.Sprintf("-X main.version=%s -X main.commit=%s", version, commit))
}

// buildV3 は、wails3 を使わずに、go build だけで作る（Q-114）。
func buildV3(dir, ldflags string) error {
	tags, name := "production", "markviewkit-app-v3"
	ldflags += " -w -s"
	switch runtime.GOOS {
	case "windows":
		name += ".exe"
		ldflags += " -H windowsgui"
	case "linux":
		// Wails v2 と同じ GTK3 と WebKit2GTK 4.1 を使う。付けないと、GTK4 のものが必要になる。
		tags += ",gtk3"
	}
	return command("go", "-C", dir, "build", "-tags", tags, "-ldflags", ldflags, "-o", filepath.Join(dir, "bin", name), ".")
}

// buildV2 は、go.mod と同じ版の Wails の CLI で作る。
func buildV2(dir, ldflags string) error {
	wails, err := output("go", "-C", dir, "list", "-m", "-f", "{{.Version}}", "github.com/wailsapp/wails/v2")
	if err != nil {
		return err
	}
	if err := command("go", "run", "./scripts/version", "-info", filepath.Join(dir, "build", "windows", "info.json")); err != nil {
		return err
	}
	// go.mod を変えず、画面のビルドと、使わない JavaScript の生成を省く。
	args := []string{"-C", dir, "run", "github.com/wailsapp/wails/v2/cmd/wails@" + wails, "build",
		"-m", "-nosyncgomod", "-skipbindings", "-s", "-nocolour", "-ldflags", ldflags}
	if runtime.GOOS == "linux" {
		args = append(args, "-tags", "webkit2_41")
	}
	if err := command("go", args...); err != nil {
		return err
	}
	if runtime.GOOS == "darwin" {
		// CLI が PNG から作ったアイコンを、assets/ のものに置き換える（D-05）。
		icns := filepath.Join(dir, "build", "bin", "markviewkit-app-v2.app", "Contents", "Resources", "iconfile.icns")
		return command("go", "run", "./scripts/copyicons", "-icns", icns)
	}
	return nil
}

// command は、出力をそのまま表示して実行する。
func command(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", strings.Join(append([]string{name}, args...), " "), err)
	}
	return nil
}

// output は、実行して標準出力を返す。
func output(name string, args ...string) (string, error) {
	var stderr bytes.Buffer
	cmd := exec.Command(name, args...)
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", errors.Join(fmt.Errorf("%s %s: %w", name, strings.Join(args, " "), err), errors.New(stderr.String()))
	}
	return strings.TrimSpace(string(out)), nil
}
