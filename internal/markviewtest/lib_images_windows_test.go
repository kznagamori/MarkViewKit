package markviewtest

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kznagamori/MarkViewKit/internal/testenv"
	"github.com/kznagamori/MarkViewKit/markview"
)

// T-65: Windows では、基準フォルダーと大文字、小文字が違う絶対パスも、中にあると判断することを確かめる。
func TestT65_WindowsPathIgnoresCase(t *testing.T) {
	f := libNewFiles(t)
	kit := markview.New()
	path := filepath.ToSlash(f.path("base/images/a.png"))
	for _, src := range []string{strings.ToUpper(path), strings.ToLower(path)} {
		t.Run(src, func(t *testing.T) {
			libCheckImage(t, kit, markview.Request{BaseDir: f.base}, libPathText(src), "", f.read(t, "base/images/a.png"))
		})
	}
}

// T-65: Windows が別の名前として扱う文字を、大文字と小文字の違いとみなさないことを確かめる。
func TestT65_WindowsDistinctLetters(t *testing.T) {
	const src = "../ba\u017fe/b.png"
	f := libNewFiles(t)
	f.write(t, "ba\u017fe/b.png", libPNG(t, 6))
	kit := markview.New()
	libCheckImage(t, kit, markview.Request{BaseDir: f.base}, src, libOutside, nil)
	libCheckImage(t, kit, markview.Request{BaseDir: f.base, AllowOutsideImages: true}, src, "", f.read(t, "ba\u017fe/b.png"))
}

// T-66: Windows の本物の共有フォルダーにある画像も、許可があっても読み込まないことを確かめる。
func TestT66_RealShareIsRefused(t *testing.T) {
	f := libNewFiles(t)
	kit := markview.New()
	share := libPathText(libNeedShare(t, f.path("outside/b.png")))
	req := markview.Request{BaseDir: f.base, AllowOutsideImages: true, AllowExternalImages: true}
	for _, src := range []string{share, filepath.ToSlash(share)} {
		t.Run(src, func(t *testing.T) { libCheckImage(t, kit, req, src, libShared, nil) })
	}
}

// T-67: Windows の絶対パスのどの書き方も、共有フォルダーではなく、ローカルの画像として扱うことを確かめる。
func TestT67_WindowsAbsolutePaths(t *testing.T) {
	f := libNewFiles(t)
	t.Chdir(f.root) // ドライブ文字のないパスを、一時フォルダーと同じドライブで解決させる
	libLinkDir(t, libVolumePath(t, f.outside), f.path("base/volume"))
	path := libPathText(f.path("outside/b.png"))
	kit := markview.New()
	for _, c := range []struct{ name, src string }{
		{`C:\`, path},
		{"C:/", filepath.ToSlash(path)},
		{`\\?\C:\`, `\\?\` + path},
		{`\??\C:\`, `\??\` + path},
		{"ドライブ文字なし", filepath.ToSlash(path)[2:]},
		{"ボリュームを指すジャンクション", "volume/b.png"},
	} {
		t.Run(c.name+"/許可あり", func(t *testing.T) {
			libCheckImage(t, kit, markview.Request{BaseDir: f.base, AllowOutsideImages: true}, c.src, "", f.read(t, "outside/b.png"))
		})
		t.Run(c.name+"/許可なし", func(t *testing.T) {
			libCheckImage(t, kit, markview.Request{BaseDir: f.base}, c.src, libOutside, nil)
		})
	}
}

// T-68: 共有フォルダーへのリンクで止まり、許可があっても読み込まないことを確かめる（Windows）。
func TestT68_LinkToShareIsRefused(t *testing.T) {
	f := libNewFiles(t)
	f.symlink(t, libSharePath(f.path("outside/b.png")), "base/s.png")
	res := libRenderWithin(t, markview.New(), markview.Request{
		Source: libAt3(libMarkdownImage("s.png")), Settings: markview.Settings{Theme: "light"}, BaseDir: f.base,
		AllowOutsideImages: true, AllowExternalImages: true,
	}, 10*time.Second)
	libWantDenied(t, res, libShared, "s.png")
}

// T-69: 基準フォルダーが共有フォルダーの場合だけ、相対パスで書かれたその中の画像を読み込むことを確かめる（Windows）。
func TestT69_BaseDirOnShare(t *testing.T) {
	for _, c := range []struct {
		name string
		base func(*testing.T, *libFiles) string
	}{
		{"共有フォルダーの指定", func(t *testing.T, f *libFiles) string { return libNeedShare(t, f.base) }},
		{"共有フォルダーを指すリンクの指定", func(t *testing.T, f *libFiles) string {
			link := f.path("sharelink")
			testenv.Symlink(t, libNeedShare(t, f.base), link)
			return link
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := libNewFiles(t)
			base := c.base(t, f)
			kit := markview.New()
			shared := func(name string) string { return filepath.ToSlash(libPathText(libSharePath(f.path(name)))) }
			for _, image := range []struct {
				name, src, denied, allowed, file string
			}{
				{"中", "images/a.png", "", "", "base/images/a.png"},
				{"外", "../outside/b.png", libOutside, "", "outside/b.png"},
				{"共有フォルダーのパスの外", shared("outside/b.png"), libShared, libShared, "outside/b.png"},
				{"共有フォルダーのパスの中", shared("base/images/a.png"), libShared, libShared, "base/images/a.png"},
			} {
				t.Run(image.name+"/許可なし", func(t *testing.T) {
					libCheckImage(t, kit, markview.Request{BaseDir: base}, image.src, image.denied, f.read(t, image.file))
				})
				t.Run(image.name+"/許可あり", func(t *testing.T) {
					libCheckImage(t, kit, markview.Request{BaseDir: base, AllowOutsideImages: true}, image.src, image.allowed, f.read(t, image.file))
				})
			}
		})
	}
}

// T-75: 変換の後に、画像を共有フォルダーへのリンクに置き換えると、404 になることを確かめる（Windows）。
func TestT75_LinkToShareOnDelivery(t *testing.T) {
	f := libNewFiles(t)
	libCheckChangedImage(t, f, func() { f.symlink(t, libSharePath(f.path("outside/b.png")), "base/images/a.png") }, "")
}
