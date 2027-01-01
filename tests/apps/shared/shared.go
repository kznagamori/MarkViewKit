// Package shared は、Wails v3・v2 の確認用アプリと、ブラウザのテストの画面に共通する部分。
//
// このフォルダーが元である。scripts/testdocs が、検証用の文書を docs/ に置いてから、
// 確認用アプリのそれぞれのフォルダーに写す（go:embed は、別のモジュールのファイルを取り込めないため）。
// 標準ライブラリと生成ライブラリだけを使う。
package shared

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/kznagamori/MarkViewKit/markview"
)

//go:embed all:web
var webFS embed.FS

//go:embed all:docs
var docsFS embed.FS

// Options は、画面を動かす環境ごとの違い。
type Options struct {
	Kind         string // "v3"、"v2"、"chrome"
	WailsVersion string
	Version      string // 確認用アプリのバージョン（D-04）
	Commit       string
	External     string // 文書に書く、外部の画像のサーバーの URL（末尾の / なし）
	Control      string // 外部の画像のサーバーを操作する URL（末尾の / なし）
	Upstream     string // 比較用の同期元の画面の URL（末尾の / なし）
	SelfTest     string // 結果のファイル。空なら自動確認をしない
	Group        string // accept、module、compare、perf、e2e、update
	GroupTimeout time.Duration
	Quit         func(code int)                            // 自動確認の終わりに、アプリを終える
	CDP          func(params json.RawMessage) (any, error) // ブラウザのテストだけ。本物の入力と通信の記録
}

// RenderRequest は、画面から受け取る描画依頼。
type RenderRequest struct {
	Source              string            `json:"source"`
	Settings            markview.Settings `json:"settings"`
	BaseDir             string            `json:"baseDir"`
	AllowOutsideImages  bool              `json:"allowOutsideImages"`
	AllowExternalImages bool              `json:"allowExternalImages"`
}

// About は、About の画面に表示する値（U-16）。
type About struct {
	AppVersion         string `json:"appVersion"`
	Author             string `json:"author"`
	RepositoryURL      string `json:"repositoryURL"`
	License            string `json:"license"`
	Version            string `json:"version"`
	UpstreamVersion    string `json:"upstreamVersion"`
	ThirdPartyLicenses string `json:"thirdPartyLicenses"`
}

// Backend は、画面の Go の側。
type Backend struct {
	Kit   *markview.Kit
	Fault *Fault
	Files *Files

	opts   Options
	client *http.Client

	mu     sync.Mutex
	index  int // 次に行う確認の番号
	report *Report
}

// New は、検証用の文書を書き出し、画面の Go の側を用意する。終わりに Close を呼ぶ。
func New(opts Options) (*Backend, error) {
	docs, err := fs.Sub(docsFS, "docs")
	if err != nil {
		return nil, err
	}
	files, err := newFiles(docs)
	if err != nil {
		return nil, err
	}
	b := &Backend{
		Kit: markview.New(), Fault: NewFault(), Files: files, opts: opts,
		client: &http.Client{Timeout: 60 * time.Second},
	}
	if opts.SelfTest != "" {
		b.startReport()
	}
	return b, nil
}

// Close は、書き出した文書を削除する。
func (b *Backend) Close() error {
	b.Fault.Clear()
	return os.RemoveAll(b.Files.Root)
}

// Middleware は、利用アプリと同じ形で Kit を組み込み、その外側に Fault を置く。
func (b *Backend) Middleware(next http.Handler) http.Handler {
	return b.Fault.Wrap(b.Kit.Middleware(next))
}

// Web は、画面のファイルと、比較用の同期元の画面の中継を配信する。
// platform は、環境ごとの platform.js の内容。
func (b *Backend) Web(platform string) http.Handler {
	web, err := fs.Sub(webFS, "web")
	if err != nil {
		panic(err) // 埋め込みの指定の誤り
	}
	files := http.FileServerFS(web)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		switch {
		case r.URL.Path == "/platform.js":
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			_, _ = io.WriteString(w, platform)
		case strings.HasPrefix(r.URL.Path, "/__upstream/"):
			b.proxyUpstream(w, r)
		default:
			// Windows の設定に左右されないように、種類を決めておく。
			switch path.Ext(r.URL.Path) {
			case ".js":
				w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			case ".css":
				w.Header().Set("Content-Type", "text/css; charset=utf-8")
			}
			files.ServeHTTP(w, r)
		}
	})
}

// proxyUpstream は、比較用の同期元の画面を、同じオリジンで表示できるように中継する（D-06）。
func (b *Backend) proxyUpstream(w http.ResponseWriter, r *http.Request) {
	if b.opts.Upstream == "" {
		http.Error(w, "upstream is not available", http.StatusNotFound)
		return
	}
	target := b.opts.Upstream + strings.TrimPrefix(r.URL.EscapedPath(), "/__upstream")
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	resp, err := b.client.Get(target)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer func() { _ = resp.Body.Close() }()
	for k, v := range resp.Header {
		w.Header()[k] = v
	}
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}

// Render は、利用アプリのメソッドとして Kit の Render を呼ぶ。
func (b *Backend) Render(req RenderRequest) (*markview.Result, error) {
	return b.Kit.Render(markview.Request{
		Source: req.Source, Settings: req.Settings, BaseDir: req.BaseDir,
		AllowOutsideImages: req.AllowOutsideImages, AllowExternalImages: req.AllowExternalImages,
	})
}

// About は、About API の6項目と、アプリのバージョンを返す。
func (b *Backend) About() About {
	return About{
		AppVersion: b.opts.Version, Author: markview.Author(), RepositoryURL: markview.RepositoryURL(),
		License: markview.License(), Version: markview.Version(), UpstreamVersion: markview.UpstreamVersion(),
		ThirdPartyLicenses: markview.ThirdPartyLicenses(),
	}
}

// docNames は、画面の「文書」の一覧に出す名前（U-15）。
var docNames = []string{
	"gfm.md", "diagrams.md", "math.md", "images.md", "errors.md", "all.md", "links.md",
	"external.md", "frontmatter-yaml.md", "frontmatter-toml.md", "shared-folder.md",
	"standard.md", "mixed.md", "large.md", "update.md",
}

// Call は、画面から使う、文書の一覧とテストの準備の処理を呼ぶ。
// params と戻り値は JSON の文字列とする。Wails v3・v2 とブラウザで、同じ形で呼べるようにするため。
func (b *Backend) Call(method, params string) (string, error) {
	if params == "" {
		params = "{}"
	}
	result, err := b.call(method, json.RawMessage(params))
	if err != nil {
		return "", fmt.Errorf("%s: %w", method, err)
	}
	data, err := json.Marshal(result)
	return string(data), err
}

// callParams は、Call の引数。使う項目は method ごとに違う。
type callParams struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Target  string `json:"target"`
	Text    string `json:"text"`
	Width   int    `json:"width"`
	Height  int    `json:"height"`
	Seed    string `json:"seed"`
	Timeout int    `json:"timeoutMs"`
}

func (b *Backend) call(method string, raw json.RawMessage) (any, error) {
	var p callParams
	if err := json.Unmarshal(raw, &p); err != nil && method != "cdp" && !strings.HasPrefix(method, "selftest.") {
		return nil, err
	}
	switch method {
	case "info":
		return b.info(), nil
	case "docs":
		return docNames, nil
	case "doc":
		return b.doc(p.Name)
	case "render": // ブラウザのテストだけで使う。アプリは Wails の仕組みで Render を呼ぶ
		var req RenderRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			return nil, err
		}
		return b.Render(req)
	case "about":
		return b.About(), nil

	case "lib.add":
		var r Rule
		if err := json.Unmarshal(raw, &r); err != nil {
			return nil, err
		}
		return nil, b.Fault.Add(r)
	case "lib.release":
		return nil, b.Fault.Release(p.Name)
	case "lib.clear":
		b.Fault.Clear()
		return nil, nil
	case "lib.requests":
		return b.Fault.Requests(), nil

	case "ext.requests", "ext.cut", "ext.clear", "ext.set", "ext.wait":
		return b.external(strings.TrimPrefix(method, "ext."), p)

	case "file.png":
		return nil, b.Files.write(p.Path, PNG(p.Width, p.Height, p.Seed))
	case "file.text":
		return nil, b.Files.write(p.Path, []byte(p.Text))
	case "file.remove":
		return nil, b.Files.remove(p.Path)
	case "file.link":
		return nil, b.Files.link(p.Path, p.Target)
	case "file.path":
		return b.Files.Path(p.Path)
	case "file.reset":
		docs, err := fs.Sub(docsFS, "docs")
		if err != nil {
			return nil, err
		}
		return nil, b.Files.reset(docs)

	case "os.theme":
		return osTheme(), nil
	case "cdp":
		if b.opts.CDP == nil {
			return nil, errors.New("この環境では使えない")
		}
		return b.opts.CDP(raw)

	case "selftest.index":
		b.mu.Lock()
		defer b.mu.Unlock()
		return b.index, nil
	case "selftest.report":
		return nil, b.addResult(raw)
	case "selftest.finish":
		return nil, b.finish(raw)
	}
	return nil, errors.New("知らない処理")
}

// info は、画面が使う、環境の情報を返す。
func (b *Backend) info() map[string]any {
	base, _ := b.Files.Path("base")
	outside, _ := b.Files.Path("outside")
	return map[string]any{
		"kind": b.opts.Kind, "os": runtime.GOOS, "arch": runtime.GOARCH,
		"wails": b.opts.WailsVersion, "version": b.opts.Version,
		"base": base, "outside": outside,
		"external": b.opts.External, "upstream": b.opts.Upstream != "",
		"selftest": b.opts.SelfTest != "", "group": b.opts.Group,
	}
}

// doc は、検証用の文書を、決まった文字を実際の値に置き換えて返す。
//
//	{{external}}  外部の画像のサーバーの URL
//	{{outside}}   基準フォルダーの外のフォルダーの絶対パス（/ 区切り）
func (b *Backend) doc(name string) (string, error) {
	p, err := b.Files.Path("base/" + name)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	external := b.opts.External
	if external == "" {
		external = "http://127.0.0.1:9" // サーバーを渡さずに起動した場合。どこにもつながらない
	}
	outside, err := b.Files.Path("outside")
	if err != nil {
		return "", err
	}
	return strings.NewReplacer("{{external}}", external, "{{outside}}", strings.ReplaceAll(outside, `\`, "/")).
		Replace(string(data)), nil
}

// external は、外部の画像のサーバーを操作する。画面のスクリプトからの通信は止められうるため、
// Go の処理で行う（Q-109）。
func (b *Backend) external(action string, p callParams) (any, error) {
	if b.opts.Control == "" {
		return nil, errors.New("外部の画像のサーバーがない（-server を付けて起動する）")
	}
	external, err := url.Parse(b.opts.External)
	if err != nil {
		return nil, err
	}
	q := url.Values{"host": {external.Host}, "name": {p.Name}, "timeoutMs": {fmt.Sprint(p.Timeout)}}
	resp, err := b.client.Get(b.opts.Control + "/__control/" + action + "?" + q.Encode())
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", resp.Status, body)
	}
	return json.RawMessage(body), nil
}

// DocNames は、「文書」の一覧の名前を返す。
func DocNames() []string { return slices.Clone(docNames) }
