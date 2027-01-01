// Package githubtest は、テストで使う代わりの GitHub を提供する。
//
// HTTPS のサーバーを 127.0.0.1 に起動し、どのホスト名への接続もこのサーバーに向ける。
// 接続先の URL は本物のままなので、送った要求をそのまま確かめられる。
// 生成ライブラリと mvksync からは使わない。
package githubtest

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
	"encoding/json"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// 本物の接続先。
const (
	APIHost      = "api.github.com"
	CodeloadHost = "codeload.github.com"
)

// Hosts は、証明書に載せるホスト名。転送の確認に使うものを含む。
var Hosts = []string{
	APIHost, CodeloadHost, "github.com", "objects.github.com",
	"example.com", "github.com.example.com",
}

// Request は、受け取った1つの要求。
type Request struct {
	URL    string // https://host/path?query（書かれた符号化のまま）
	Header http.Header
}

// Server は、代わりの GitHub。Handle で登録していない要求は、テストの失敗にする。
type Server struct {
	RootCAs *x509.CertPool

	t        testing.TB
	http     *httptest.Server
	mu       sync.Mutex
	requests []Request
	dials    []string
	handlers map[string]http.HandlerFunc
	refused  map[string]bool
}

// New は、サーバーを起動する。テストの終わりに止める。
func New(t testing.TB) *Server {
	t.Helper()
	s := &Server{t: t, handlers: map[string]http.HandlerFunc{}, refused: map[string]bool{}}
	s.http = httptest.NewUnstartedServer(http.HandlerFunc(s.serve))
	cert, pool := certificate(t)
	s.RootCAs = pool
	s.http.TLS = &tls.Config{Certificates: []tls.Certificate{cert}}
	s.http.StartTLS()
	t.Cleanup(func() {
		s.http.CloseClientConnections()
		s.http.Close()
	})
	return s
}

// DialContext は、どの接続先もサーバーに向ける。sync.Config の DialContext に渡す。
func (s *Server) DialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	s.mu.Lock()
	s.dials = append(s.dials, addr)
	host, port, _ := net.SplitHostPort(addr)
	refused := s.refused[host]
	s.mu.Unlock()
	if refused {
		return nil, &net.OpError{Op: "dial", Net: network, Err: fmt.Errorf("connection refused (%s)", addr)}
	}
	if port != "443" || !slices.Contains(Hosts, host) {
		s.t.Errorf("用意していない接続先への接続: %s", addr)
		return nil, &net.OpError{Op: "dial", Net: network, Err: fmt.Errorf("unexpected address %s", addr)}
	}
	var d net.Dialer
	return d.DialContext(ctx, network, s.http.Listener.Addr().String())
}

// Refuse は、host への接続を拒む。
func (s *Server) Refuse(host string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refused[host] = true
}

// Handle は、rawURL への要求の応答を決める。path は書かれた符号化のまま比べ、クエリは比べない。
func (s *Server) Handle(rawURL string, h http.HandlerFunc) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.handlers[strings.TrimPrefix(rawURL, "https://")] = h
}

// Requests は、受け取った要求を順に返す。
func (s *Server) Requests() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.requests)
}

// URLs は、受け取った要求の URL を順に返す。
func (s *Server) URLs() []string {
	var urls []string
	for _, r := range s.Requests() {
		urls = append(urls, r.URL)
	}
	return urls
}

// Dials は、接続しようとした接続先（host:port）を順に返す。
func (s *Server) Dials() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.dials)
}

// Reset は、要求と接続の記録を消す。
func (s *Server) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests, s.dials = nil, nil
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	key := r.Host + r.URL.EscapedPath()
	full := "https://" + r.Host + r.RequestURI
	s.mu.Lock()
	s.requests = append(s.requests, Request{URL: full, Header: r.Header.Clone()})
	h := s.handlers[key]
	s.mu.Unlock()
	if h == nil {
		s.t.Errorf("用意していない要求: %s", full)
		http.Error(w, "not prepared", http.StatusNotImplemented)
		return
	}
	h(w, r)
}

// ReleaseURL は、リリースを確かめる URL を返す。
func ReleaseURL(tag string) string {
	return "https://" + APIHost + "/repos/kznagamori/go_MarkView/releases/tags/" + url.PathEscape(tag)
}

// ArchiveURL は、ソースアーカイブの URL を返す。
func ArchiveURL(tag string) string {
	return "https://" + CodeloadHost + "/kznagamori/go_MarkView/tar.gz/refs/tags/" + url.PathEscape(tag)
}

// ReleaseHandler は、公開済みのリリースの応答を返す。
func ReleaseHandler(tag string, prerelease, draft bool) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": 1, "tag_name": tag, "name": tag, "draft": draft, "prerelease": prerelease,
			"html_url": "https://github.com/kznagamori/go_MarkView/releases/tag/" + url.PathEscape(tag),
		})
	}
}

// BytesHandler は、data をそのまま返す。
func BytesHandler(contentType string, data []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", contentType)
		_, _ = w.Write(data)
	}
}

// StatusHandler は、状態の番号と本文だけを返す。
func StatusHandler(status int, header http.Header) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		for k, v := range header {
			w.Header()[k] = v
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"message":"error"}`))
	}
}

// Publish は、files（同期元のパスと内容）を、公開済みのリリース tag として用意する。
func (s *Server) Publish(tag string, files map[string][]byte) {
	s.Handle(ReleaseURL(tag), ReleaseHandler(tag, strings.Contains(tag, "-"), false))
	s.Handle(ArchiveURL(tag), BytesHandler("application/x-gzip", Archive(tag, files)))
}

// Archive は、GitHub と同じ形（先頭のフォルダーと pax_global_header がある）の tar.gz を作る。
func Archive(tag string, files map[string][]byte) []byte {
	top := "go_MarkView-" + strings.TrimPrefix(tag, "v") + "/"
	entries := []tar.Header{
		{Typeflag: tar.TypeXGlobalHeader, Name: "pax_global_header", PAXRecords: map[string]string{"comment": strings.Repeat("0", 40)}},
		{Typeflag: tar.TypeDir, Name: top, Mode: 0o755},
	}
	names := make([]string, 0, len(files))
	dirs := map[string]bool{}
	for name := range files {
		names = append(names, name)
		for i, c := range name {
			if c == '/' {
				dirs[name[:i+1]] = true
			}
		}
	}
	for d := range dirs {
		entries = append(entries, tar.Header{Typeflag: tar.TypeDir, Name: top + d, Mode: 0o755})
	}
	slices.SortFunc(entries[2:], func(a, b tar.Header) int { return strings.Compare(a.Name, b.Name) })
	slices.Sort(names)
	for _, name := range names {
		entries = append(entries, tar.Header{Typeflag: tar.TypeReg, Name: top + name, Mode: 0o644, Size: int64(len(files[name]))})
	}
	return TarGz(entries, func(h tar.Header) []byte { return files[strings.TrimPrefix(h.Name, top)] })
}

// TarGz は、entries を順に書いた tar.gz を作る。body は、ふつうのファイルの内容を返す。
func TarGz(entries []tar.Header, body func(tar.Header) []byte) []byte {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	for _, h := range entries {
		if err := tw.WriteHeader(&h); err != nil {
			panic(fmt.Sprintf("tar のヘッダー %q: %v", h.Name, err))
		}
		if h.Typeflag == tar.TypeReg {
			if _, err := tw.Write(body(h)); err != nil {
				panic(fmt.Sprintf("tar の内容 %q: %v", h.Name, err))
			}
		}
	}
	if err := tw.Close(); err != nil {
		panic(err)
	}
	if err := zw.Close(); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

// certificate は、Hosts の証明書と、それを信頼する一覧を作る。
func certificate(t testing.TB) (tls.Certificate, *x509.CertPool) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "MarkViewKit test"},
		DNSNames:     Hosts,
		IPAddresses:  []net.IP{net.IPv4(127, 0, 0, 1)},
		NotBefore:    time.Unix(0, 0), NotAfter: time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC),
		KeyUsage:    x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IsCA:        true, BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(leaf)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: leaf}, pool
}
