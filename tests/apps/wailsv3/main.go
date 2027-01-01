// wailsv3 は、Wails v3 の確認用アプリ（D-06、U-15、U-16）。
//
//	markviewkit-app-v3
//	markviewkit-app-v3 -selftest <結果のファイル> -group <組> [-server <URL>] [-upstream <URL>]
//
// 画面と Go の処理は、tests/apps/shared/ を scripts/testdocs が写したものを使う。
// ここには、Wails v3 の仕組みにつなぐ部分だけを書く。ビルドは scripts/buildapp で行う。
package main

import (
	_ "embed"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"runtime/debug"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/kznagamori/MarkViewKit/markview"
	"github.com/kznagamori/MarkViewKit/tests/apps/wailsv3/shared"
)

// version と commit は、ビルドのときに -ldflags で埋め込む（D-04）。
var (
	version = "dev"
	commit  = ""
)

//go:embed appicon.png
var icon []byte

// platformJS は、画面から Go を呼ぶ部分。Wails v3 の実行時のファイルを使う。
const platformJS = `
import { Call } from "/wails/runtime.js";
const invoke = (name, ...args) => Call.ByName("main.App." + name, ...args);
export const render = (request) => invoke("Render", request);
export const about = () => invoke("About");
export const call = async (method, params = {}) => JSON.parse(await invoke("Call", method, JSON.stringify(params)));
export const renderTime = () => invoke("RenderTime");
`

// App は、画面から呼べる処理。
type App struct {
	backend    *shared.Backend
	renderTime atomic.Int64
}

// Render は、利用アプリのメソッドとして、本文を変換する。
func (a *App) Render(req shared.RenderRequest) (*markview.Result, error) {
	start := time.Now()
	result, err := a.backend.Render(req)
	a.renderTime.Store(int64(time.Since(start)))
	return result, err
}

// RenderTime は、最後の Render の開始から終了までの時間（ミリ秒）を返す（T-151）。
func (a *App) RenderTime() float64 {
	return float64(a.renderTime.Load()) / float64(time.Millisecond)
}

// About は、About の画面に表示する値を返す。
func (a *App) About() shared.About { return a.backend.About() }

// Call は、文書の一覧とテストの準備の処理を呼ぶ。引数と戻り値は JSON の文字列とする。
func (a *App) Call(method, params string) (string, error) { return a.backend.Call(method, params) }

func main() {
	code, err := run()
	if err != nil {
		fmt.Fprintln(os.Stderr, "確認用アプリを起動できない:", err)
		code = 1
	}
	os.Exit(code)
}

// run は、画面を表示し、終わったら終了コードを返す。
func run() (int, error) {
	selfTest := flag.String("selftest", "", "自動確認の結果のファイル。省略すると画面を表示する")
	group := flag.String("group", "", "自動確認の組（accept、module、compare、perf、e2e、update）")
	server := flag.String("server", "", "外部の画像のサーバーの URL")
	upstream := flag.String("upstream", "", "比較用の同期元の画面の URL")
	flag.Parse()
	if flag.NArg() > 0 || (*selfTest == "") != (*group == "") {
		return 1, fmt.Errorf("使えない引数がある。-selftest と -group は、同時に指定する: %q", os.Args[1:])
	}

	var (
		backend  *shared.Backend
		app      *application.App
		exitCode atomic.Int64
		ready    = make(chan struct{})
	)
	external := strings.TrimSuffix(*server, "/")
	var err error
	backend, err = shared.New(shared.Options{
		Kind: "v3", WailsVersion: wailsVersion(), Version: version, Commit: commit,
		External: external, Control: external, Upstream: strings.TrimSuffix(*upstream, "/"),
		SelfTest: *selfTest, Group: *group,
		Quit: func(code int) {
			exitCode.Store(int64(code))
			// 画面が止まっていて正しく終われないときも、必ず終わるようにする。
			time.AfterFunc(10*time.Second, func() {
				_ = backend.Close()
				os.Exit(code)
			})
			<-ready // 起動の途中で終わりになった場合は、ウィンドウを作り終えるまで待つ
			app.Quit()
		},
	})
	if err != nil {
		return 1, err
	}

	webviewData := ""
	var browserArgs []string
	if *selfTest != "" {
		// 利用者の設定のフォルダーを使わず、前の結果も残さない。
		if webviewData, err = os.MkdirTemp("", "markviewkit-webview-"); err != nil {
			_ = backend.Close()
			return 1, err
		}
		// ほかのウィンドウに隠れていても、描画とタイマーを止めない。
		browserArgs = []string{
			"--disable-backgrounding-occluded-windows", "--disable-renderer-backgrounding", "--disable-background-timer-throttling",
		}
	}
	var closeOnce sync.Once
	closeAll := func() {
		closeOnce.Do(func() {
			if err := backend.Close(); err != nil {
				fmt.Fprintln(os.Stderr, "一時フォルダーを削除できない:", err)
				exitCode.CompareAndSwap(0, 1)
			}
			removeWebviewData(webviewData)
		})
	}

	app = application.New(application.Options{
		Name:        "MarkViewKit 確認用アプリ",
		Description: "MarkViewKit の生成ライブラリを確かめるアプリ",
		Icon:        icon,
		LogLevel:    slog.LevelError,
		Services:    []application.Service{application.NewService(&App{backend: backend})},
		Assets: application.AssetOptions{
			Handler: backend.Web(platformJS),
			// Wails の処理よりも外側で、生成ライブラリの配信に応える。
			Middleware:     func(next http.Handler) http.Handler { return backend.Middleware(next) },
			DisableLogging: true,
		},
		Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		Windows: application.WindowsOptions{
			WebviewUserDataPath: webviewData, AdditionalBrowserArgs: browserArgs,
		},
		// macOS では Run から戻らずに終わることがあるため、ここで片付けて終了コードを返す。
		PostShutdown: func() {
			closeAll()
			os.Exit(int(exitCode.Load()))
		},
	})
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "MarkViewKit 確認用アプリ（Wails v3）",
		Width: 1280, Height: 900, MinWidth: 960, MinHeight: 640,
		URL: "/",
		// 描画時間は、画面を前面に表示して測る（T-151）。
		AlwaysOnTop: *group == "perf",
		// アプリの画面は、OS の設定にかかわらず Light とする（U-15）。
		Windows: application.WindowsWindow{Theme: application.Light},
		Mac:     application.MacWindow{Appearance: application.NSAppearanceNameAqua},
	})
	close(ready)
	err = app.Run()
	closeAll()
	if err != nil {
		return 1, err
	}
	return int(exitCode.Load()), nil
}

// removeWebviewData は、WebView の一時フォルダーを削除する。WebView のプロセスは少し遅れて終わるので、
// 終わるまで試す。間に合わなければ残るが、自動確認では、起動した側が親のフォルダーごと削除する。
func removeWebviewData(dir string) {
	if dir == "" {
		return
	}
	for end := time.Now().Add(3 * time.Second); os.RemoveAll(dir) != nil && time.Now().Before(end); {
		time.Sleep(50 * time.Millisecond)
	}
}

// wailsVersion は、ビルドに使った Wails の版を返す。
func wailsVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, dep := range info.Deps {
			if dep.Path == "github.com/wailsapp/wails/v3" {
				return dep.Version
			}
		}
	}
	return "不明"
}
