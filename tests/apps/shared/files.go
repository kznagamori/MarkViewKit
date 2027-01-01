package shared

import (
	"bytes"
	"errors"
	"fmt"
	"hash/fnv"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Files は、検証用の文書と画像を書き出したフォルダー。base が基準フォルダーの初期値、
// outside が基準フォルダーの外になる。
type Files struct {
	Root string // base/ と outside/ の親
}

// newFiles は、docs を、起動のたびに名前の違う一時フォルダーへ書き出す（U-15）。
func newFiles(docs fs.FS) (*Files, error) {
	root, err := os.MkdirTemp("", "markviewkit-app-")
	if err != nil {
		return nil, err
	}
	// 一時フォルダーのパスにリンクがあると、中か外かの確かめ方が変わるため、たどっておく。
	if root, err = filepath.EvalSymlinks(root); err != nil {
		return nil, err
	}
	f := &Files{Root: root}
	return f, f.reset(docs)
}

// reset は、書き出した内容を最初の状態に戻す。
func (f *Files) reset(docs fs.FS) error {
	for _, dir := range []string{"base", "outside"} {
		if err := os.RemoveAll(filepath.Join(f.Root, dir)); err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Join(f.Root, dir), 0o755); err != nil {
			return err
		}
	}
	count := 0
	err := fs.WalkDir(docs, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(docs, name)
		if err != nil {
			return err
		}
		to := "base/" + name
		if strings.HasPrefix(name, "outside/") {
			to = name
		}
		count++
		return f.write(to, data)
	})
	if err == nil && count == 0 {
		err = errors.New("検証用の文書がない（go run ./scripts/testdocs を実行する）")
	}
	return err
}

// Path は、base/ か outside/ で始まる相対パスを、絶対パスにする。
func (f *Files) Path(rel string) (string, error) {
	clean := filepath.Clean(filepath.FromSlash(rel))
	first, _, _ := strings.Cut(filepath.ToSlash(clean), "/")
	if !filepath.IsLocal(clean) || (first != "base" && first != "outside") {
		return "", fmt.Errorf("base/ か outside/ の中のパスではない: %q", rel)
	}
	return filepath.Join(f.Root, clean), nil
}

func (f *Files) write(rel string, data []byte) error {
	p, err := f.Path(rel)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, data, 0o644)
}

func (f *Files) remove(rel string) error {
	p, err := f.Path(rel)
	if err != nil {
		return err
	}
	return os.RemoveAll(p)
}

// link は、rel から target（base/ か outside/ の相対パス）へのリンクを作る。
// Windows のフォルダーへのリンクには、権限のいらないジャンクションを使う。
func (f *Files) link(rel, target string) error {
	from, err := f.Path(rel)
	if err != nil {
		return err
	}
	to, err := f.Path(target)
	if err != nil {
		return err
	}
	if info, err := os.Stat(to); err == nil && info.IsDir() && runtime.GOOS == "windows" {
		if out, err := exec.Command("cmd", "/c", "mklink", "/J", from, to).CombinedOutput(); err != nil {
			return fmt.Errorf("mklink: %v: %s", err, out)
		}
		return nil
	}
	return os.Symlink(to, from)
}

// PNG は、幅と高さを指定した1色の画像を作る。色は seed から決める。
func PNG(width, height int, seed string) []byte {
	h := fnv.New32a()
	_, _ = h.Write([]byte(seed))
	v := h.Sum32()
	c := color.RGBA{R: uint8(v), G: uint8(v >> 8), B: uint8(v >> 16), A: 255}
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		panic(err) // メモリへの書き込みなので起こらない
	}
	return buf.Bytes()
}
