package markviewtest

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"net/url"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kznagamori/MarkViewKit/markview"
)

// T-62: 基準フォルダーの中の画像を、どの書き方でも読み込み、絶対パスを HTML に出さないことを確かめる。
func TestT62_ImagesInsideBaseDir(t *testing.T) {
	f := libNewFiles(t)
	kit := markview.New()
	data := "data:image/png;base64," + base64.StdEncoding.EncodeToString(libPNG(t, 9))
	for _, c := range []struct{ name, content, file string }{
		{"画像記法", "![図](./images/a.png)", "base/images/a.png"},
		{"img", `<img src="images/a.png">`, "base/images/a.png"},
		{"image", `<image src="images/a.png">`, "base/images/a.png"},
		{"source", "<picture>\n<source srcset=\"images/a.png\">\n<img src=\"images/c.png\">\n</picture>", "base/images/a.png"},
		{"符号化した名前", "![図](images/%E5%9B%B3%201.png)", "base/images/図 1.png"},
		{"途中の ..", "![図](images/../images/a.png)", "base/images/a.png"},
		{"data:", "![図](" + data + ")", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			res := libRender(t, kit, markview.Request{Source: libAt3(c.content), BaseDir: f.base})
			root := libParse(t, res.HTML)
			libWantNotices(t, res)
			if leaks := libAttrLeaks(root, []string{f.base}); len(leaks) != 0 || strings.Contains(libText(root), f.base) {
				t.Errorf("HTML に基準フォルダーの絶対パスがある: %q", leaks)
			}
			urls := libImageURLs(root)
			switch {
			case len(urls) == 0:
				t.Fatalf("画像の URL がない\n%s", res.HTML)
			case c.file == "":
				if !slices.Equal(urls, []string{data}) {
					t.Errorf("URL = %q, want %q", urls, data)
				}
			default:
				libWantServed(t, kit, urls[0], f.read(t, c.file)) // source は、img より前にある
			}
		})
	}
}

// libImageCase は、許可がないときに読み込まない画像（T-63 の表の行）。
type libImageCase struct {
	name, src    string
	code         string
	noBase       bool   // BaseDir を指定しない
	markdownOnly bool   // 生 HTML では、サニタイズで URL が除かれる
	message      string // 詳細メッセージの中の URL。空なら src と同じ
}

func libDeniedImages(f *libFiles) []libImageCase {
	return []libImageCase{
		{name: "外部", src: "https://example.com/a.png", code: libExternal},
		{name: "大文字の外部", src: "HTTP://example.com/a.png", code: libExternal, message: "http://example.com/a.png"},
		{name: "共有フォルダー", src: "//server/share/a.png", code: libShared},
		{name: "BaseDir なし", src: "a.png", code: libUnreadable, noBase: true},
		{name: "外の相対パス", src: "../outside/b.png", code: libOutside},
		{name: "外の絶対パス", src: libSlashText(f.path("outside/b.png")), code: libOutside, markdownOnly: runtime.GOOS == "windows"},
		{name: "ないファイル", src: "none.png", code: libUnreadable},
		{name: "画像ではないファイル", src: "note.txt", code: libUnreadable},
		{name: "フォルダー", src: "images/", code: libUnreadable},
		{name: "file:", src: "file:///a.png", code: libUnreadable, markdownOnly: true},
	}
}

// render は、画像を content の書き方で3行目に書いて変換する。
func (c libImageCase) render(t *testing.T, f *libFiles, write func(string) string) *markview.Result {
	t.Helper()
	req := markview.Request{Source: libAt3(write(c.src)), BaseDir: f.base}
	if c.noBase {
		req.BaseDir = ""
	}
	return libRender(t, markview.New(), req)
}

// T-63: 読み込まない画像を枠に置き換え、理由に合うコードと詳細メッセージを付けることを確かめる。
func TestT63_DeniedImagesBecomeFrames(t *testing.T) {
	f := libNewFiles(t)
	for _, c := range libDeniedImages(f) {
		message := c.src
		if c.message != "" {
			message = c.message
		}
		t.Run(c.name+"/画像記法", func(t *testing.T) {
			libWantDenied(t, c.render(t, f, libMarkdownImage), c.code, message)
		})
		if c.markdownOnly {
			continue
		}
		t.Run(c.name+"/img", func(t *testing.T) {
			libWantDenied(t, c.render(t, f, libHTMLImage), c.code, message)
		})
	}
}

// T-64: 複数の理由に当たる画像を、決めた順序で判定することを確かめる。
func TestT64_JudgementOrder(t *testing.T) {
	f := libNewFiles(t)
	kit := markview.New()
	absolute := libSlashText(f.path("outside/b.png"))
	for _, c := range []struct {
		name, src string
		req       markview.Request
		code      string
	}{
		{"共有フォルダーの画像ではないファイル", "//server/share/a.txt", markview.Request{BaseDir: f.base, AllowOutsideImages: true, AllowExternalImages: true}, libShared},
		{"許可なし/外にある画像", "../outside/b.png", markview.Request{BaseDir: f.base}, libOutside},
		{"許可なし/外にない画像", "../outside/none.png", markview.Request{BaseDir: f.base}, libOutside},
		{"許可なし/外にある画像ではないファイル", "../outside/note.txt", markview.Request{BaseDir: f.base}, libOutside},
		{"許可あり/外にない画像", "../outside/none.png", markview.Request{BaseDir: f.base, AllowOutsideImages: true}, libUnreadable},
		{"許可あり/外にある画像ではないファイル", "../outside/note.txt", markview.Request{BaseDir: f.base, AllowOutsideImages: true}, libUnreadable},
		{"BaseDir なしの絶対パス", absolute, markview.Request{}, libOutside},
		{"対照: BaseDir なしの絶対パスで許可あり", absolute, markview.Request{AllowOutsideImages: true}, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			libCheckImage(t, kit, c.req, c.src, c.code, f.read(t, "outside/b.png"))
		})
	}
}

// T-65: リンクをたどった後の場所で中か外かを判定し、外の画像は許可があるときだけ読み込むことを確かめる。
func TestT65_OutsideImagesNeedPermission(t *testing.T) {
	for _, c := range []struct {
		name    string
		prepare func(*testing.T, *libFiles)
		src     func(*libFiles) string
		base    string // 指定する基準フォルダー。空なら base
		denied  string // 許可なしのときのコード。空なら読み込む
		file    string
	}{
		{name: "相対パスの外", src: func(*libFiles) string { return "../outside/b.png" }, denied: libOutside, file: "outside/b.png"},
		{name: "絶対パスの外", src: func(f *libFiles) string { return libSlashText(f.path("outside/b.png")) }, denied: libOutside, file: "outside/b.png"},
		{name: "外の画像へのシンボリックリンク",
			prepare: func(t *testing.T, f *libFiles) { f.symlink(t, f.path("outside/b.png"), "base/s.png") },
			src:     func(*libFiles) string { return "s.png" }, denied: libOutside, file: "outside/b.png"},
		{name: "外のフォルダーへのリンクの下",
			prepare: func(t *testing.T, f *libFiles) { f.linkDir(t, f.outside, "base/out") },
			src:     func(*libFiles) string { return "out/b.png" }, denied: libOutside, file: "outside/b.png"},
		{name: "中のフォルダーへのリンクの下",
			prepare: func(t *testing.T, f *libFiles) { f.linkDir(t, f.path("base/images"), "base/in") },
			src:     func(*libFiles) string { return "in/a.png" }, file: "base/images/a.png"},
		{name: "絶対パスの中", src: func(f *libFiles) string { return libSlashText(f.path("base/images/a.png")) }, file: "base/images/a.png"},
		{name: "外にある中へのリンクの下",
			prepare: func(t *testing.T, f *libFiles) { f.linkDir(t, f.path("base/images"), "link") },
			src:     func(*libFiles) string { return "../link/a.png" }, denied: libOutside, file: "base/images/a.png"},
		{name: "名前の先頭が同じフォルダー", src: func(*libFiles) string { return "../base2/c.png" }, denied: libOutside, file: "base2/c.png"},
		{name: "基準フォルダーがリンク",
			prepare: func(t *testing.T, f *libFiles) { f.linkDir(t, f.base, "baselink") },
			src:     func(*libFiles) string { return "images/a.png" }, base: "baselink", file: "base/images/a.png"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := libNewFiles(t)
			if c.prepare != nil {
				c.prepare(t, f)
			}
			base := f.base
			if c.base != "" {
				base = f.path(c.base)
			}
			kit, want := markview.New(), f.read(t, c.file)
			t.Run("許可なし", func(t *testing.T) {
				libCheckImage(t, kit, markview.Request{BaseDir: base}, c.src(f), c.denied, want)
			})
			t.Run("許可あり", func(t *testing.T) {
				libCheckImage(t, kit, markview.Request{BaseDir: base, AllowOutsideImages: true}, c.src(f), "", want)
			})
		})
	}
}

// T-66: 共有フォルダーのパスは、どの書き方でも、2つの許可があっても読み込まないことを確かめる。
func TestT66_SharedFolderPathsAreRefused(t *testing.T) {
	f := libNewFiles(t)
	kit := markview.New()
	req := markview.Request{BaseDir: f.base, AllowOutsideImages: true, AllowExternalImages: true}
	// 対照: 同じ許可で、外の画像は読み込める。
	libCheckImage(t, kit, req, "../outside/b.png", "", f.read(t, "outside/b.png"))

	first := []string{`//server/share/a.png`, `\\server\share\a.png`, `/\server/share/a.png`}
	for _, src := range slices.Concat(first, []string{
		`\\\\server\\share\\a.png`,
		`%5C%5Cserver%5Cshare%5Ca.png`, `%2F%2Fserver/share/a.png`,
		`\\?\UNC\server\share\a.png`, `\??\UNC\server\share\a.png`, `\\.\pipe\a.png`,
	}) {
		t.Run("画像記法/"+src, func(t *testing.T) { libCheckImage(t, kit, req, src, libShared, nil) })
	}
	for _, src := range first {
		t.Run("img/"+src, func(t *testing.T) {
			r := req
			r.Source = libAt3(libHTMLImage(src))
			res := libRender(t, kit, r)
			libWantFrame(t, res)
			// 詳細メッセージの URL は、サニタイズの後の値になるので、文とコードを比べる。
			notices := libViewOf(res).Notices
			if len(notices) != 1 || notices[0].Kind != "image" || notices[0].Line != 3 || notices[0].Code != libShared ||
				!strings.HasPrefix(notices[0].Message, libMessages[libShared]+" (") {
				t.Errorf("通知の一覧 = %+v, want 3行目の %s が1件", notices, libShared)
			}
		})
	}
}

// T-68: たどり続けるリンクで止まり、たどる回数の上限が 255 回であることを確かめる。
func TestT68_LinkChainsStop(t *testing.T) {
	const limit = 10 * time.Second
	allowed := func(f *libFiles, src string) markview.Request {
		return markview.Request{
			Source: libAt3(libMarkdownImage(src)), Settings: markview.Settings{Theme: "light"}, BaseDir: f.base,
			AllowOutsideImages: true, AllowExternalImages: true,
		}
	}
	t.Run("互いを指すリンク", func(t *testing.T) {
		f := libNewFiles(t)
		f.symlink(t, f.path("base/y.png"), "base/x.png")
		f.symlink(t, f.path("base/x.png"), "base/y.png")
		libWantDenied(t, libRenderWithin(t, markview.New(), allowed(f, "x.png"), limit), libUnreadable, "x.png")
	})
	t.Run("ないフォルダーを重ねた長いパス", func(t *testing.T) {
		src := strings.Repeat("a/", 64000) + "x.png"
		libWantDenied(t, libRenderWithin(t, markview.New(), allowed(libNewFiles(t), src), limit), libUnreadable, src)
	})
	for _, c := range []struct {
		links int
		code  string
	}{{256, libUnreadable}, {255, ""}} {
		t.Run(fmt.Sprintf("%d 個のリンク", c.links), func(t *testing.T) {
			f := libNewFiles(t)
			target := f.path("base/images/a.png")
			for i := c.links; i >= 1; i-- {
				name := fmt.Sprintf("base/l%d.png", i)
				f.symlink(t, target, name)
				target = f.path(name)
			}
			kit := markview.New()
			res := libRenderWithin(t, kit, allowed(f, "l1.png"), limit)
			if c.code == "" {
				libWantLoaded(t, kit, res, f.read(t, "base/images/a.png"))
			} else {
				libWantDenied(t, res, c.code, "l1.png")
			}
		})
	}
}

const libSecret = "TOP-SECRET-7f3a"

// libCheckSecret は、外の許可の有無の両方で、src の画像が読めず、秘密の文字列をどの URL からも取得できないことを確かめる。
// 本文には、対照として、読める画像を1つ加える。
func libCheckSecret(t *testing.T, f *libFiles, src string) {
	t.Helper()
	for _, outside := range []bool{false, true} {
		kit := markview.New()
		res := libRenderWithin(t, kit, markview.Request{
			Source:   libAt3(libMarkdownImage(src) + "\n\n![対照](images/a.png)"),
			Settings: markview.Settings{Theme: "light"}, BaseDir: f.base, AllowOutsideImages: outside,
		}, 10*time.Second)
		root := libParse(t, res.HTML)
		if got := libText(libOne(t, root, "枠", libFrame)); got != libAlt {
			t.Errorf("許可 %v: 枠の文字 = %q, want %q", outside, got, libAlt)
		}
		libWantNotices(t, res, libImageNotice(libUnreadable, src))
		libCheckNoSecret(t, kit, res.HTML, libImageURLs(root))
		urls := libImageURLs(root)
		if len(urls) != 1 {
			t.Fatalf("許可 %v: 画像の URL = %q, want 対照の1つ", outside, urls)
		}
		libWantServed(t, kit, urls[0], f.read(t, "base/images/a.png"))
	}
}

// libCheckNoSecret は、HTML と、すべての画像の URL の応答に、秘密の文字列がないことを確かめる。
func libCheckNoSecret(t *testing.T, kit *markview.Kit, body string, urls []string) {
	t.Helper()
	if strings.Contains(body, libSecret) {
		t.Error("HTML に秘密の文字列がある")
	}
	for _, u := range urls {
		if bytes.Contains(libGet(t, kit, u).Body, []byte(libSecret)) {
			t.Errorf("%s から秘密の文字列を取得できる", u)
		}
	}
}

// libSecretFiles は、秘密の文字列を書いた secret.txt を置く。
func libSecretFiles(t *testing.T) *libFiles {
	t.Helper()
	f := libNewFiles(t)
	f.write(t, "base/secret.txt", []byte(libSecret))
	return f
}

// T-70: 画像ではないファイルの内容を、名前やリンクを変えても渡さないことを確かめる。
func TestT70_NonImagesAreNotServed(t *testing.T) {
	for _, c := range []struct {
		name, src string
		prepare   func(*testing.T, *libFiles)
	}{
		{"拡張子が違う", "secret.txt", nil},
		{"NUL を挟んだ名前", "secret.txt%00.png", nil},
		{"名前全体が拡張子", ".png", func(t *testing.T, f *libFiles) { f.write(t, "base/.png", []byte(libSecret)) }},
		{"画像の名前のリンク", "fake.png", func(t *testing.T, f *libFiles) { f.symlink(t, f.path("base/secret.txt"), "base/fake.png") }},
		{"画像の名前のフォルダー", "dir.png", func(t *testing.T, f *libFiles) { f.write(t, "base/dir.png/secret.txt", []byte(libSecret)) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := libSecretFiles(t)
			if c.prepare != nil {
				c.prepare(t, f)
			}
			libCheckSecret(t, f, c.src)
		})
	}
	t.Run("picture の候補", func(t *testing.T) {
		f := libSecretFiles(t)
		f.symlink(t, f.path("base/secret.txt"), "base/fake.png")
		for _, outside := range []bool{false, true} {
			kit := markview.New()
			res := libRender(t, kit, markview.Request{
				Source:  libAt3("<picture>\n<source srcset=\"fake.png\">\n<img src=\"images/a.png\">\n</picture>"),
				BaseDir: f.base, AllowOutsideImages: outside,
			})
			libWantNotices(t, res)
			urls := libImageURLs(libParse(t, res.HTML))
			if len(urls) != 2 {
				t.Fatalf("許可 %v: 画像の URL = %q, want 候補と img の2つ", outside, urls)
			}
			libWant404(t, kit, urls[0])
			libWantServed(t, kit, urls[1], f.read(t, "base/images/a.png"))
			libCheckNoSecret(t, kit, res.HTML, urls)
		}
	})
}

// 残る候補の種類。
const (
	libGone   = ""    // 除かれる
	lib404    = "404" // 残るが、URL は 404 になる
	libInside = "中"   // 残り、内容が一致する
	libWhole  = "枠"   // 全体が枠になる
)

// libPictureCase は、T-71 の表の行。source の「中」は images/a.png、img の「中」は images/c.png とする。
type libPictureCase struct {
	name    string
	srcset  []string // source ごとの srcset
	img     string
	sources []string // 残る source の種類（順に）
	desc    string   // 残る候補の添え書き
	want    string   // img の種類。libGone は、src だけがないことを示す
	code    string   // 空なら通知なし
	url     string   // 詳細メッセージの URL
	removed []string // HTML に残らない URL
}

var libPictures = []libPictureCase{
	{name: "中と中", srcset: []string{"images/a.png"}, img: "images/c.png", sources: []string{libInside}, want: libInside},
	{name: "外と中", srcset: []string{"../outside/b.png"}, img: "images/c.png", want: libInside,
		code: libOutside, url: "../outside/b.png", removed: []string{"../outside/b.png"}},
	{name: "中と外部", srcset: []string{"images/a.png"}, img: "https://example.com/a.png", sources: []string{libInside}, want: libGone,
		code: libExternal, url: "https://example.com/a.png", removed: []string{"https://example.com/a.png"}},
	{name: "外と外部の候補", srcset: []string{"../outside/b.png", "https://example.com/a.png"}, img: "images/c.png", want: libInside,
		code: libExternal, url: "https://example.com/a.png", removed: []string{"../outside/b.png", "https://example.com/a.png"}},
	{name: "共有フォルダーと中", srcset: []string{"//server/share/a.png"}, img: "images/c.png", want: libInside,
		code: libShared, url: "//server/share/a.png", removed: []string{"//server/share/a.png"}},
	{name: "共有フォルダーと外の候補", srcset: []string{"//server/share/a.png", "../outside/b.png"}, img: "images/c.png", want: libInside,
		code: libShared, url: "//server/share/a.png", removed: []string{"//server/share/a.png", "../outside/b.png"}},
	{name: "2つの外の候補", srcset: []string{"../outside/b.png", "../outside/c.png"}, img: "images/c.png", want: libInside,
		code: libOutside, url: "../outside/b.png", removed: []string{"../outside/b.png", "../outside/c.png"}},
	{name: "外と外部の img", srcset: []string{"../outside/b.png"}, img: "https://example.com/a.png", want: libWhole,
		code: libExternal, url: "https://example.com/a.png", removed: []string{"../outside/b.png", "https://example.com/a.png"}},
	{name: "なしと中", srcset: []string{"none.png"}, img: "images/c.png", sources: []string{lib404}, want: libInside},
	{name: "外となし", srcset: []string{"../outside/b.png"}, img: "none.png", want: lib404,
		code: libOutside, url: "../outside/b.png", removed: []string{"../outside/b.png"}},
	{name: "画像ではない拡張子と中", srcset: []string{"a.txt"}, img: "images/c.png", want: libInside, removed: []string{"a.txt"}},
	{name: "1つの srcset に中と外", srcset: []string{"images/a.png 1x, ../outside/b.png 2x"}, img: "images/c.png", sources: []string{libInside}, desc: "1x", want: libInside,
		code: libOutside, url: "../outside/b.png", removed: []string{"../outside/b.png"}},
}

// body は、picture を3行目から書いた本文を作る。
func (c libPictureCase) body() string {
	var b strings.Builder
	b.WriteString("<picture>\n")
	for _, s := range c.srcset {
		b.WriteString(`<source srcset="` + s + "\">\n")
	}
	b.WriteString(libHTMLImage(c.img) + "\n</picture>")
	return libAt3(b.String())
}

// T-71: picture は、読み込めない候補だけを除き、通知を1件にまとめることを確かめる。
func TestT71_PictureDropsOnlyDeniedCandidates(t *testing.T) {
	f := libNewFiles(t)
	kit := markview.New()
	check := func(t *testing.T, kind, target, file string) {
		t.Helper()
		if kind == lib404 {
			libWant404(t, kit, target)
		} else {
			libWantServed(t, kit, target, f.read(t, file))
		}
	}
	for _, c := range libPictures {
		t.Run(c.name, func(t *testing.T) {
			res := libRender(t, kit, markview.Request{Source: c.body(), BaseDir: f.base})
			if c.code == "" {
				libWantNotices(t, res)
			} else {
				libWantNotices(t, res, libImageNotice(c.code, c.url))
			}
			if c.want == libWhole {
				libWantFrame(t, res)
				return
			}
			root := libParse(t, res.HTML)
			if n := len(libAll(root, libFrame)); n != 0 {
				t.Errorf("枠 = %d 個, want なし", n)
			}
			picture := libOne(t, root, "picture", libTag("picture"))
			sources := libAll(picture, libTag("source"))
			if len(sources) != len(c.sources) {
				t.Fatalf("source = %d 個, want %d 個\n%s", len(sources), len(c.sources), res.HTML)
			}
			for i, kind := range c.sources {
				candidates := libSrcset(libFirst(libAttr(sources[i], "srcset")))
				if len(candidates) != 1 || candidates[0].Desc != c.desc {
					t.Fatalf("候補 = %+v, want 添え書きが %q の1つ", candidates, c.desc)
				}
				check(t, kind, candidates[0].URL, "base/images/a.png")
			}
			src, ok := libAttr(libOne(t, picture, "img", libTag("img")), "src")
			if c.want == libGone {
				if ok {
					t.Errorf("img の src = %q, want なし", src)
				}
				return
			}
			check(t, c.want, src, "base/images/c.png")
		})
	}
}

// T-72: 除いた画像の URL と、内部の目印、絶対パスが、どの属性にも残らないことを確かめる。
func TestT72_RemovedURLsLeaveNoTrace(t *testing.T) {
	f := libNewFiles(t)
	internal := []string{"/__local/", f.base, f.outside}

	// 対照: 同じ調べ方で、残った URL と、% で符号化したパスを見つけられる。
	allowed := libRender(t, markview.New(), markview.Request{Source: libAt3(libMarkdownImage("https://example.com/a.png")), AllowExternalImages: true})
	if got := libAttrLeaks(libParse(t, allowed.HTML), []string{"https://example.com/a.png"}); len(got) != 1 {
		t.Fatalf("対照: 許可した画像の URL を持つ属性 = %q, want 1つ", got)
	}
	marked := libParse(t, `<img src="/__local/`+url.PathEscape(f.base)+`">`)
	if got := libAttrLeaks(marked, internal); len(got) != 2 {
		t.Fatalf("対照: 目印と絶対パスを持つ属性 = %q, want 2つ", got)
	}

	check := func(t *testing.T, res *markview.Result, removed ...string) {
		t.Helper()
		if got := libAttrLeaks(libParse(t, res.HTML), slices.Concat(internal, removed)); len(got) != 0 {
			t.Errorf("除いたものが残っている: %q", got)
		}
	}
	for _, c := range libDeniedImages(f) {
		t.Run("T-63/"+c.name+"/画像記法", func(t *testing.T) { check(t, c.render(t, f, libMarkdownImage), c.src) })
		if !c.markdownOnly {
			t.Run("T-63/"+c.name+"/img", func(t *testing.T) { check(t, c.render(t, f, libHTMLImage), c.src) })
		}
	}
	for _, c := range libPictures {
		t.Run("T-71/"+c.name, func(t *testing.T) {
			check(t, libRender(t, markview.New(), markview.Request{Source: c.body(), BaseDir: f.base}), c.removed...)
		})
	}
}

// T-73: 外部の画像の許可があるときだけ、外部の画像の URL を書かれたまま残すことを確かめる。
func TestT73_ExternalImagesNeedPermission(t *testing.T) {
	const external = "https://example.com/a.png?x=1&y=2"
	f := libNewFiles(t)
	for _, permission := range []struct {
		name              string
		external, outside bool
		images            string
	}{
		{"外部だけ許可", true, false, "external"},
		{"外だけ許可", false, true, "self"},
	} {
		for _, c := range []struct{ name, content string }{
			{"img", libHTMLImage(external)},
			{"image", `<image src="` + external + `" alt="` + libAlt + `">`},
			{"画像記法", libMarkdownImage(external)},
			{"source", "<picture>\n<source srcset=\"" + external + "\">\n" + libHTMLImage("images/a.png") + "\n</picture>"},
		} {
			t.Run(permission.name+"/"+c.name, func(t *testing.T) {
				res := libRender(t, markview.New(), markview.Request{
					Source: libAt3(c.content), BaseDir: f.base,
					AllowExternalImages: permission.external, AllowOutsideImages: permission.outside,
				})
				root, v := libParse(t, res.HTML), libViewOf(res)
				var urls []string
				for _, u := range libImageURLs(root) {
					if strings.Contains(u, "example.com") {
						urls = append(urls, u)
					}
				}
				if permission.external {
					if !slices.Equal(urls, []string{external}) {
						t.Errorf("外部の画像の URL = %q, want %q", urls, external)
					}
					libWantNotices(t, res)
				} else {
					if len(urls) != 0 {
						t.Errorf("外部の画像の URL = %q, want なし", urls)
					}
					libWantNotices(t, res, libImageNotice(libExternal, external))
				}
				m := libFrameURLPattern.FindStringSubmatch(v.FrameURL)
				if m == nil || m[2] != permission.images {
					t.Errorf("frame.html の URL = %q, want images=%s", v.FrameURL, permission.images)
				}
			})
		}
	}
}

// T-75: 配信のときに場所をもう一度調べ、変換の後に変えられた許可のないファイルを渡さないことを確かめる。
func TestT75_LocationIsCheckedAgainOnDelivery(t *testing.T) {
	for _, c := range []struct {
		name   string
		change func(*testing.T, *libFiles)
		file   string // 取得できるファイル。空なら 404
	}{
		{"外の画像へのリンク", func(t *testing.T, f *libFiles) { f.symlink(t, f.path("outside/b.png"), "base/images/a.png") }, ""},
		{"外のフォルダーへのリンク", func(t *testing.T, f *libFiles) { f.linkDir(t, f.outside, "base/images") }, ""},
		{"画像ではないファイルへのリンク", func(t *testing.T, f *libFiles) { f.symlink(t, f.path("base/secret.txt"), "base/images/a.png") }, ""},
		{"削除", func(t *testing.T, f *libFiles) { f.remove(t, "base/images/a.png") }, ""},
		{"中の別の画像へのリンク", func(t *testing.T, f *libFiles) { f.symlink(t, f.path("base/images/c.png"), "base/images/a.png") }, "base/images/c.png"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := libSecretFiles(t)
			libCheckChangedImage(t, f, func() { c.change(t, f) }, c.file)
		})
	}
}

// libCheckChangedImage は、許可なしで base/images/a.png を変換し、change の後に同じ URL を取得した結果を確かめる。
func libCheckChangedImage(t *testing.T, f *libFiles, change func(), file string) {
	t.Helper()
	kit := markview.New()
	target := libImageURL(t, kit, f, "images/a.png")
	libWantServed(t, kit, target, f.read(t, "base/images/a.png")) // 対照: 変える前は取得できる。
	change()
	if file == "" {
		libWant404(t, kit, target)
	} else {
		libWantServed(t, kit, target, f.read(t, file))
	}
}

// libImageURL は、許可なしで基準フォルダーの中の画像1つを変換し、その URL を返す。
func libImageURL(t *testing.T, kit *markview.Kit, f *libFiles, src string) string {
	t.Helper()
	res := libRender(t, kit, markview.Request{Source: libAt3(libMarkdownImage(src)), BaseDir: f.base})
	urls := libImageURLs(libParse(t, res.HTML))
	if len(urls) != 1 {
		t.Fatalf("画像の URL = %q, want 1つ\n%s", urls, res.HTML)
	}
	return urls[0]
}
