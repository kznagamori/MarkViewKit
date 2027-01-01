// Package browser は、Chrome で行うシステムテスト（docs/specs/testing/system.md の「Chrome」）。
//
// 確かめる内容は tests/apps/shared/web/checks/ に書き、確認用アプリの自動確認と共有する。
// ここでは、ID ごとに1つのテスト関数から、その ID の確認をすべて実行する。
package browser

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chromedp/cdproto/browser"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/chromedp"

	"github.com/kznagamori/MarkViewKit/internal/testenv"
	"github.com/kznagamori/MarkViewKit/markview"
	"github.com/kznagamori/MarkViewKit/tests/apps/shared"
	"github.com/kznagamori/MarkViewKit/tests/internal/extserver"
)

// checkTimeout は、1つの確認の時間の上限。1回の描画の上限（30秒）より長くする。
const checkTimeout = 3 * time.Minute

// platformJS は、ブラウザでの Go の呼び出し。アプリでは、Wails の仕組みを使うものに変わる。
const platformJS = `
export async function call(method, params = {}) {
  const r = await fetch("/__test/call?method=" + encodeURIComponent(method), { method: "POST", body: JSON.stringify(params) });
  const text = await r.text();
  if (!r.ok) throw new Error(text);
  return JSON.parse(text);
}
export const render = (request) => call("render", request);
export const about = () => call("about");
`

// chrome は、テストの全体で共有するブラウザと、外部の画像のサーバー。
type chrome struct {
	ctx context.Context
	ext *extserver.Server
}

var (
	chromeOnce sync.Once
	shareOnce  *chrome
	chromeSkip string
	hostSeq    atomic.Int64
	cleanups   []func()
)

// mainTB は、TestMain の間だけ使うもの（証明書の作成など）のための testing.TB。
type mainTB struct {
	testing.TB
}

func (mainTB) Helper()                   {}
func (mainTB) Cleanup(f func())          { cleanups = append(cleanups, f) }
func (mainTB) Fatal(args ...any)         { panic(fmt.Sprint(args...)) }
func (mainTB) Fatalf(f string, a ...any) { panic(fmt.Sprintf(f, a...)) }

func TestMain(m *testing.M) {
	code := m.Run()
	for i := len(cleanups) - 1; i >= 0; i-- {
		cleanups[i]()
	}
	os.Exit(code)
}

// startChrome は、ブラウザを1回だけ起動する。Chrome がなければ、環境が足りないものとして扱う。
func startChrome(t *testing.T) *chrome {
	t.Helper()
	chromeOnce.Do(func() {
		path := findChrome()
		if path == "" {
			chromeSkip = "Chrome がない（環境変数 CHROME_PATH で場所を指定できる）"
			return
		}
		ext := extserver.Start(mainTB{})
		opts := append(chromedp.DefaultExecAllocatorOptions[:],
			chromedp.ExecPath(path),
			chromedp.WindowSize(1280, 900),
			// 127.0.0.1 を除くすべてのホスト名を、外部の画像のサーバーに向ける（system.md）。
			chromedp.Flag("host-resolver-rules", "MAP * "+ext.Addr+", EXCLUDE 127.0.0.1"),
			chromedp.Flag("ignore-certificate-errors", true),
			chromedp.Flag("disable-popup-blocking", true),
			chromedp.Flag("force-device-scale-factor", "1"),
			chromedp.Flag("force-color-profile", "srgb"),
		)
		allocCtx, stop := chromedp.NewExecAllocator(context.Background(), opts...)
		ctx, cancel := chromedp.NewContext(allocCtx)
		cleanups = append(cleanups, func() { cancel(); stop() })
		if err := chromedp.Do(ctx); err != nil {
			chromeSkip = fmt.Sprintf("Chrome を起動できない: %v", err)
			return
		}
		shareOnce = &chrome{ctx: ctx, ext: ext}
		writeEnvironment(ctx)
	})
	if shareOnce == nil {
		testenv.Missing(t, "%s", chromeSkip)
	}
	return shareOnce
}

func findChrome() string {
	if p := os.Getenv("CHROME_PATH"); p != "" {
		return p
	}
	var list []string
	switch runtime.GOOS {
	case "windows":
		for _, dir := range []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("LocalAppData")} {
			list = append(list, filepath.Join(dir, `Google\Chrome\Application\chrome.exe`))
		}
	case "darwin":
		list = []string{"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"}
	default:
		for _, name := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser"} {
			if p, err := exec.LookPath(name); err == nil {
				list = append(list, p)
			}
		}
	}
	for _, p := range list {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

// writeEnvironment は、実行した環境を tests/results/ に書く（system.md の「合格の条件」）。
func writeEnvironment(ctx context.Context) {
	version, err := chromedp.CallBrowser(ctx, browser.GetVersion, cdp.Empty{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "Chrome の版を読めない:", err)
	}
	commit, _ := exec.Command("git", "rev-parse", "HEAD").Output()
	writeResult("browser-environment.json", map[string]string{
		"os": runtime.GOOS, "arch": runtime.GOARCH, "chrome": version.Product,
		"upstream": markview.UpstreamVersion(), "commit": strings.TrimSpace(string(commit)),
	})
}

// writeResult は、結果を tests/results/ に書く。
func writeResult(name string, v any) {
	dir := filepath.Join("..", "results")
	data, err := json.MarshalIndent(v, "", "  ")
	if err == nil {
		err = os.MkdirAll(dir, 0o755)
	}
	if err == nil {
		err = os.WriteFile(filepath.Join(dir, name), append(data, '\n'), 0o644)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "結果を書けない:", err)
	}
}

// step と checkResult は、runner.js が作る結果。
type step struct {
	OK       bool   `json:"ok"`
	Name     string `json:"name"`
	Actual   string `json:"actual"`
	Expected string `json:"expected"`
}

type checkResult struct {
	OK    bool   `json:"ok"`
	Error string `json:"error"`
	Steps []step `json:"steps"`
	List  []struct {
		ID   string `json:"id"`
		Part string `json:"part"`
	} `json:"list"`
}

// page は、1つの確認のための画面。Backend と URL を、ほかの確認と共有しない。
type page struct {
	t       *testing.T
	ctx     context.Context
	backend *shared.Backend
	url     string
	rec     *recorder
}

// newPage は、Backend と配信を用意し、空のタブを開く。upstream は、比較用の同期元の画面の URL（なければ空）。
func newPage(t *testing.T, upstream string) *page {
	t.Helper()
	c := startChrome(t)
	p := &page{t: t}
	host := fmt.Sprintf("check%d.example.com", hostSeq.Add(1))
	b, err := shared.New(shared.Options{
		Kind: "chrome", External: "https://" + host, Control: c.ext.URL(), Upstream: upstream,
		CDP: func(raw json.RawMessage) (any, error) { return p.cdp(raw) },
	})
	if err != nil {
		t.Fatalf("検証用の画面を用意できない: %v", err)
	}
	t.Cleanup(func() {
		if err := b.Close(); err != nil {
			t.Errorf("一時フォルダーを削除できない: %v", err)
		}
	})
	p.backend = b

	web := b.Middleware(b.Web(platformJS))
	// HTTP で配信すると、広告を止めるソフトが画面にスクリプトを加えることがある。HTTPS で配信して避ける。
	// 証明書の確認は、ブラウザの起動の指定で省いている。
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/__test/call" {
			web.ServeHTTP(w, r)
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		out, err := b.Call(r.URL.Query().Get("method"), string(body))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, out)
	}))
	t.Cleanup(func() {
		b.Fault.Clear() // 保留した応答が残っていると、終わりを待ち続ける
		srv.CloseClientConnections()
		srv.Close()
	})
	p.url = srv.URL

	ctx, cancel := chromedp.NewContext(c.ctx, chromedp.WithNewBrowserContext())
	t.Cleanup(cancel)
	p.ctx, cancel = context.WithTimeout(ctx, checkTimeout)
	t.Cleanup(cancel)
	rec, err := newRecorder(p.ctx)
	if err != nil {
		t.Fatalf("タブを開けない: %v", err)
	}
	p.rec = rec
	// 並列に動くほかのタブがあっても、フォーカスのある画面として扱わせる。
	if _, err := chromedp.Call(p.ctx, emulation.SetFocusEmulationEnabled, emulation.SetFocusEmulationEnabledParams{Enabled: true}); err != nil {
		t.Fatalf("タブを設定できない: %v", err)
	}
	return p
}

// run は、/?run=<which> を開き、結果が置かれるまで待つ。
func (p *page) run(which string) checkResult {
	p.t.Helper()
	var raw string
	err := chromedp.Do(p.ctx, chromedp.Navigate(p.url+"/?run="+which))
	if err == nil {
		// 一定の間隔で調べる。既定の requestAnimationFrame では、隠れたタブで止まることがある。
		raw, err = chromedp.Run(p.ctx, chromedp.Poll[string](`window.mvkResult ? JSON.stringify(window.mvkResult) : ""`,
			chromedp.WithPollingTimeout(0), chromedp.WithPollingInterval(50*time.Millisecond)))
	}
	if err != nil {
		p.t.Fatalf("結果が返らない: %v\n画面のコンソール:\n%s", err, strings.Join(p.rec.consoleLines(), "\n"))
	}
	var r checkResult
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		p.t.Fatalf("結果を読めない: %v: %s", err, raw)
	}
	return r
}

// serial は、時間の条件を測る ID。ほかのテストと同時に動かすと、遅れて失敗することがある。
var serial = map[string]bool{"T-123": true, "T-131": true, "T-132": true, "T-133": true}

var unsafeName = regexp.MustCompile(`[\\/:*?"<>|\s]+`)

// runChecks は、id の確認を、部分ごとの子テストとして実行する。
func runChecks(t *testing.T, id string) { runChecksWith(t, id, "") }

func runChecksWith(t *testing.T, id, upstream string) {
	t.Helper()
	if !serial[id] {
		t.Parallel()
	}
	list := newPage(t, "").run("list")
	if !list.OK {
		t.Fatalf("確認の一覧を読めない: %s", list.Error)
	}
	found := 0
	for i, c := range list.List {
		if c.ID != id {
			continue
		}
		found++
		t.Run(unsafeName.ReplaceAllString(c.Part, "_"), func(t *testing.T) {
			r := newPage(t, upstream).run(fmt.Sprint(i))
			if r.Error != "" {
				t.Fatalf("確認を実行できない: %s", r.Error)
			}
			for _, s := range r.Steps {
				if !s.OK {
					t.Errorf("%s\n  実際の値: %s\n  期待する値: %s", s.Name, s.Actual, s.Expected)
				}
			}
			if len(r.Steps) == 0 || (!r.OK && !t.Failed()) {
				t.Errorf("確かめたことがないか、合否が合わない: %+v", r)
			}
		})
	}
	if found == 0 {
		t.Fatalf("%s の確認が登録されていない", id)
	}
}
