package sync

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const (
	// maxExtracted は、展開後の合計の上限（D-10）。
	maxExtracted = 500 << 20
	// maxTrailer は、tar の終わりの後に読む量の上限。
	maxTrailer = 1 << 20
)

// driveName は、ドライブ名で始まるパス。実行する OS にかかわらず拒む。
var driveName = regexp.MustCompile(`^[A-Za-z]:`)

// Extract は、ソースアーカイブ（tar.gz）を、先頭のフォルダーを除いて dir に展開する（D-10）。
// dir は既にあるフォルダーとする。失敗した場合は、途中まで展開したファイルが残る。
func Extract(ctx context.Context, archive io.Reader, dir string) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return failWrite(err)
	}
	defer root.Close()

	zr, err := gzip.NewReader(&sourceReader{ctx, archive})
	if err != nil {
		return asBroken(err)
	}
	defer zr.Close()

	x := extractor{root: root, files: map[string]bool{}}
	tr := tar.NewReader(zr)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return asBroken(err)
		}
		if h.Typeflag == tar.TypeXGlobalHeader {
			continue // GitHub が付ける pax_global_header
		}
		if err := x.extract(h, &sourceReader{ctx, tr}); err != nil {
			return err
		}
	}
	// 最後まで読み、gzip のチェックサムを確かめる。
	n, err := io.Copy(io.Discard, io.LimitReader(&sourceReader{ctx, zr}, maxTrailer+1))
	if err != nil {
		return asBroken(err)
	}
	if n > maxTrailer {
		return failBroken(errors.New("アーカイブの終わりの後に、余分なデータがあります"))
	}
	if !x.wrote {
		return failBroken(errors.New("アーカイブにファイルがありません"))
	}
	return nil
}

// sourceReader は、中断を調べながらアーカイブを読む。
// 書き込みの失敗と区別できるように、読み込みの失敗を failBroken にする。
type sourceReader struct {
	ctx context.Context
	r   io.Reader
}

func (s *sourceReader) Read(p []byte) (int, error) {
	if err := s.ctx.Err(); err != nil {
		return 0, failBroken(err)
	}
	n, err := s.r.Read(p)
	if err != nil && err != io.EOF {
		err = asBroken(err)
	}
	return n, err
}

// asBroken は、err を failBroken にする。既に *failure なら、案内の文が重ならないようにそのまま返す。
func asBroken(err error) error {
	var f *failure
	if errors.As(err, &f) {
		return f
	}
	return failBroken(err)
}

// extractor は、アーカイブの項目を root の中に書く。
type extractor struct {
	root  *os.Root
	files map[string]bool // 展開した項目の名前。値は、通常のファイルかどうか
	total int64           // 展開したファイルの大きさの合計
	wrote bool            // ファイルを1つでも書いた
}

// extract は、1つの項目を展開する。
func (x *extractor) extract(h *tar.Header, content io.Reader) error {
	if h.Typeflag != tar.TypeDir && h.Typeflag != tar.TypeReg {
		return failBroken(fmt.Errorf("フォルダーと通常のファイル以外のものがあります: %q", h.Name))
	}
	isFile := h.Typeflag == tar.TypeReg
	name, err := entryName(h.Name, isFile)
	if err != nil {
		return failBroken(err)
	}
	if _, ok := x.files[name]; ok {
		return failBroken(fmt.Errorf("同じ名前の項目が重複しています: %q", h.Name))
	}
	for parent := path.Dir(name); parent != "."; parent = path.Dir(parent) {
		if x.files[parent] {
			return failBroken(fmt.Errorf("ファイルの中に項目があります: %q", h.Name))
		}
	}
	x.files[name] = isFile

	if !isFile {
		if name == "." {
			return nil
		}
		if err := x.root.MkdirAll(name, 0o755); err != nil {
			return failWrite(err)
		}
		return nil
	}

	if h.Size > maxExtracted-x.total {
		return failBroken(fmt.Errorf("展開後の合計が %d バイトを超えます", maxExtracted))
	}
	x.total += h.Size
	if parent := path.Dir(name); parent != "." {
		if err := x.root.MkdirAll(parent, 0o755); err != nil {
			return failWrite(err)
		}
	}
	file, err := x.root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		// 大文字と小文字だけが違う名前など、OS が同じとみなすもの。
		return failBroken(fmt.Errorf("同じ名前の項目が重複しています: %w", err))
	}
	if err != nil {
		return failWrite(err)
	}
	_, err = io.Copy(file, content)
	if err := writeResult(err, file.Close()); err != nil {
		return err
	}
	x.wrote = true
	return nil
}

// entryName は、アーカイブの中の名前を調べ、先頭のフォルダーを除いた名前を返す。
// 先頭のフォルダーそのものは "." とする。
func entryName(full string, isFile bool) (string, error) {
	top, rest, found := strings.Cut(full, "/")
	if unsafeName(full) || unsafeName(rest) {
		return "", fmt.Errorf("展開先の外を指す名前があります: %q", full)
	}
	if top == "" || top == "." || isFile && !found {
		return "", fmt.Errorf("先頭のフォルダーがありません: %q", full)
	}
	if isFile && (rest == "" || strings.HasSuffix(rest, "/")) {
		return "", fmt.Errorf("ファイルの名前が正しくありません: %q", full)
	}
	name := path.Clean(rest)
	if isFile && name == "." || !filepath.IsLocal(filepath.FromSlash(name)) {
		return "", fmt.Errorf("使えない名前があります: %q", full)
	}
	return name, nil
}

// unsafeName は、name が絶対パスか、「..」、ドライブ名、「\」を含むかを返す。
func unsafeName(name string) bool {
	return strings.HasPrefix(name, "/") || strings.Contains(name, `\`) || driveName.MatchString(name) ||
		slices.Contains(strings.Split(name, "/"), "..")
}
