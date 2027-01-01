// Package extserver は、外部の画像のサーバー（docs/specs/testing/system.md の「検証用のサーバー」）。
//
// 1つのポートで HTTP と HTTPS の両方に応える。Chrome では --host-resolver-rules で、
// すべてのホスト名をここに向ける。アプリでは http://127.0.0.1:<ポート> を文書に書く。
package extserver

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"math/big"
	"net"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kznagamori/MarkViewKit/tests/apps/shared"
)

// Request は、届いた1つの要求。/__control/ への要求は含めない。
type Request struct {
	Time time.Time `json:"time"`
	Host string    `json:"host"`
	Path string    `json:"path"` // クエリを含む
}

// Server は、外部の画像のサーバー。次のパスに応える。
//
//	/img/<幅>x<高さ>/<名前>.png        画像
//	/redirect/<幅>x<高さ>/<名前>.png   /img/… への転送（302）
//	/hang/<名前>.png                   cut を呼ぶまで応答しない
//	そのほか                            404
//
// /__control/ の requests、cut、clear、set、wait で操作する。前の3つは、host でホスト名を絞れる。
// ホスト名を分ければ、1つのサーバーを、並列に動くテストで共有できる。
type Server struct {
	Addr string // 127.0.0.1:<ポート>

	mu       sync.Mutex
	requests []Request
	hanging  map[net.Conn]string // 応答していない通信と、そのホスト名
	signals  map[string]chan struct{}
}

// Start は、サーバーを起動する。テストの終わりに止める。
func Start(t testing.TB) *Server {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := &Server{Addr: l.Addr().String(), hanging: map[net.Conn]string{}, signals: map[string]chan struct{}{}}
	srv := &http.Server{Handler: http.HandlerFunc(s.serve), ErrorLog: nil, ReadHeaderTimeout: 30 * time.Second}
	go func() {
		_ = srv.Serve(&sniffer{Listener: l, config: &tls.Config{Certificates: []tls.Certificate{certificate(t)}}})
	}()
	t.Cleanup(func() {
		s.Cut("")
		_ = srv.Close()
	})
	return s
}

// URL は、サーバーの URL（http、末尾の / なし）を返す。
func (s *Server) URL() string { return "http://" + s.Addr }

// Requests は、host に届いた要求を順に返す。host が空なら、すべて返す。
func (s *Server) Requests(host string) []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := []Request{}
	for _, r := range s.requests {
		if host == "" || r.Host == host {
			list = append(list, r)
		}
	}
	return list
}

// Clear は、host に届いた要求の記録を消す。host が空なら、すべて消す。
func (s *Server) Clear(host string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests = slices.DeleteFunc(s.requests, func(r Request) bool { return host == "" || r.Host == host })
}

// Cut は、host への応答していない通信を切る。host が空なら、すべて切る。
func (s *Server) Cut(host string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for c, h := range s.hanging {
		if host == "" || h == host {
			_ = c.Close()
			delete(s.hanging, c)
		}
	}
}

func (s *Server) signal(name string) chan struct{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.signals[name] == nil {
		s.signals[name] = make(chan struct{})
	}
	return s.signals[name]
}

var sized = regexp.MustCompile(`^/(img|redirect)/(\d{1,4})x(\d{1,4})/([^/]+)$`)

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	if action, ok := strings.CutPrefix(r.URL.Path, "/__control/"); ok {
		s.control(w, r, action)
		return
	}
	s.mu.Lock()
	s.requests = append(s.requests, Request{Time: time.Now(), Host: r.Host, Path: r.URL.RequestURI()})
	s.mu.Unlock()

	w.Header().Set("Cache-Control", "no-store")
	if m := sized.FindStringSubmatch(r.URL.Path); m != nil {
		if m[1] == "redirect" {
			http.Redirect(w, r, "/img/"+m[2]+"x"+m[3]+"/"+m[4], http.StatusFound)
			return
		}
		width, _ := strconv.Atoi(m[2])
		height, _ := strconv.Atoi(m[3])
		if width > 0 && height > 0 {
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(shared.PNG(width, height, m[4]))
			return
		}
	}
	if strings.HasPrefix(r.URL.Path, "/hang/") {
		conn, _, err := http.NewResponseController(w).Hijack()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		s.mu.Lock()
		s.hanging[conn] = r.Host
		s.mu.Unlock()
		return
	}
	http.NotFound(w, r)
}

func (s *Server) control(w http.ResponseWriter, r *http.Request, action string) {
	name, host := r.URL.Query().Get("name"), r.URL.Query().Get("host")
	var result any
	switch action {
	case "requests":
		result = s.Requests(host)
	case "cut":
		s.Cut(host)
	case "clear":
		s.Clear(host)
	case "set": // 2つのアプリの順番を合わせる合図（T-105）
		ch := s.signal(name)
		s.mu.Lock()
		select {
		case <-ch:
		default:
			close(ch)
		}
		s.mu.Unlock()
	case "wait":
		ms, err := strconv.Atoi(r.URL.Query().Get("timeoutMs"))
		if err != nil || ms <= 0 {
			ms = 30000
		}
		select {
		case <-s.signal(name):
		case <-time.After(time.Duration(ms) * time.Millisecond):
			http.Error(w, "合図が届かない: "+name, http.StatusGatewayTimeout)
			return
		case <-r.Context().Done():
			return
		}
	default:
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}

// sniffer は、最初の1バイトで TLS かどうかを見分ける。
type sniffer struct {
	net.Listener
	config *tls.Config
}

func (l *sniffer) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	return &sniffed{Conn: c, config: l.config}, nil
}

// sniffed は、最初に読むときに種類を決める。Accept を待たせないためである。
type sniffed struct {
	net.Conn
	config *tls.Config
	once   sync.Once
	inner  net.Conn
}

type prefixed struct {
	net.Conn
	r *bufio.Reader
}

func (p *prefixed) Read(b []byte) (int, error) { return p.r.Read(b) }

func (c *sniffed) conn() net.Conn {
	c.once.Do(func() {
		p := &prefixed{Conn: c.Conn, r: bufio.NewReader(c.Conn)}
		c.inner = p
		if first, err := p.r.Peek(1); err == nil && first[0] == 0x16 { // TLS の握手
			c.inner = tls.Server(p, c.config)
		}
	})
	return c.inner
}

func (c *sniffed) Read(b []byte) (int, error)  { return c.conn().Read(b) }
func (c *sniffed) Write(b []byte) (int, error) { return c.conn().Write(b) }

func certificate(t testing.TB) tls.Certificate {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), DNSNames: []string{"example.com", "*.example.com"},
		NotBefore: time.Unix(0, 0), NotAfter: time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}
