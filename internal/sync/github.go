package sync

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	apiHost    = "api.github.com"
	releaseURL = "https://" + apiHost + "/repos/kznagamori/go_MarkView/releases/tags/"
	archiveURL = "https://codeload.github.com/kznagamori/go_MarkView/tar.gz/refs/tags/"

	// stallLimit は、接続と応答の開始、データの到着を待つ時間の上限（D-10）。
	stallLimit = 30 * time.Second
	// maxRedirects は、1つの要求で従う転送の回数の上限。
	maxRedirects = 10
	// maxReleaseSize は、リリースの情報として読む大きさの上限。
	maxReleaseSize = 16 << 20
)

// errStalled は、stallLimit の間に何も届かなかったことを示す。
var errStalled = fmt.Errorf("%d秒の間、データが届きませんでした", int(stallLimit/time.Second))

// gitHub は、同期元のリリースの確認と、ソースの取得を行う（D-10）。失敗した要求を自動で繰り返さない。
type gitHub struct {
	transport *http.Transport
	token     string // 環境変数 GITHUB_TOKEN。エラーの文に含めない
}

// newGitHub は、cfg の接続の方法を使う gitHub を作る。
func newGitHub(cfg Config) *gitHub {
	return &gitHub{
		transport: &http.Transport{
			Proxy:              http.ProxyFromEnvironment,
			DialContext:        dialForRequest(cfg.DialContext),
			TLSClientConfig:    &tls.Config{RootCAs: cfg.RootCAs},
			DisableKeepAlives:  true, // 要求の後に接続を残さない
			DisableCompression: true, // アーカイブを届いたまま保存する
		},
		token: strings.TrimSpace(os.Getenv("GITHUB_TOKEN")),
	}
}

// requestContext は、要求の context.Context を、接続の処理に渡すためのキー。
type requestContext struct{}

// dialForRequest は、要求が終わるか取り消されたら、接続の途中でも接続した後でも、必ず閉じるようにする。
// http.Transport は、要求を取り消しても、接続と TLS の処理を続けるためである。
func dialForRequest(dial func(context.Context, string, string) (net.Conn, error)) func(context.Context, string, string) (net.Conn, error) {
	if dial == nil {
		dial = (&net.Dialer{}).DialContext
	}
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		request, ok := ctx.Value(requestContext{}).(context.Context)
		if !ok {
			return dial(ctx, network, addr)
		}
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()
		stop := context.AfterFunc(request, cancel)
		defer stop()
		conn, err := dial(ctx, network, addr)
		if err != nil {
			return nil, err
		}
		context.AfterFunc(request, func() { _ = conn.Close() })
		return conn, nil
	}
}

// checkRelease は、tag の公開済みのリリースがあることを確かめる。
func (g *gitHub) checkRelease(ctx context.Context, tag string) error {
	resp, err := g.get(ctx, releaseURL+url.PathEscape(tag), "application/vnd.github+json")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return failNoRelease()
	}
	if resp.StatusCode != http.StatusOK {
		return responseFailure(resp)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxReleaseSize))
	if err != nil {
		return err // watchedBody が failNetwork にしている
	}
	var release struct {
		TagName string `json:"tag_name"`
		Draft   bool   `json:"draft"`
	}
	if err := json.Unmarshal(data, &release); err != nil {
		return failUnexpected(fmt.Errorf("リリースの情報を読み取れません: %w", err))
	}
	if release.Draft || release.TagName != tag {
		return failNoRelease()
	}
	return nil
}

// download は、tag のソースアーカイブを path に保存する。
func (g *gitHub) download(ctx context.Context, tag, path string) error {
	resp, err := g.get(ctx, archiveURL+url.PathEscape(tag), "")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return responseFailure(resp)
	}
	file, err := os.Create(path)
	if err != nil {
		return failWrite(err)
	}
	_, err = io.Copy(file, resp.Body)
	return writeResult(err, file.Close())
}

// writeResult は、コピーと、保存先を閉じた結果をまとめる。
// 読み込み側が *failure にした失敗はそのまま返し、ほかは書き込みの失敗とする。
func writeResult(copyErr, closeErr error) error {
	var f *failure
	if errors.As(copyErr, &f) {
		return f
	}
	if err := errors.Join(copyErr, closeErr); err != nil {
		return failWrite(err)
	}
	return nil
}

// get は、rawURL を要求し、応答のヘッダーが届いたら返す。呼び出し側は Body を閉じる。
// Body の読み込みの失敗は failNetwork になる。
func (g *gitHub) get(ctx context.Context, rawURL, accept string) (*http.Response, error) {
	ctx, cancel := context.WithCancelCause(ctx)
	timer := time.AfterFunc(stallLimit, func() { cancel(errStalled) })
	stop := func() {
		timer.Stop()
		cancel(nil)
	}

	req, err := http.NewRequestWithContext(context.WithValue(ctx, requestContext{}, ctx), http.MethodGet, rawURL, nil)
	if err != nil {
		stop()
		return nil, failUnexpected(err)
	}
	req.Header.Set("User-Agent", "mvksync")
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	g.authorize(req)

	client := http.Client{
		Transport: g.transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if !allowedRedirect(req.URL) {
				return failUnexpected(fmt.Errorf("認めていない転送先です: %s", req.URL.Redacted()))
			}
			if len(via) > maxRedirects {
				return failUnexpected(fmt.Errorf("転送が%d回を超えました: %s", maxRedirects, req.URL.Redacted()))
			}
			g.authorize(req)
			timer.Reset(stallLimit)
			return nil
		},
	}
	resp, err := client.Do(req)
	if err != nil {
		stop()
		var f *failure
		if errors.As(err, &f) {
			return nil, f
		}
		return nil, failNetwork(stallCause(ctx, err))
	}
	timer.Stop()
	resp.Body = &watchedBody{ctx: ctx, body: resp.Body, timer: timer, stop: stop}
	return resp, nil
}

// authorize は、GitHub API への要求にだけトークンを付け、ほかの要求からは外す。
func (g *gitHub) authorize(req *http.Request) {
	req.Header.Del("Authorization")
	if g.token != "" && req.URL.Scheme == "https" && strings.EqualFold(req.URL.Hostname(), apiHost) {
		req.Header.Set("Authorization", "Bearer "+g.token)
	}
}

// allowedRedirect は、u が転送を認める接続先かを返す。
func allowedRedirect(u *url.URL) bool {
	host := strings.ToLower(u.Hostname())
	return u.Scheme == "https" && (u.Port() == "" || u.Port() == "443") &&
		(host == "github.com" || strings.HasSuffix(host, ".github.com"))
}

// stallCause は、時間の上限で打ち切った場合に、その理由を err に加える。
func stallCause(ctx context.Context, err error) error {
	if context.Cause(ctx) == errStalled && !errors.Is(err, errStalled) {
		return fmt.Errorf("%w: %w", errStalled, err)
	}
	return err
}

// watchedBody は、1回の読み込みごとに時間の上限を数え直す応答の本体。
// 読み込みの間だけ数えるため、ディスクへの書き込みの時間は含めない。
type watchedBody struct {
	ctx   context.Context
	body  io.ReadCloser
	timer *time.Timer
	stop  func()
}

func (b *watchedBody) Read(p []byte) (int, error) {
	b.timer.Reset(stallLimit)
	n, err := b.body.Read(p)
	b.timer.Stop()
	if err != nil && err != io.EOF {
		err = failNetwork(stallCause(b.ctx, err))
	}
	return n, err
}

func (b *watchedBody) Close() error {
	b.stop()
	return b.body.Close()
}

// responseFailure は、成功ではない応答を失敗にする。
func responseFailure(resp *http.Response) error {
	status, header := resp.StatusCode, resp.Header
	retryAfter := header.Get("Retry-After")
	if (status == http.StatusForbidden || status == http.StatusTooManyRequests) &&
		(header.Get("X-RateLimit-Remaining") == "0" || retryAfter != "") {
		return failRateLimit(resetTime(retryAfter, header.Get("X-RateLimit-Reset")))
	}
	return failStatus(status)
}

// resetTime は、利用回数の制限が解ける時刻を返す。分からなければゼロ値を返す。
func resetTime(retryAfter, reset string) time.Time {
	if seconds, err := strconv.ParseInt(retryAfter, 10, 32); err == nil && seconds >= 0 {
		return time.Now().Add(time.Duration(seconds) * time.Second)
	}
	if unix, err := strconv.ParseInt(reset, 10, 64); err == nil && unix > 0 {
		return time.Unix(unix, 0)
	}
	return time.Time{}
}
