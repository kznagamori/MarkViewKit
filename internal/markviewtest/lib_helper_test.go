package markviewtest

// このファイルは、生成ライブラリの単体テスト（T-42〜T-81）で使う準備と、結果を読む関数を持つ。

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/kznagamori/MarkViewKit/internal/testenv"
	"github.com/kznagamori/MarkViewKit/markview"
)

// ---- 変換と、結果の読み取り ----

// libNotice は、変換時のエラーの通知1件。
type libNotice struct {
	Kind    string
	Line    int
	Code    string
	Message string
}

// libView は、テストが View から読む値。
type libView struct {
	Theme         string
	GitHubView    bool
	MermaidStyle  string
	MermaidColor  string
	PlantUMLStyle string
	PlantUMLColor string
	WaveDromStyle string
	FrontMatter   string

	Key           string
	Mermaid       bool
	PlantUML      bool
	WaveDrom      bool
	Math          bool
	AllowExternal bool
	FrameURL      string
	Platform      string
	Notices       []libNotice
}

// libViewOf は、View の値を読む。フィールドの名前が変わったら、この関数だけを直す。
func libViewOf(res *markview.Result) libView {
	v := res.View
	out := libView{
		Theme:         v.Settings.Theme,
		GitHubView:    v.Settings.GitHubView,
		MermaidStyle:  v.Settings.MermaidStyle,
		MermaidColor:  v.Settings.MermaidColor,
		PlantUMLStyle: v.Settings.PlantUMLStyle,
		PlantUMLColor: v.Settings.PlantUMLColor,
		WaveDromStyle: v.Settings.WaveDromStyle,
		FrontMatter:   v.Settings.FrontMatter,
		Key:           v.RefKey,
		Mermaid:       v.NeedsMermaid,
		PlantUML:      v.NeedsPlantUML,
		WaveDrom:      v.NeedsWaveDrom,
		Math:          v.NeedsMath,
		AllowExternal: v.AllowExternalImages,
		FrameURL:      v.FrameURL,
		Platform:      v.Platform,
	}
	for _, e := range v.Errors {
		out.Notices = append(out.Notices, libNotice{e.Kind, e.Line, e.Code, e.Message})
	}
	return out
}

var libKeyPattern = regexp.MustCompile(`^[0-9a-f]{16}$`)

// libRenderRaw は、依頼をそのまま渡して変換する。失敗したらテストを止める。
func libRenderRaw(t testing.TB, kit *markview.Kit, req markview.Request) *markview.Result {
	t.Helper()
	res, err := kit.Render(req)
	if err != nil {
		t.Fatalf("Render が失敗した: %v\n本文:\n%s", err, req.Source)
	}
	if res == nil {
		t.Fatalf("Render がエラーなしで nil を返した\n本文:\n%s", req.Source)
	}
	if key := libViewOf(res).Key; !libKeyPattern.MatchString(key) {
		t.Fatalf("View の鍵 = %q, want 16桁の16進数", key)
	}
	return res
}

// libRender は、libRenderRaw と同じ。テーマを確かめないテストで使い、省略されたテーマを light にして、
// OS の設定を調べさせない。
func libRender(t testing.TB, kit *markview.Kit, req markview.Request) *markview.Result {
	t.Helper()
	if req.Settings.Theme == "" {
		req.Settings.Theme = "light"
	}
	return libRenderRaw(t, kit, req)
}

// libRenderWithin は、決めた時間の中で変換する。終わらなければテストを止める。
func libRenderWithin(t testing.TB, kit *markview.Kit, req markview.Request, limit time.Duration) *markview.Result {
	t.Helper()
	type answer struct {
		res *markview.Result
		err error
	}
	done := make(chan answer, 1)
	go func() {
		res, err := kit.Render(req)
		done <- answer{res, err}
	}()
	select {
	case a := <-done:
		if a.err != nil || a.res == nil {
			t.Fatalf("Render = %v, %v, want 結果", a.res, a.err)
		}
		return a.res
	case <-time.After(limit):
		t.Fatalf("Render が %v の中で終わらない", limit)
		return nil
	}
}

// libAt3 は、3行目から content が始まる本文を作る（1行目は見出し、2行目は空行）。
func libAt3(content string) string { return "# 見出し\n\n" + content + "\n" }

const libAlt = "代替テキスト"

// libMarkdownImage は、Markdown の画像記法を作る。
func libMarkdownImage(src string) string { return "![" + libAlt + "](" + src + ")" }

// libHTMLImage は、生 HTML の画像を作る。
func libHTMLImage(src string) string { return `<img src="` + src + `" alt="` + libAlt + `">` }

// ---- HTML の構文解析 ----

// libParse は、本文の HTML を構文解析し、全体を子に持つ要素を返す。
func libParse(t testing.TB, fragment string) *html.Node {
	t.Helper()
	root, err := libParseHTML(fragment)
	if err != nil {
		t.Fatalf("HTML を構文解析できない: %v\n%s", err, fragment)
	}
	return root
}

func libParseHTML(fragment string) (*html.Node, error) {
	root := &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div}
	nodes, err := html.ParseFragment(strings.NewReader(fragment), &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
	if err != nil {
		return nil, err
	}
	for _, n := range nodes {
		root.AppendChild(n)
	}
	return root, nil
}

// libAll は、root の下の要素のうち、match が真のものを文書の順に返す。
func libAll(root *html.Node, match func(*html.Node) bool) []*html.Node {
	var out []*html.Node
	for n := range root.Descendants() {
		if n.Type == html.ElementNode && match(n) {
			out = append(out, n)
		}
	}
	return out
}

// libTag は、名前が tag の要素を選ぶ。
func libTag(tag string) func(*html.Node) bool {
	return func(n *html.Node) bool { return n.Data == tag }
}

// libClass は、クラス class を持つ tag の要素を選ぶ。
func libClass(tag, class string) func(*html.Node) bool {
	return func(n *html.Node) bool {
		v, _ := libAttr(n, "class")
		return n.Data == tag && slices.Contains(strings.Fields(v), class)
	}
}

// libHas は、属性 key を持つ要素を選ぶ。
func libHas(key string) func(*html.Node) bool {
	return func(n *html.Node) bool { _, ok := libAttr(n, key); return ok }
}

// libAttr は、要素の属性の値を返す。
func libAttr(n *html.Node, key string) (string, bool) {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val, true
		}
	}
	return "", false
}

// libText は、要素の中の文字をつなぐ。
func libText(n *html.Node) string {
	var b strings.Builder
	for c := range n.Descendants() {
		if c.Type == html.TextNode {
			b.WriteString(c.Data)
		}
	}
	return b.String()
}

// libOne は、match に合う要素がちょうど1つであることを確かめて返す。
func libOne(t testing.TB, root *html.Node, what string, match func(*html.Node) bool) *html.Node {
	t.Helper()
	got := libAll(root, match)
	if len(got) != 1 {
		t.Fatalf("%s = %d 個, want 1 個\nHTML:\n%s", what, len(got), libHTML(root))
	}
	return got[0]
}

// libHTML は、失敗の表示のために HTML を書き出す。
func libHTML(root *html.Node) string {
	var b bytes.Buffer
	for c := range root.ChildNodes() {
		if err := html.Render(&b, c); err != nil {
			return err.Error()
		}
	}
	return b.String()
}

// libLines は、選んだ要素の data-mvk-line の行を返す。目印がないもの、View の鍵に合わないものは -1 とする。
func libLines(root *html.Node, key string, match func(*html.Node) bool) []int {
	var out []int
	for _, n := range libAll(root, match) {
		line := -1
		v, _ := libAttr(n, "data-mvk-line")
		if rest, ok := strings.CutPrefix(v, key+":"); ok {
			if i, err := strconv.Atoi(rest); err == nil && strconv.Itoa(i) == rest {
				line = i
			}
		}
		out = append(out, line)
	}
	return out
}

// libNoticeLines は、通知の行を返す。
func libNoticeLines(notices []libNotice) []int {
	var out []int
	for _, n := range notices {
		out = append(out, n.Line)
	}
	return out
}

var libFrame = libClass("span", "img-broken")

// libCandidate は、画像の URL の候補1つ。
type libCandidate struct {
	URL  string
	Desc string // srcset の添え書き（1x など）
}

// libSrcset は、srcset の値を候補に分ける。
func libSrcset(v string) []libCandidate {
	var out []libCandidate
	for _, part := range strings.Split(v, ", ") {
		if f := strings.Fields(part); len(f) > 0 {
			out = append(out, libCandidate{f[0], strings.Join(f[1:], " ")})
		}
	}
	return out
}

// libImageURLs は、HTML の中の画像の URL（img の src、srcset の候補）を文書の順に返す。
func libImageURLs(root *html.Node) []string {
	var out []string
	for _, n := range libAll(root, func(n *html.Node) bool { return n.Data == "img" || n.Data == "source" }) {
		if v, ok := libAttr(n, "src"); ok {
			out = append(out, v)
		}
		if v, ok := libAttr(n, "srcset"); ok {
			for _, c := range libSrcset(v) {
				out = append(out, c.URL)
			}
		}
	}
	return out
}

// ---- 配信 ----

// libResponse は、Middleware の応答。
type libResponse struct {
	Code   int
	Header http.Header
	Body   []byte
	Passed int // 利用アプリの処理が呼ばれた回数
}

// libAsk は、kit の Middleware に要求する。URL の形が正しくなければエラーを返す。
func libAsk(kit *markview.Kit, method, target string) (libResponse, error) {
	if _, err := url.ParseRequestURI(target); err != nil {
		return libResponse{}, fmt.Errorf("要求できない URL: %w", err)
	}
	passed := 0
	handler := kit.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		passed++
		_, _ = io.WriteString(w, "利用アプリの画面")
	}))
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(method, target, nil))
	return libResponse{w.Code, w.Result().Header, w.Body.Bytes(), passed}, nil
}

// libGet は、GET で要求し、利用アプリの処理に渡らないことを確かめる。
func libGet(t testing.TB, kit *markview.Kit, target string) libResponse {
	t.Helper()
	res, err := libAsk(kit, http.MethodGet, target)
	if err != nil {
		t.Fatal(err)
	}
	if res.Passed != 0 {
		t.Fatalf("%s: 利用アプリの処理に渡った", target)
	}
	return res
}

// libWantServed は、URL から want を取得できることを確かめる。
func libWantServed(t testing.TB, kit *markview.Kit, target string, want []byte) {
	t.Helper()
	res := libGet(t, kit, target)
	if res.Code != http.StatusOK || !bytes.Equal(res.Body, want) {
		t.Errorf("%s: 状態 = %d, 内容 = %d バイト, want 200 と、置いたファイルの %d バイト", target, res.Code, len(res.Body), len(want))
	}
}

// libWant404 は、URL が 404 になることを確かめ、応答の本文を返す。
func libWant404(t testing.TB, kit *markview.Kit, target string) []byte {
	t.Helper()
	res := libGet(t, kit, target)
	if res.Code != http.StatusNotFound {
		t.Errorf("%s: 状態 = %d, want 404", target, res.Code)
	}
	return res.Body
}

// ---- 検証用のファイル ----

// libFiles は、画像のテストで使う一時フォルダー。
type libFiles struct {
	root    string // base/ と outside/ の親。リンクをたどった後の絶対パス
	base    string
	outside string
}

// libNewFiles は、base/ と outside/ に、内容の違う小さな PNG を置く。
func libNewFiles(t testing.TB) *libFiles {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	f := &libFiles{root: root, base: filepath.Join(root, "base"), outside: filepath.Join(root, "outside")}
	for i, name := range []string{
		"base/images/a.png", "base/images/c.png", "base/images/図 1.png",
		"outside/a.png", "outside/b.png", "outside/c.png", "base2/c.png",
	} {
		f.write(t, name, libPNG(t, i))
	}
	f.write(t, "base/note.txt", []byte("メモ"))
	f.write(t, "base/a.txt", []byte("文字"))
	f.write(t, "outside/note.txt", []byte("外のメモ"))
	return f
}

func (f *libFiles) path(name string) string { return filepath.Join(f.root, filepath.FromSlash(name)) }

func (f *libFiles) write(t testing.TB, name string, data []byte) {
	t.Helper()
	p := f.path(name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func (f *libFiles) read(t testing.TB, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(f.path(name))
	if err != nil {
		t.Fatal(err)
	}
	if len(data) == 0 {
		t.Fatalf("%s が空である", name)
	}
	return data
}

func (f *libFiles) remove(t testing.TB, name string) {
	t.Helper()
	if err := os.Remove(f.path(name)); err != nil {
		t.Fatal(err)
	}
}

// symlink は、name の場所に target へのシンボリックリンクを作る。前にあったファイルは除く。
func (f *libFiles) symlink(t testing.TB, target, name string) {
	t.Helper()
	p := f.path(name)
	if err := os.RemoveAll(p); err != nil {
		t.Fatal(err)
	}
	testenv.Symlink(t, target, p)
}

// linkDir は、name の場所に、フォルダー target へのリンクを作る（Windows ではジャンクション）。
func (f *libFiles) linkDir(t testing.TB, target, name string) {
	t.Helper()
	p := f.path(name)
	if err := os.RemoveAll(p); err != nil {
		t.Fatal(err)
	}
	libLinkDir(t, target, p)
}

// libPNG は、番号ごとに色の違う小さな PNG を作る。
func libPNG(t testing.TB, n int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for i := range 4 {
		img.Set(i%2, i/2, color.RGBA{uint8(40 * n), uint8(255 - 20*n), uint8(60 * i), 255})
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

var libPathEscaper = strings.NewReplacer("%", "%25", " ", "%20", "(", "%28", ")", "%29")

// libPathText は、パスを画像記法に書ける文字にする。区切り文字は変えない。
func libPathText(path string) string { return libPathEscaper.Replace(path) }

// libSlashText は、区切り文字を / にしたパスを、画像記法に書ける文字にする。
func libSlashText(path string) string { return libPathText(filepath.ToSlash(path)) }

// ---- 画像の判定の確かめ方 ----

// 画像の通知のコード（D-32）。
const (
	libExternal   = "external-not-allowed"
	libShared     = "shared-folder"
	libOutside    = "outside-not-allowed"
	libUnreadable = "image-unreadable"
)

// libMessages は、コードごとの文（D-32）。
var libMessages = map[string]string{
	libExternal:   "External images are not allowed.",
	libShared:     "Images on network shares are not loaded.",
	libOutside:    "Images outside the base folder are not allowed.",
	libUnreadable: "The image could not be read.",
}

// libImageNotice は、3行目の画像の通知を作る。
func libImageNotice(code, src string) libNotice {
	return libNotice{Kind: "image", Line: 3, Code: code, Message: libMessages[code] + " (" + src + ")"}
}

// libWantNotices は、通知の一覧の全体を比べる。
func libWantNotices(t testing.TB, res *markview.Result, want ...libNotice) {
	t.Helper()
	if got := libViewOf(res).Notices; !slices.Equal(got, want) {
		t.Errorf("通知の一覧 = %+v, want %+v", got, want)
	}
}

// libWantFrame は、画像が枠1つに置き換わり、取得できる URL がないことを確かめる。
func libWantFrame(t testing.TB, res *markview.Result) {
	t.Helper()
	root := libParse(t, res.HTML)
	frames := libAll(root, libFrame)
	if len(frames) != 1 || libText(frames[0]) != libAlt {
		t.Errorf("枠 = %d 個, want 文字が %q の枠が1つ\nHTML:\n%s", len(frames), libAlt, res.HTML)
	}
	if n := len(libAll(root, libTag("img"))); n != 0 {
		t.Errorf("img = %d 個, want なし\nHTML:\n%s", n, res.HTML)
	}
	if urls := libImageURLs(root); len(urls) != 0 {
		t.Errorf("画像の URL = %q, want なし", urls)
	}
}

// libWantDenied は、3行目の画像1つが枠になり、通知が1件であることを確かめる。
func libWantDenied(t testing.TB, res *markview.Result, code, src string) {
	t.Helper()
	libWantFrame(t, res)
	libWantNotices(t, res, libImageNotice(code, src))
}

// libWantLoaded は、画像1つの内容が want と一致し、通知がないことを確かめる。
func libWantLoaded(t testing.TB, kit *markview.Kit, res *markview.Result, want []byte) {
	t.Helper()
	root := libParse(t, res.HTML)
	if n := len(libAll(root, libFrame)); n != 0 {
		t.Errorf("枠 = %d 個, want なし", n)
	}
	libWantNotices(t, res)
	urls := libImageURLs(root)
	if len(urls) != 1 {
		t.Errorf("画像の URL = %q, want 1つ\nHTML:\n%s", urls, res.HTML)
		return
	}
	libWantServed(t, kit, urls[0], want)
}

// libCheckImage は、3行目に画像記法で src を書いて変換し、結果を確かめる。code が空なら want の内容を読み込めること、
// 空でなければ枠と通知になることを確かめる。
func libCheckImage(t testing.TB, kit *markview.Kit, req markview.Request, src, code string, want []byte) {
	t.Helper()
	req.Source = libAt3(libMarkdownImage(src))
	res := libRender(t, kit, req)
	if code == "" {
		libWantLoaded(t, kit, res, want)
	} else {
		libWantDenied(t, res, code, src)
	}
}

// libAttrLeaks は、needles のどれかを含む属性を返す。大文字と小文字、区切り文字、% の符号化の違いを区別しない。
func libAttrLeaks(root *html.Node, needles []string) []string {
	plain := func(s string) string {
		if d, err := url.PathUnescape(s); err == nil {
			s = d
		}
		return strings.ToLower(strings.ReplaceAll(s, `\`, "/"))
	}
	var out []string
	for _, n := range libAll(root, func(*html.Node) bool { return true }) {
		for _, a := range n.Attr {
			for _, needle := range needles {
				if strings.Contains(plain(a.Val), plain(needle)) {
					out = append(out, fmt.Sprintf("<%s %s=%q>（%s を含む）", n.Data, a.Key, a.Val, needle))
				}
			}
		}
	}
	return out
}
