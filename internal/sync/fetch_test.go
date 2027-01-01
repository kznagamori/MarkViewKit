package sync

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"io"
	"io/fs"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kznagamori/MarkViewKit/internal/githubtest"
)

// unsupportedArchive は、正しく展開できるが、表示設定に対応していないソースのアーカイブを返す。
// 取得と展開の成功を、「設定の対応状況の確認」で止まることで確かめるために使う（go コマンドを使わない）。
func unsupportedArchive() []byte {
	return githubtest.Archive(tagV120, newSettings().drop("gitHubView").put(upstreamFiles()))
}

// expectFetched は、取得と展開が終わり、次の段階で止まったことを確かめる。
func expectFetched(t testing.TB, r result) {
	t.Helper()
	expectFailure(t, r, 1, stepSettings, detailSettings)
}

// abort は、応答を途中で切る。
func abort(w http.ResponseWriter, _ *http.Request) {
	startBody(w)
	panic(http.ErrAbortHandler)
}

// T-04: 公開済みの正式版とプレリリースだけを認め、ほかの応答を、原因ごとに区別して失敗とすることを確かめる。
func TestT04_OnlyPublishedReleasesAreAccepted(t *testing.T) {
	t.Parallel()
	const (
		fixRelease = "GitHub Releases でタグを確認し、指定を修正してください。"
		fixNetwork = "通信環境を確認し、復旧後に再実行してください。"
		fixServer  = "GitHub の状態を確認し、時間をおいて再実行してください。"
		fixLimit   = fixServer + "環境変数 GITHUB_TOKEN にトークンを設定すると、制限が緩くなります。"
	)
	reset := strconv.FormatInt(time.Date(2027, 1, 2, 15, 4, 30, 0, time.UTC).Unix(), 10)
	limited := http.Header{"X-Ratelimit-Limit": {"60"}, "X-Ratelimit-Remaining": {"0"}, "X-Ratelimit-Reset": {reset}}
	limitedNoTime := http.Header{"X-Ratelimit-Limit": {"60"}, "X-Ratelimit-Remaining": {"0"}}
	notLimited := http.Header{"X-Ratelimit-Limit": {"60"}, "X-Ratelimit-Remaining": {"59"}, "X-Ratelimit-Reset": {reset}}

	tests := []struct {
		name        string
		handler     http.HandlerFunc // nil なら接続を拒む
		detail, fix string           // 空なら次の処理に進む
	}{
		{"正式版", githubtest.ReleaseHandler(tagV120, false, false), "", ""},
		{"プレリリース", githubtest.ReleaseHandler(tagV120, true, false), "", ""},
		{"404", githubtest.StatusHandler(404, nil), detailNoRelease, fixRelease},
		{"下書き", githubtest.ReleaseHandler(tagV120, false, true), detailNoRelease, fixRelease},
		{"別のタグ", githubtest.ReleaseHandler(tagV130, false, false), detailNoRelease, fixRelease},
		{"403 の利用回数の制限", githubtest.StatusHandler(403, limited), "GitHub の利用回数の制限に達しました（解除の時刻: 2027-01-02 15:04 UTC）", fixLimit},
		{"429 の利用回数の制限", githubtest.StatusHandler(429, limited), "GitHub の利用回数の制限に達しました（解除の時刻: 2027-01-02 15:04 UTC）", fixLimit},
		{"時刻のない利用回数の制限", githubtest.StatusHandler(403, limitedNoTime), "GitHub の利用回数の制限に達しました", fixLimit},
		{"制限ではない 403", githubtest.StatusHandler(403, notLimited), "GitHub がエラーを返しました（応答の番号: 403）", fixServer},
		{"500", githubtest.StatusHandler(500, nil), "GitHub がエラーを返しました（応答の番号: 500）", fixServer},
		{"接続を拒む", nil, detailNetwork, fixNetwork},
		{"応答の途中で切る", abort, detailNetwork, fixNetwork},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, true)
			if tt.handler == nil {
				w.gh.Refuse(githubtest.APIHost)
			} else {
				w.gh.Handle(githubtest.ReleaseURL(tagV120), tt.handler)
			}
			w.gh.Handle(githubtest.ArchiveURL(tagV120), githubtest.BytesHandler("application/x-gzip", unsupportedArchive()))
			r := w.sync(tagV120)
			archives := 0
			for _, u := range w.gh.URLs() {
				if strings.HasPrefix(u, "https://codeload.github.com/") {
					archives++
				}
			}
			if tt.detail == "" {
				if archives != 1 {
					t.Errorf("ソースアーカイブへの要求 = %d 件, want 1", archives)
				}
				expectFetched(t, r)
				return
			}
			expectFailure(t, r, 1, stepTag, tt.detail)
			if got := field(r.err, "対処方法"); got != tt.fix {
				t.Errorf("対処方法 = %q, want %q", got, tt.fix)
			}
			if archives != 0 {
				t.Errorf("ソースアーカイブへの要求 = %d 件, want 0", archives)
			}
		})
	}
}

// T-05: 決めた URL だけに、指定したタグのまま要求し、GitHub の外への転送に従わないことを確かめる。
func TestT05_RequestsGoOnlyToFixedHosts(t *testing.T) {
	t.Parallel()
	expectURLs := func(t *testing.T, w *world, want ...string) {
		t.Helper()
		if got := w.gh.URLs(); !slices.Equal(got, want) {
			t.Errorf("要求 =\n  %s\nwant\n  %s", strings.Join(got, "\n  "), strings.Join(want, "\n  "))
		}
	}
	const (
		release = "https://api.github.com/repos/kznagamori/go_MarkView/releases/tags/"
		archive = "https://codeload.github.com/kznagamori/go_MarkView/tar.gz/refs/tags/"
	)

	t.Run("タグ v1.2.0", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t, true)
		w.gh.Publish(tagV120, newSettings().drop("gitHubView").put(upstreamFiles()))
		expectFetched(t, w.sync(tagV120))
		expectURLs(t, w, release+"v1.2.0", archive+"v1.2.0")
	})
	t.Run("タグの中の文字", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t, true)
		w.gh.Publish("a/b?c", upstreamFiles())
		r := w.sync("a/b?c")
		expectURLs(t, w, release+"a%2Fb%3Fc", archive+"a%2Fb%3Fc")
		if t.Failed() {
			t.Logf("実行の結果: %s", r)
		}
	})
	t.Run("GitHub の中への転送", func(t *testing.T) {
		t.Parallel()
		const target = "https://objects.github.com/archive/v1.2.0.tar.gz"
		w := newWorld(t, true)
		w.gh.Handle(release+"v1.2.0", githubtest.ReleaseHandler(tagV120, false, false))
		w.gh.Handle(archive+"v1.2.0", http.RedirectHandler(target, http.StatusFound).ServeHTTP)
		w.gh.Handle(target, githubtest.BytesHandler("application/x-gzip", unsupportedArchive()))
		expectFetched(t, w.sync(tagV120))
		expectURLs(t, w, release+"v1.2.0", archive+"v1.2.0", target)
	})
	for _, target := range []string{
		"https://example.com/archive.tar.gz",
		"https://github.com.example.com/archive.tar.gz",
		"http://codeload.github.com/archive.tar.gz",
	} {
		t.Run("認めない転送 "+target, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, true)
			w.gh.Handle(release+"v1.2.0", githubtest.ReleaseHandler(tagV120, false, false))
			w.gh.Handle(archive+"v1.2.0", http.RedirectHandler(target, http.StatusFound).ServeHTTP)
			// 接続した場合に取得できてしまうように、転送先も用意する。
			w.gh.Handle(target, githubtest.BytesHandler("application/x-gzip", unsupportedArchive()))
			r := w.sync(tagV120)
			if r.code != 1 || field(r.err, "失敗した処理") != stepDownload {
				t.Errorf("「%s」の失敗にならない: %s", stepDownload, r)
			}
			expectURLs(t, w, release+"v1.2.0", archive+"v1.2.0")
			for _, addr := range w.gh.Dials() {
				if addr != "api.github.com:443" && addr != "codeload.github.com:443" {
					t.Errorf("転送先 %s に接続した", addr)
				}
			}
		})
	}
}

// T-06: GITHUB_TOKEN を GitHub API にだけ送り、表示にも生成物にも出さないことを確かめる。
func TestT06_TokenIsSentOnlyToAPI(t *testing.T) {
	useGoProxy(t)
	const (
		token  = "ghp_TestTokenForMarkViewKit0123456789"
		target = "https://objects.github.com/archive/v1.2.0.tar.gz"
	)
	prepare := func(t *testing.T) *world {
		w := newWorld(t, true)
		w.gh.Handle(githubtest.ReleaseURL(tagV120), githubtest.ReleaseHandler(tagV120, false, false))
		w.gh.Handle(githubtest.ArchiveURL(tagV120), http.RedirectHandler(target, http.StatusFound).ServeHTTP)
		w.gh.Handle(target, githubtest.BytesHandler("application/x-gzip", githubtest.Archive(tagV120, upstreamFiles())))
		return w
	}
	// check は、要求のヘッダーと、トークンが出ていないことを調べる。
	check := func(t *testing.T, w *world, r result, hosts []string, withToken bool) {
		t.Helper()
		var got []string
		for _, req := range w.gh.Requests() {
			host, _, _ := strings.Cut(strings.TrimPrefix(req.URL, "https://"), "/")
			got = append(got, host)
			auth := req.Header.Values("Authorization")
			if host == githubtest.APIHost && withToken {
				if len(auth) != 1 || !strings.Contains(auth[0], token) {
					t.Errorf("%s への Authorization = %q, want トークンを含む1つ", host, auth)
				}
			} else if len(auth) != 0 {
				t.Errorf("%s への Authorization = %q, want なし", host, auth)
			}
		}
		if !slices.Equal(got, hosts) {
			t.Errorf("要求した先 = %q, want %q", got, hosts)
		}
		places := readTargets(t, w.repo)
		places["標準出力"], places["標準エラー出力"] = r.out, r.err
		for name, data := range places {
			if strings.Contains(data, token) {
				t.Errorf("%s にトークンがある", name)
			}
		}
	}
	all := []string{githubtest.APIHost, githubtest.CodeloadHost, "objects.github.com"}

	t.Run("トークンなし", func(t *testing.T) {
		w := prepare(t)
		r := w.sync(tagV120)
		mustSucceed(t, r)
		check(t, w, r, all, false)
	})
	t.Run("成功", func(t *testing.T) {
		t.Setenv("GITHUB_TOKEN", token)
		w := prepare(t)
		r := w.sync(tagV120)
		mustSucceed(t, r)
		check(t, w, r, all, true)
	})
	t.Run("API が 500 を返す", func(t *testing.T) {
		t.Setenv("GITHUB_TOKEN", token)
		w := prepare(t)
		w.gh.Handle(githubtest.ReleaseURL(tagV120), githubtest.StatusHandler(500, nil))
		r := w.sync(tagV120)
		expectFailure(t, r, 1, stepTag, "GitHub がエラーを返しました（応答の番号: 500）")
		check(t, w, r, all[:1], true)
	})
}

// memoryGitHub は、仮の時計の中で使う、メモリ上の接続だけの GitHub。
type memoryGitHub struct {
	conns   chan net.Conn
	done    chan struct{}
	rootCAs *x509.CertPool
}

// startMemoryGitHub は、handler で応答するサーバーを始める。返した stop で、すべての接続を閉じる。
func startMemoryGitHub(t *testing.T, handler http.Handler) (m *memoryGitHub, stop func()) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "MarkViewKit test"},
		DNSNames:  []string{githubtest.APIHost, githubtest.CodeloadHost},
		NotBefore: time.Unix(0, 0), NotAfter: time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC),
		KeyUsage: x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IsCA: true, BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	m = &memoryGitHub{conns: make(chan net.Conn), done: make(chan struct{}), rootCAs: x509.NewCertPool()}
	m.rootCAs.AddCert(cert)
	server := &http.Server{Handler: handler, ErrorLog: nil}
	served := make(chan struct{})
	go func() {
		defer close(served)
		_ = server.Serve(tls.NewListener(m, &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}))
	}()
	return m, func() {
		_ = server.Close()
		<-served
	}
}

func (m *memoryGitHub) Accept() (net.Conn, error) {
	select {
	case c := <-m.conns:
		return c, nil
	case <-m.done:
		return nil, net.ErrClosed
	}
}

func (m *memoryGitHub) Close() error {
	select {
	case <-m.done:
	default:
		close(m.done)
	}
	return nil
}

func (m *memoryGitHub) Addr() net.Addr { return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 443} }

func (m *memoryGitHub) dial(ctx context.Context, _, _ string) (net.Conn, error) {
	client, server := net.Pipe()
	select {
	case m.conns <- server:
		return client, nil
	case <-m.done:
		return nil, net.ErrClosed
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// T-07: 接続、応答の開始、データの途絶えを30秒で打ち切り、届き続ける限りは打ち切らないことを、仮の時計で確かめる。
func TestT07_SilentConnectionsTimeOut(t *testing.T) {
	t.Parallel()
	// 打ち切らない場合にも終わるようにする、仮の時計での長さ。
	const giveUp = 10 * time.Minute
	archive := unsupportedArchive()
	isRelease := func(r *http.Request) bool { return r.Host == githubtest.APIHost }
	hang := func(r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(giveUp):
		}
	}
	release := githubtest.ReleaseHandler(tagV120, false, false)
	// lastData は、最後のデータを送った時刻（time.Time）。代わりのサーバーのゴルーチンからも書く。
	var lastData atomic.Value

	tests := []struct {
		name     string
		dial     func(context.Context, string, string) (net.Conn, error) // nil なら代わりの GitHub に接続する
		handler  http.HandlerFunc
		step     string
		min, max time.Duration // 最後のデータから、終わるまでの時間
	}{
		{
			name: "接続が終わらない",
			dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				case <-time.After(giveUp):
					return nil, net.ErrClosed
				}
			},
			step: stepTag, min: 30 * time.Second, max: 31 * time.Second,
		},
		{
			name:    "応答を始めない",
			handler: func(_ http.ResponseWriter, r *http.Request) { hang(r) },
			step:    stepTag, min: 30 * time.Second, max: 31 * time.Second,
		},
		{
			name: "本体の途中で届かなくなる",
			handler: func(w http.ResponseWriter, r *http.Request) {
				if isRelease(r) {
					release(w, r)
					return
				}
				w.Header().Set("Content-Length", strconv.Itoa(len(archive)))
				for _, part := range [][]byte{archive[:100], archive[100:200]} {
					time.Sleep(20 * time.Second)
					_, _ = w.Write(part)
					_ = http.NewResponseController(w).Flush()
				}
				lastData.Store(time.Now())
				hang(r)
			},
			step: stepDownload, min: 30 * time.Second, max: 31 * time.Second,
		},
		{
			name: "20秒ごとに少しずつ届く",
			handler: func(w http.ResponseWriter, r *http.Request) {
				if isRelease(r) {
					release(w, r)
					return
				}
				w.Header().Set("Content-Length", strconv.Itoa(len(archive)))
				size := len(archive)/7 + 1
				for i, part := range slices.Collect(slices.Chunk(archive, size)) {
					if i > 0 {
						time.Sleep(20 * time.Second)
					}
					_, _ = w.Write(part)
					_ = http.NewResponseController(w).Flush()
				}
			},
			step: stepSettings, min: 120 * time.Second, max: 121 * time.Second,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := filepath.Join(t.TempDir(), "repo")
			writeTree(t, repo, repoFiles(true))
			synctest.Test(t, func(t *testing.T) {
				m, stop := startMemoryGitHub(t, tt.handler)
				defer stop()
				cfg := Config{
					Args: []string{"-tag", tagV120}, Dir: repo, DialContext: m.dial, RootCAs: m.rootCAs,
					Plan: testPlan(), Templates: testTemplates(),
				}
				if tt.dial != nil {
					cfg.DialContext = tt.dial
				}
				var out, errOut bytes.Buffer
				cfg.Stdout, cfg.Stderr = &out, &errOut
				lastData.Store(time.Now())
				code := Main(t.Context(), cfg)
				elapsed := time.Since(lastData.Load().(time.Time))
				r := result{code, out.String(), errOut.String()}
				detail := detailNetwork
				if tt.step == stepSettings {
					detail = detailSettings
				}
				expectFailure(t, r, 1, tt.step, detail)
				if elapsed < tt.min || elapsed > tt.max {
					t.Errorf("最後のデータから終わるまで = %v, want %v〜%v", elapsed, tt.min, tt.max)
				}
			})
		})
	}
}

// T-08: 失敗した要求を自動で繰り返さず、手動の再実行では成功することを確かめる。
func TestT08_NoAutomaticRetry(t *testing.T) {
	useGoProxy(t)
	w := newWorld(t, true)
	w.gh.Publish(tagV120, upstreamFiles())
	first := true
	w.gh.Handle(githubtest.ReleaseURL(tagV120), func(rw http.ResponseWriter, r *http.Request) {
		if first {
			first = false
			githubtest.StatusHandler(500, nil)(rw, r)
			return
		}
		githubtest.ReleaseHandler(tagV120, false, false)(rw, r)
	})
	expectFailure(t, w.sync(tagV120), 1, stepTag, "GitHub がエラーを返しました（応答の番号: 500）")
	if got, want := w.gh.URLs(), []string{githubtest.ReleaseURL(tagV120)}; !slices.Equal(got, want) {
		t.Errorf("1回目の要求 = %q, want %q", got, want)
	}
	mustSucceed(t, w.sync(tagV120))
}

// T-09: 先頭のフォルダーだけを除き、どのファイルも内容を変えずに展開することを確かめる。
func TestT09_ExtractKeepsContents(t *testing.T) {
	t.Parallel()
	files := map[string][]byte{
		"README.md":                  []byte("# 見出し\n"),
		"docs/crlf.md":               []byte("1行目\r\n2行目\r\n\r\n"),
		"docs/images/a.png":          binaryData,
		"empty.txt":                  {},
		"a/b/c/d/e/f/g/h/i/deep.txt": []byte("深いフォルダー\n"),
		"go_MarkView-1.2.0/same.txt": []byte("先頭と同じ名前のフォルダー\n"),
	}
	dir := filepath.Join(t.TempDir(), "source")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Extract(t.Context(), bytes.NewReader(githubtest.Archive(tagV120, files)), dir); err != nil {
		t.Fatalf("展開に失敗した: %v", err)
	}
	got, want := tree{}, tree{}
	for name, data := range readTree(t, dir) {
		if !strings.HasSuffix(name, "/") { // フォルダーは、ファイルの場所で分かる
			got[name] = data
		}
	}
	for name, data := range files {
		want[name] = string(data)
	}
	expectTree(t, "展開した内容が元と違う（pax_global_header は余分に当たる）", got, want)
}

// zeros は、0 の並びを返す。
type zeros struct{}

func (zeros) Read(p []byte) (int, error) { clear(p); return len(p), nil }

// zeroArchive は、0 だけの size バイトのファイルを count 個含むアーカイブを作る。
func zeroArchive(t testing.TB, count int, size int64) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw, err := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
	if err != nil {
		t.Fatal(err)
	}
	tw := tar.NewWriter(zw)
	for i := range count {
		if err := tw.WriteHeader(&tar.Header{Typeflag: tar.TypeReg, Name: "top/zero" + strconv.Itoa(i), Mode: 0o644, Size: size}); err != nil {
			t.Fatal(err)
		}
		if _, err := io.CopyN(tw, zeros{}, size); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// T-10: 壊れたアーカイブと、作業用フォルダーの外に書くアーカイブを、途中までの内容を使わずに拒むことを確かめる。
func TestT10_BrokenAndDangerousArchivesAreRejected(t *testing.T) {
	t.Parallel()
	good := unsupportedArchive()
	// with は、正しいファイルの後に h を加えたアーカイブを作る。
	with := func(h tar.Header) []byte {
		h.Mode = 0o644
		body := []byte("evil\n")
		if h.Typeflag == tar.TypeReg {
			h.Size = int64(len(body))
		}
		return githubtest.TarGz([]tar.Header{
			{Typeflag: tar.TypeDir, Name: "top/", Mode: 0o755},
			{Typeflag: tar.TypeReg, Name: "top/good.txt", Mode: 0o644, Size: int64(len(body))},
			h,
		}, func(tar.Header) []byte { return body })
	}
	regular := func(name string) []byte { return with(tar.Header{Typeflag: tar.TypeReg, Name: name}) }

	tests := []struct {
		name    string
		archive []byte
		ok      bool
	}{
		{name: "対照: 同じ作り方の問題のないもの", archive: regular("top/evil.txt"), ok: true},
		{name: "gzip ではない", archive: []byte("<html>error</html>")},
		{name: "途中で切れている", archive: good[:len(good)/2]},
		{name: "../evil.txt", archive: regular("../evil.txt")},
		{name: "top/../../evil.txt", archive: regular("top/../../evil.txt")},
		{name: "/evil.txt", archive: regular("/evil.txt")},
		{name: `C:\evil.txt`, archive: regular(`C:\evil.txt`)},
		{name: "C:evil.txt", archive: regular("C:evil.txt")},
		{name: `top\evil.txt`, archive: regular(`top\evil.txt`)},
		{name: "シンボリックリンク", archive: with(tar.Header{Typeflag: tar.TypeSymlink, Name: "top/evil.txt", Linkname: "good.txt"})},
		{name: "ハードリンク", archive: with(tar.Header{Typeflag: tar.TypeLink, Name: "top/evil.txt", Linkname: "top/good.txt"})},
		{name: "展開後の合計が大きすぎる", archive: zeroArchive(t, 12, 50<<20)},
	}
	absolute := []string{"/evil.txt", `C:\evil.txt`, "C:evil.txt"}
	for _, path := range absolute {
		if exists(t, path) {
			t.Fatalf("調べる前から %s がある。片付けてから実行する", path)
		}
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			outer := t.TempDir()
			dir := filepath.Join(outer, "repo", ".mvksync", "source")
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			err := Extract(t.Context(), bytes.NewReader(tt.archive), dir)
			if tt.ok {
				if err != nil {
					t.Fatalf("展開に失敗した: %v", err)
				}
				expectTree(t, "展開した内容が元と違う", readTree(t, dir), tree{"good.txt": "evil\n", "evil.txt": "evil\n"})
				return
			}
			if err == nil {
				t.Error("展開に成功した, want 失敗")
			}
			var written int64
			walkErr := filepath.WalkDir(outer, func(path string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() {
					return err
				}
				if strings.Contains(d.Name(), "evil") {
					t.Errorf("%s を書いた", path)
				}
				info, err := d.Info()
				if err != nil {
					return err
				}
				written += info.Size()
				return nil
			})
			if walkErr != nil {
				t.Fatal(walkErr)
			}
			if written > 500<<20 {
				t.Errorf("上限を超えて %d バイトを書いた", written)
			}
			for _, path := range absolute {
				if exists(t, path) {
					t.Errorf("%s を書いた", path)
				}
			}

			// 同期全体では、壊れたソースとして案内し、途中までの内容で続けない。
			w := newWorld(t, true)
			before := readTargets(t, w.repo)
			w.gh.Handle(githubtest.ReleaseURL(tagV120), githubtest.ReleaseHandler(tagV120, false, false))
			w.gh.Handle(githubtest.ArchiveURL(tagV120), githubtest.BytesHandler("application/x-gzip", tt.archive))
			expectFailure(t, w.sync(tagV120), 1, stepDownload, detailBroken)
			expectTree(t, "4つの対象が変わった", readTargets(t, w.repo), before)
		})
	}
}
