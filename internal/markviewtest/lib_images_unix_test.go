//go:build !windows

package markviewtest

import (
	"syscall"
	"testing"

	"github.com/kznagamori/MarkViewKit/markview"
)

// T-66: macOS と Linux で、/ の下に本物の画像があっても、先頭が2つ以上の区切り文字なら読み込まないことを確かめる。
func TestT66_DoubleSlashIsNotLocal(t *testing.T) {
	f := libNewFiles(t)
	kit := markview.New()
	req := markview.Request{BaseDir: f.base, AllowOutsideImages: true, AllowExternalImages: true}
	path := libPathText(f.path("outside/b.png"))
	// 対照: 絶対パスのままなら読み込める。
	libCheckImage(t, kit, req, path, "", f.read(t, "outside/b.png"))
	for _, prefix := range []string{"/", "//"} { // path は / で始まる
		t.Run(prefix+"/…", func(t *testing.T) { libCheckImage(t, kit, req, prefix+path, libShared, nil) })
	}
}

// T-70: 画像の名前の名前付きパイプで止まらず、読めない画像にすることを確かめる（macOS、Linux）。
func TestT70_NamedPipeIsNotRead(t *testing.T) {
	f := libSecretFiles(t)
	if err := syscall.Mkfifo(f.path("base/pipe.png"), 0o644); err != nil {
		t.Fatal(err)
	}
	libCheckSecret(t, f, "pipe.png")
}
