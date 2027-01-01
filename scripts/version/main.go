// version は、Git の情報から、埋め込むバージョンを決めて表示する（D-04）。
//
//	go run ./scripts/version
//	go run ./scripts/version -info tests/apps/wailsv2/build/windows/info.json
//
// -info を付けると、Wails v2 の確認用アプリのプロパティ（info.json）を作る。
package main

import (
	"cmp"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// releaseTag は、リリースの版と認めるタグの形式（vX.Y.Z と vX.Y.Z-rc.N）。
// 順に、X、Y、Z、N を取り出す。正式版では N が空になる。
var releaseTag = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(?:-rc\.(0|[1-9][0-9]*))?$`)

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
// Git の情報を1つでも得られない場合は、リリースの版と誤って表示しないように dev を返す。
func resolveVersion(dir string) string {
	hash, err := git(dir, "rev-parse", "--short", "HEAD")
	if err != nil || hash == "" {
		return "dev"
	}
	// 利用者の設定で新しいファイルが省かれないように、表示の範囲を指定する。
	changes, err := git(dir, "status", "--porcelain", "--untracked-files=normal")
	if err != nil {
		return "dev"
	}
	if changes != "" {
		return "dev-" + hash + "-dirty"
	}
	// 利用者の設定で1行に複数のタグが並ばないように、段組みを止める。
	tags, err := git(dir, "tag", "--no-column", "--points-at", "HEAD")
	if err != nil {
		return "dev"
	}
	if tag := latestTag(strings.Split(tags, "\n")); tag != "" {
		return tag
	}
	return "dev-" + hash
}

// git は、dir で git を実行し、前後の空白を除いた標準出力を返す。
func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

// latestTag は、リリースの版と認めるタグのうち、SemVer で最も新しいものを返す。
// 認めるタグがない場合は、空の文字列を返す。
func latestTag(tags []string) string {
	latest := ""
	var latestParts []string
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		parts := releaseTag.FindStringSubmatch(tag)
		if parts == nil {
			continue
		}
		if latest == "" || compareVersions(parts[1:], latestParts) > 0 {
			latest, latestParts = tag, parts[1:]
		}
	}
	return latest
}

// compareVersions は、releaseTag で取り出した X、Y、Z、N の組を、SemVer の順序で比べる。
func compareVersions(a, b []string) int {
	for i := range 3 {
		if c := compareNumbers(a[i], b[i]); c != 0 {
			return c
		}
	}
	// 正式版（N が空）は、同じ X.Y.Z のプレリリースより新しい。
	switch {
	case a[3] == b[3]:
		return 0
	case a[3] == "":
		return 1
	case b[3] == "":
		return -1
	}
	return compareNumbers(a[3], b[3])
}

// compareNumbers は、先頭に余分な 0 がない10進数の文字列を、数の大きさで比べる。
// 桁あふれを避けるため、整数に変換せず、桁数、文字列の順に比べる。
func compareNumbers(a, b string) int {
	return cmp.Or(cmp.Compare(len(a), len(b)), cmp.Compare(a, b))
}

// windowsVersion は、Windows のプロパティに入れる、ファイルの版と製品バージョンを返す。
// ファイルの版は数字だけにし、リリースの版でない場合と、Windows で使える範囲
// （各数は 65535 まで）を超える場合は 0.0.0.0 にする。製品バージョンは元の値のままにする。
func windowsVersion(v string) (file, product string) {
	const none = "0.0.0.0"
	parts := releaseTag.FindStringSubmatch(v)
	if parts == nil {
		return none, v
	}
	for _, n := range parts[1:4] {
		if _, err := strconv.ParseUint(n, 10, 16); err != nil {
			return none, v
		}
	}
	return strings.Join(parts[1:4], ".") + ".0", v
}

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
