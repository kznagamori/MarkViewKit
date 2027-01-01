package markviewtest

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"mime"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/html"

	"github.com/kznagamori/MarkViewKit/internal/testenv"
	"github.com/kznagamori/MarkViewKit/markview"
)

var libImageURLPattern = regexp.MustCompile(`^/__markview/image/([A-Za-z0-9_-]+)\.([0-9a-f]{64})\?v=([^&]+)$`)

// libFlip は、文字列の i 番目の文字を、別の文字に変える。どちらの文字も、base64 と16進数で使える。
func libFlip(s string, i int) string {
	c := "0"
	if s[i] == '0' {
		c = "1"
	}
	return s[:i] + c + s[i+1:]
}

// T-74: 署名の合わない画像の要求を、どれも同じ 404 にすることを確かめる。
func TestT74_BadSignatureIs404(t *testing.T) {
	const prefix = "/__markview/image/"
	f := libNewFiles(t)
	f.write(t, "base/secret.txt", []byte(libSecret))
	kit := markview.New()
	split := func(src string) (target, content, sign, version string) {
		t.Helper()
		target = libImageURL(t, kit, f, src)
		m := libImageURLPattern.FindStringSubmatch(target)
		if m == nil {
			t.Fatalf("画像の URL = %q, want <内容>.<署名>?v=<版> の形", target)
		}
		return target, m[1], m[2], m[3]
	}
	target, content, sign, version := split("images/a.png")
	_, other, otherSign, _ := split("images/c.png")
	want := f.read(t, "base/images/a.png")

	// 対照: 正しい URL は 200 になる。
	libWantServed(t, kit, target, want)
	libWantServed(t, kit, prefix+other+"."+otherSign+"?v=1", f.read(t, "base/images/c.png"))

	query := "?v=" + version
	bodies := map[string][]byte{}
	for _, c := range []struct {
		name, target string
		kit          *markview.Kit
	}{
		{"内容の1文字が違う", prefix + libFlip(content, len(content)/2) + "." + sign + query, kit},
		{"署名の先頭の1文字が違う", prefix + content + "." + libFlip(sign, 0) + query, kit},
		{"署名の末尾の1文字が違う", prefix + content + "." + libFlip(sign, len(sign)-1) + query, kit},
		{"署名がない", prefix + content + query, kit},
		{"署名が空", prefix + content + "." + query, kit},
		{"内容を入れ替える", prefix + other + "." + sign + query, kit},
		{"別の Kit", target, markview.New()},
		{"何もない", prefix, kit},
		{"パスをさかのぼる", prefix + "../../secret.txt", kit},
	} {
		t.Run(c.name, func(t *testing.T) { bodies[c.name] = libWant404(t, c.kit, c.target) })
	}
	first := bodies["何もない"]
	for name, body := range bodies {
		if !bytes.Equal(body, first) {
			t.Errorf("404 の本文が違う: %s = %q, 何もない = %q", name, body, first)
		}
	}
	t.Run("版の違いは確かめない", func(t *testing.T) {
		libWantServed(t, kit, prefix+content+"."+sign+"?v=other", want)
		libWantServed(t, kit, prefix+content+"."+sign, want)
	})
}

// T-76: 画像を書き換えたときだけ、URL の版が変わることを確かめる。
func TestT76_RewrittenImageChangesURL(t *testing.T) {
	const name = "base/images/a.png"
	version := func(t *testing.T, target string) string {
		t.Helper()
		u, err := url.Parse(target)
		if err != nil || u.Query().Get("v") == "" {
			t.Fatalf("URL = %q（%v）, want v の値がある", target, err)
		}
		return u.Query().Get("v")
	}
	for _, c := range []struct {
		name    string
		grow    bool          // 大きさも変える
		shift   time.Duration // 更新日時の進み
		rewrite bool
	}{
		{"何もしない", false, 0, false},
		{"大きさが違い、更新日時が同じ", true, 0, true},
		{"大きさが同じで、更新日時が1秒後", false, time.Second, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := libNewFiles(t)
			kit := markview.New()
			content := append(f.read(t, name), 'a') // 末尾に加えた文字は、PNG の表示に影響しない
			f.write(t, name, content)
			info, err := os.Stat(f.path(name))
			if err != nil {
				t.Fatal(err)
			}
			before := version(t, libImageURL(t, kit, f, "images/a.png"))
			if c.rewrite {
				content = slices.Clone(content)
				content[len(content)-1] = 'b'
				if c.grow {
					content = append(content, 'c')
				}
				f.write(t, name, content)
				at := info.ModTime().Add(c.shift)
				if err := os.Chtimes(f.path(name), at, at); err != nil {
					t.Fatal(err)
				}
			}
			target := libImageURL(t, kit, f, "images/a.png")
			if after := version(t, target); (after != before) != c.rewrite {
				t.Errorf("v の値: 前 = %q, 後 = %q, want 変わる = %v", before, after, c.rewrite)
			}
			libWantServed(t, kit, target, content)
		})
	}
}

// T-77: 画像の応答に、拡張子に合う種類と、安全のためのヘッダーを付けることを確かめる。
func TestT77_ImageHeaders(t *testing.T) {
	f := libNewFiles(t)
	kit := markview.New()
	for i, c := range []struct{ ext, kind string }{
		{".png", "image/png"}, {".jpg", "image/jpeg"}, {".jpeg", "image/jpeg"}, {".gif", "image/gif"},
		{".svg", "image/svg+xml"}, {".webp", "image/webp"}, {".avif", "image/avif"},
		{".bmp", "image/bmp"}, {".ico", "image/x-icon"}, {".PNG", "image/png"},
	} {
		t.Run(c.ext, func(t *testing.T) {
			// 内容から種類を推測すると、text/html になる。
			name := fmt.Sprintf("images/type%d%s", i, c.ext)
			content := []byte(fmt.Sprintf("<html><script>alert(%d)</script></html>", i))
			f.write(t, "base/"+name, content)
			target := libImageURL(t, kit, f, name)
			libWantServed(t, kit, target, content)
			get := libGet(t, kit, target)
			for key, want := range map[string]string{
				"Content-Type":            c.kind,
				"X-Content-Type-Options":  "nosniff",
				"Content-Security-Policy": "sandbox",
				"Cache-Control":           "no-store",
			} {
				if got := get.Header.Values(key); !slices.Equal(got, []string{want}) {
					t.Errorf("%s = %q, want %q", key, got, want)
				}
			}
			head, err := libAsk(kit, http.MethodHead, target)
			if err != nil {
				t.Fatal(err)
			}
			if head.Code != http.StatusOK || len(head.Body) != 0 || head.Passed != 0 || !reflect.DeepEqual(head.Header, get.Header) {
				t.Errorf("HEAD: 状態 = %d, 本文 = %d バイト, ヘッダー = %v, want 200、0 バイト、%v", head.Code, len(head.Body), head.Header, get.Header)
			}
			for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
				res, err := libAsk(kit, method, target)
				if err != nil {
					t.Fatal(err)
				}
				if res.Code/100 == 2 || bytes.Contains(res.Body, content) || res.Passed != 0 {
					t.Errorf("%s: 状態 = %d, 本文 = %q, 利用アプリ = %d 回, want 失敗と、画像ではない本文", method, res.Code, res.Body, res.Passed)
				}
			}
		})
	}
}

// T-78: ライブラリの URL だけを処理し、ほかの要求と応答を変えずに利用アプリに渡すことを確かめる。
func TestT78_OnlyLibraryURLsAreHandled(t *testing.T) {
	kit := markview.New()
	t.Run("利用アプリに渡す", func(t *testing.T) {
		for _, target := range []string{"/", "/index.html", "/__markviewer/a", "/assets/__markview/a"} {
			calls := 0
			handler := kit.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Error(err)
				}
				got := []string{r.Method, r.URL.String(), r.Host, r.Header.Get("X-App"), string(body)}
				if want := []string{"POST", target + "?q=1", "app.example", "要求", "内容"}; !slices.Equal(got, want) {
					t.Errorf("%s: 利用アプリに届いた要求 = %q, want %q", target, got, want)
				}
				w.Header().Set("X-App", "応答")
				w.WriteHeader(http.StatusTeapot)
				_, _ = io.WriteString(w, "利用アプリの画面")
			}))
			r := httptest.NewRequest(http.MethodPost, target+"?q=1", strings.NewReader("内容"))
			r.Host = "app.example"
			r.Header.Set("X-App", "要求")
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			if calls != 1 {
				t.Errorf("%s: 利用アプリの処理 = %d 回, want 1回", target, calls)
			}
			if w.Code != http.StatusTeapot || w.Body.String() != "利用アプリの画面" || !reflect.DeepEqual(w.Result().Header["X-App"], []string{"応答"}) ||
				len(w.Header()) != 1 {
				t.Errorf("%s: 応答 = %d %v %q, want 利用アプリの応答のまま", target, w.Code, w.Header(), w.Body)
			}
		}
	})
	t.Run("ない URL", func(t *testing.T) {
		prefix, hash := libFrameBase(t, kit)
		libWant404(t, kit, "/__markview/none")
		libWant404(t, kit, "/__markview/")
		libWant404(t, kit, strings.Replace(prefix, hash, libFlip(hash, 0), 1)+"frame.html")
		// 対照: 正しいハッシュなら 200 になる。
		if res := libGet(t, kit, prefix+"frame.html"); res.Code != http.StatusOK {
			t.Errorf("対照: 正しいハッシュの frame.html = %d, want 200", res.Code)
		}
	})
	t.Run("markview.js", func(t *testing.T) {
		if res := libGet(t, kit, "/__markview/markview.js"); res.Code != http.StatusOK || len(res.Body) == 0 {
			t.Errorf("状態 = %d, 本文 = %d バイト, want 200 と、空でない本文", res.Code, len(res.Body))
		}
	})
}

// libFrameBase は、View の frame.html の URL から、同梱ファイルの場所（/ で終わる）とハッシュを返す。
func libFrameBase(t *testing.T, kit *markview.Kit) (prefix, hash string) {
	t.Helper()
	frame := libViewOf(libRender(t, kit, markview.Request{Source: "本文"})).FrameURL
	m := libFrameURLPattern.FindStringSubmatch(frame)
	if m == nil {
		t.Fatalf("frame.html の URL = %q, want /__markview/a/<ハッシュ>/frame.html?images=…", frame)
	}
	return "/__markview/a/" + m[1] + "/", m[1]
}

// libFileList は、fsys のファイルの一覧を返す。1つもなければ失敗にする。
func libFileList(t *testing.T, what string, fsys fs.FS) []string {
	t.Helper()
	var out []string
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			out = append(out, p)
		}
		return err
	})
	if err != nil {
		t.Fatalf("%sの一覧を作れない: %v", what, err)
	}
	if len(out) == 0 {
		t.Fatalf("%sにファイルがない", what)
	}
	slices.Sort(out)
	return out
}

// T-79: 同梱のファイルを、すべて正しい内容、種類、キャッシュの指定で配信することを確かめる。
func TestT79_AssetsAreServed(t *testing.T) {
	kit := markview.New()
	files := libFileList(t, "Assets()", markview.Assets())
	prefix, _ := libFrameBase(t, kit)

	type kind struct{ media, charset string }
	kinds := map[string]kind{
		".js": {"text/javascript", "utf-8"}, ".mjs": {"text/javascript", "utf-8"},
		".css": {"text/css", "utf-8"}, ".html": {"text/html", "utf-8"},
		".woff2": {"font/woff2", ""}, ".woff": {"font/woff", ""}, ".ttf": {"font/ttf", ""},
		".json": {"application/json", ""}, ".txt": {"text/plain", "utf-8"},
	}
	check := func(target, name, cache string) {
		t.Helper()
		want, err := fs.ReadFile(markview.Assets(), name)
		if err != nil {
			t.Fatal(err)
		}
		res := libGet(t, kit, target)
		if res.Code != http.StatusOK || !bytes.Equal(res.Body, want) {
			t.Errorf("%s: 状態 = %d, 内容 = %d バイト, want 200 と、Assets() の %d バイト", target, res.Code, len(res.Body), len(want))
		}
		if got := res.Header.Values("X-Content-Type-Options"); !slices.Equal(got, []string{"nosniff"}) {
			t.Errorf("%s: X-Content-Type-Options = %q, want nosniff", target, got)
		}
		wantKind, ok := kinds[path.Ext(name)]
		if !ok {
			wantKind = kind{"application/octet-stream", ""}
		}
		media, params, err := mime.ParseMediaType(res.Header.Get("Content-Type"))
		if err != nil || media != wantKind.media || strings.ToLower(params["charset"]) != wantKind.charset {
			t.Errorf("%s: Content-Type = %q, want %+v", target, res.Header.Get("Content-Type"), wantKind)
		}
		if got := res.Header.Values("Cache-Control"); !slices.Equal(got, []string{cache}) {
			t.Errorf("%s: Cache-Control = %q, want %q", target, got, cache)
		}
	}
	seen := map[string]bool{}
	for _, name := range files {
		ext := path.Ext(name)
		if _, ok := kinds[ext]; !ok {
			ext = "そのほか"
		}
		seen[ext] = true
		target := prefix + (&url.URL{Path: name}).EscapedPath()
		if name == "frame.html" {
			check(target+"?images=self", name, "no-store")
		} else {
			check(target, name, "public, max-age=31536000, immutable")
		}
	}
	check("/__markview/markview.js", "markview.js", "no-cache")
	// 表のどの種類のファイルも、1つ以上確かめている。
	for _, ext := range append(slices.Collect(maps.Keys(kinds)), "そのほか") {
		if !seen[ext] {
			t.Errorf("同梱のファイルに、種類 %s がない", ext)
		}
	}
}

// libCSP は、CSP を、指定の名前と、並べ替えた値に分ける。同じ名前が2つあれば失敗にする。
func libCSP(t *testing.T, where, policy string) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	for _, d := range strings.Split(policy, ";") {
		f := strings.Fields(d)
		if len(f) == 0 {
			continue
		}
		if _, ok := out[f[0]]; ok {
			t.Errorf("%s: %s が2つある", where, f[0])
		}
		out[f[0]] = slices.Sorted(slices.Values(f[1:]))
	}
	return out
}

// T-80: iframe の中身の CSP が、許可に合い、応答のヘッダーと <meta> の両方にあることを確かめる。
func TestT80_FrameCSP(t *testing.T) {
	policy := func(images ...string) map[string][]string {
		return map[string][]string{
			"default-src": {"'none'"},
			"script-src":  {"'self'", "'wasm-unsafe-eval'"},
			"style-src":   {"'self'", "'unsafe-inline'"},
			"font-src":    {"'self'", "data:"},
			"img-src":     slices.Sorted(slices.Values(append([]string{"'self'", "data:"}, images...))),
			"connect-src": {"'none'"},
			"form-action": {"'none'"},
			"base-uri":    {"'none'"},
		}
	}
	self, external := policy(), policy("http:", "https:")
	kit := markview.New()
	prefix, _ := libFrameBase(t, kit)
	for _, c := range []struct {
		name, query string
		want        map[string][]string
	}{
		{"self", "?images=self", self},
		{"external", "?images=external", external},
		{"値なし", "", self},
		{"ほかの値", "?images=other", self},
		{"2つの値", "?images=self&images=external", self},
	} {
		t.Run(c.name, func(t *testing.T) {
			res := libGet(t, kit, prefix+"frame.html"+c.query)
			if res.Code != http.StatusOK {
				t.Fatalf("状態 = %d, want 200", res.Code)
			}
			headers := res.Header.Values("Content-Security-Policy")
			if len(headers) != 1 {
				t.Fatalf("ヘッダーの CSP = %q, want 1つ", headers)
			}
			if got := libCSP(t, "ヘッダー", headers[0]); !reflect.DeepEqual(got, c.want) {
				t.Errorf("ヘッダーの CSP\n got  %v\n want %v", got, c.want)
			}
			doc, err := html.Parse(bytes.NewReader(res.Body))
			if err != nil {
				t.Fatal(err)
			}
			isCSP := func(n *html.Node) bool {
				return n.Data == "meta" && strings.EqualFold(libFirst(libAttr(n, "http-equiv")), "Content-Security-Policy")
			}
			isLoad := func(n *html.Node) bool { return slices.Contains([]string{"script", "link", "style"}, n.Data) }
			meta := libOne(t, doc, "CSP の meta", isCSP)
			if meta.Parent.Data != "head" {
				t.Errorf("CSP の meta の親 = <%s>, want <head>", meta.Parent.Data)
			}
			if got := libCSP(t, "meta", libFirst(libAttr(meta, "content"))); !reflect.DeepEqual(got, c.want) {
				t.Errorf("meta の CSP\n got  %v\n want %v", got, c.want)
			}
			order := libAll(doc, func(n *html.Node) bool { return isCSP(n) || isLoad(n) })
			if len(order) < 2 || order[0] != meta {
				t.Errorf("CSP の meta が、最初のスクリプトと CSS の読み込みより前にない（読み込み = %d 個）", len(order)-1)
			}
		})
	}
}

// T-81: 同梱のファイルに不足がなく、CSS と JavaScript の一覧が正しく、独立したフォントが KaTeX だけであることを確かめる。
func TestT81_AssetsAreComplete(t *testing.T) {
	assets := markview.Assets()
	files := libFileList(t, "Assets()", assets)
	t.Run("一覧", func(t *testing.T) {
		disk := libFileList(t, "markview/assets/", os.DirFS(filepath.Join(testenv.Root(t), "markview", "assets")))
		for _, name := range disk {
			if !slices.Contains(files, name) {
				t.Errorf("Assets() に %s がない", name)
			}
		}
		for _, name := range files {
			if !slices.Contains(disk, name) {
				t.Errorf("markview/assets/ に %s がない", name)
			}
		}
	})
	t.Run("CSS と JavaScript", func(t *testing.T) {
		if got, want := slices.Sorted(slices.Values(markview.Scripts())), []string{"frame.js", "markview.js"}; !slices.Equal(got, want) {
			t.Errorf("Scripts() = %q, want %q", got, want)
		}
		for _, name := range slices.Concat(markview.StyleSheets(), markview.Scripts()) {
			if !slices.Contains(files, name) {
				t.Errorf("Assets() に %s がない", name)
			}
		}
		data, err := fs.ReadFile(assets, "frame.html")
		if err != nil {
			t.Fatal(err)
		}
		doc, err := html.Parse(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		var sheets []string
		for _, n := range libAll(doc, libTag("link")) {
			if slices.Contains(strings.Fields(strings.ToLower(libFirst(libAttr(n, "rel")))), "stylesheet") {
				sheets = append(sheets, path.Clean(libFirst(libAttr(n, "href"))))
			}
		}
		if len(sheets) == 0 || !slices.Equal(markview.StyleSheets(), sheets) {
			t.Errorf("StyleSheets() = %q, want frame.html が読み込む順の %q", markview.StyleSheets(), sheets)
		}
	})
	t.Run("フォント", func(t *testing.T) {
		count := 0
		for _, name := range files {
			if !slices.Contains([]string{".ttf", ".woff", ".woff2", ".otf", ".eot"}, strings.ToLower(path.Ext(name))) {
				continue
			}
			count++
			if path.Dir(name) != "lib/katex/fonts" || !strings.HasPrefix(path.Base(name), "KaTeX_") {
				t.Errorf("KaTeX ではないフォントがある: %s", name)
			}
		}
		if count != 60 {
			t.Errorf("フォント = %d 個, want 60個（v1.2.0）", count)
		}
	})
}
