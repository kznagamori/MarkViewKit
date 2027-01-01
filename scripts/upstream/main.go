// upstream は、比較に使う同期元のソースを GitHub から取得する（D-03 の task upstream、Q-98）。
//
//	go run ./scripts/upstream [-tag <タグ>]
//
// リポジトリのルートで実行する。markview/upstream_gen.go に書かれたタグのソースを取得し、
// tests/.upstream/<タグ>/ に展開する。展開した内容のハッシュを、tests/testdata/upstream.json に
// 記録した値と比べ、記録がないか違う場合は、計算したハッシュを表示して失敗にする。
// 取得したソースは外部のデータとして扱い、ここでは実行しない。
package main

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	archiveURL = "https://codeload.github.com/kznagamori/go_MarkView/tar.gz/refs/tags/" // D-10
	idle       = 30 * time.Second                                                       // 接続、応答の開始、データの途切れの上限（D-10）
	maxSize    = 500 << 20                                                              // 展開した後の合計の上限（D-10）
)

func main() {
	tag := flag.String("tag", "", "取得するタグ（省略すると、生成ライブラリに記録されたタグ）")
	flag.Parse()
	if flag.NArg() > 0 {
		fmt.Fprintln(os.Stderr, "余分な引数:", flag.Args())
		os.Exit(2)
	}
	if err := run(".", *tag); err != nil {
		fmt.Fprintln(os.Stderr, "同期元のソースを用意できない:", err)
		os.Exit(1)
	}
}

// tagForm は、タグの形。フォルダーの名前にも使うので、区切り文字などを含むものを拒む。
var tagForm = regexp.MustCompile(`^v\d+\.\d+\.\d+(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$`)

func run(root, tag string) error {
	if tag == "" {
		var err error
		if tag, err = recordedTag(filepath.Join(root, "markview", "upstream_gen.go")); err != nil {
			return err
		}
	}
	if !tagForm.MatchString(tag) {
		return fmt.Errorf("タグの形が正しくない: %q", tag)
	}
	want, err := recordedHash(filepath.Join(root, "tests", "testdata", "upstream.json"), tag)
	if err != nil {
		return err
	}

	base := filepath.Join(root, "tests", ".upstream")
	dir := filepath.Join(base, tag)
	if _, err := os.Stat(dir); err == nil && want != "" {
		if got, err := hashTree(dir); err == nil && got == want {
			fmt.Printf("取得済み: %s（ハッシュは記録と一致）\n", filepath.ToSlash(dir))
			return downloadModules(dir)
		}
	}

	// 途中で失敗しても、使える状態に見えるフォルダーを残さないように、別の名前で展開する。
	if err := os.MkdirAll(base, 0o755); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(base, "tmp-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	if err := download(tag, tmp); err != nil {
		return err
	}
	got, err := hashTree(tmp)
	if err != nil {
		return err
	}
	if got != want {
		record := want
		if record == "" {
			record = "なし"
		}
		return fmt.Errorf("%s の内容のハッシュが、tests/testdata/upstream.json の記録と違う\n  計算した値: %s\n  記録した値: %s", tag, got, record)
	}
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.Rename(tmp, dir); err != nil {
		return err
	}
	fmt.Printf("取得した: %s（ハッシュは記録と一致）\n", filepath.ToSlash(dir))
	return downloadModules(dir)
}

// downloadModules は、同期元が使う Go のモジュールを、キャッシュに用意する。
// 比較用の画面はテストの中でビルドし、そのときはインターネットに接続しないためである。
func downloadModules(dir string) error {
	cmd := exec.Command("go", "mod", "download")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("同期元が使う Go のモジュールを取得できない: %w\n%s", err, out)
	}
	return nil
}

// recordedTag は、生成した Go のファイルから、定数 upstreamVersion を読む（D-17）。
func recordedTag(name string) (string, error) {
	file, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
	if err != nil {
		return "", fmt.Errorf("同期元のタグを読めない（先に同期するか、-tag で指定する）: %w", err)
	}
	for _, d := range file.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok || g.Tok != token.CONST {
			continue
		}
		for _, s := range g.Specs {
			v := s.(*ast.ValueSpec)
			for i, n := range v.Names {
				if n.Name != "upstreamVersion" || i >= len(v.Values) {
					continue
				}
				if lit, ok := v.Values[i].(*ast.BasicLit); ok && lit.Kind == token.STRING {
					return strconv.Unquote(lit.Value)
				}
			}
		}
	}
	return "", fmt.Errorf("%s に、文字列の定数 upstreamVersion がない", name)
}

// recordedHash は、tag の記録を返す。記録がなければ空文字を返す。
func recordedHash(name, tag string) (string, error) {
	data, err := os.ReadFile(name)
	if err != nil {
		return "", err
	}
	var m map[string]string
	if err := json.Unmarshal(data, &m); err != nil {
		return "", fmt.Errorf("%s を読めない: %w", name, err)
	}
	return m[tag], nil
}

// download は、ソースアーカイブを取得しながら、dir に展開する。
func download(tag, dir string) error {
	ctx, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil)
	client := &http.Client{
		Transport: &http.Transport{
			Proxy:                 http.ProxyFromEnvironment,
			DialContext:           (&net.Dialer{Timeout: idle}).DialContext,
			TLSHandshakeTimeout:   idle,
			ResponseHeaderTimeout: idle,
		},
		CheckRedirect: func(r *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return errors.New("転送が多すぎる")
			}
			host := r.URL.Hostname()
			if r.URL.Scheme != "https" || (host != "github.com" && !strings.HasSuffix(host, ".github.com")) {
				return fmt.Errorf("認めていない転送先: %s", r.URL.Redacted())
			}
			return nil
		},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, archiveURL+url.PathEscape(tag), nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GitHub の応答: %s", resp.Status)
	}
	timer := time.AfterFunc(idle, func() { cancel(fmt.Errorf("データが%sの間届かない", idle)) })
	defer timer.Stop()
	if err := extract(&watched{resp.Body, timer}, dir); err != nil {
		if cause := context.Cause(ctx); cause != nil {
			return cause
		}
		return err
	}
	return nil
}

// watched は、データが届くたびに、途切れを調べる時計を戻す。
type watched struct {
	io.Reader
	timer *time.Timer
}

func (w *watched) Read(p []byte) (int, error) {
	n, err := w.Reader.Read(p)
	if n > 0 {
		w.timer.Reset(idle)
	}
	return n, err
}

// extract は、tar.gz を、先頭のフォルダーを除いて dir に展開する。
// dir の外を指すパス、リンク、ふつうのファイルとフォルダーでないものは拒む（D-10）。
func extract(r io.Reader, dir string) error {
	zr, err := gzip.NewReader(r)
	if err != nil {
		return fmt.Errorf("アーカイブを読めない: %w", err)
	}
	tr := tar.NewReader(zr)
	var total int64
	top, files := "", 0
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("アーカイブを読めない: %w", err)
		}
		if h.Typeflag == tar.TypeXGlobalHeader {
			continue
		}
		name := strings.TrimSuffix(h.Name, "/")
		if strings.ContainsAny(name, `\:`) || path.Clean(name) != name || !filepath.IsLocal(filepath.FromSlash(name)) {
			return fmt.Errorf("認めていないパス: %q", h.Name)
		}
		first, rest, _ := strings.Cut(name, "/")
		if top == "" {
			top = first
		}
		if first != top {
			return fmt.Errorf("先頭のフォルダーが1つではない: %q、%q", top, first)
		}
		target := filepath.Join(dir, filepath.FromSlash(rest))
		switch h.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if rest == "" {
				return fmt.Errorf("先頭のフォルダーがない: %q", h.Name)
			}
			if total += h.Size; total > maxSize {
				return fmt.Errorf("展開した後の大きさが %d バイトを超える", int64(maxSize))
			}
			if err := writeFile(target, tr); err != nil {
				return err
			}
			files++
		default:
			return fmt.Errorf("認めていない種類のファイル: %q（%q）", h.Name, h.Typeflag)
		}
	}
	// 終わりの印の後のデータと、gzip の検査の値まで確かめる。
	if _, err := io.Copy(io.Discard, zr); err != nil {
		return fmt.Errorf("アーカイブを読めない: %w", err)
	}
	if files == 0 {
		return errors.New("アーカイブにファイルがない")
	}
	return nil
}

func writeFile(name string, r io.Reader) error {
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, r)
	return errors.Join(err, f.Close())
}

// hashTree は、dir の下のファイルの「<SHA-256>  <名前>」と改行を、名前の順に並べた一覧の SHA-256 を返す。
// 名前は dir からの / 区切りの相対パスとし、順序はバイトの順とする。
// tests/internal/upstream の hashTree と同じ計算にする。
func hashTree(dir string) (string, error) {
	var lines []string // 名前の順に並べるため、名前を先に置く
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("ふつうのファイルではない: %s", p)
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		lines = append(lines, fmt.Sprintf("%s\x00%x", filepath.ToSlash(rel), sha256.Sum256(data)))
		return nil
	})
	if err != nil {
		return "", err
	}
	slices.Sort(lines)
	h := sha256.New()
	for _, l := range lines {
		name, sum, _ := strings.Cut(l, "\x00")
		fmt.Fprintf(h, "%s  %s\n", sum, name)
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
