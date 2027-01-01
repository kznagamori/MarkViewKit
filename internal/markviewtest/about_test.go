package markviewtest

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/kznagamori/MarkViewKit/internal/moduletest"
	"github.com/kznagamori/MarkViewKit/internal/testenv"
	"github.com/kznagamori/MarkViewKit/markview"
)

// aboutValues は、About API の6項目。
type aboutValues struct {
	Author, RepositoryURL, License, Version, UpstreamVersion, ThirdPartyLicenses string
}

// aboutRead は、リポジトリのファイルを読む。
func aboutRead(t testing.TB, root, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// aboutManifest は、markview/manifest.json の、テストで読む部分。
type aboutManifest struct {
	Upstream string `json:"upstream"`
	Files    []struct {
		Path   string `json:"path"`
		SHA256 string `json:"sha256"`
	} `json:"files"`
}

func aboutReadManifest(t testing.TB, root string) aboutManifest {
	t.Helper()
	var m aboutManifest
	if err := json.Unmarshal(aboutRead(t, root, "markview/manifest.json"), &m); err != nil {
		t.Fatalf("manifest.json を読めない: %v", err)
	}
	if m.Upstream == "" {
		t.Fatal("manifest.json に同期元のタグがない")
	}
	return m
}

// aboutCheck は、6項目が、root のファイルと仕様書の値に合うことを確かめる。
func aboutCheck(t testing.TB, got aboutValues, root, version string) {
	t.Helper()
	for _, e := range []struct{ name, got, want string }{
		{"Author", got.Author, "kznagamori"},
		{"RepositoryURL", got.RepositoryURL, "https://github.com/kznagamori/MarkViewKit"},
		{"License", got.License, "MIT License"},
		{"Version", got.Version, version},
	} {
		if e.got != e.want {
			t.Errorf("%s = %q, want %q", e.name, e.got, e.want)
		}
	}

	text := got.ThirdPartyLicenses
	if strings.Contains(text, "\r") {
		t.Error("ThirdPartyLicenses に CR がある")
	}
	if strings.Contains(text, "\ufeff") {
		t.Error("ThirdPartyLicenses に BOM がある")
	}
	want := aboutRead(t, root, "THIRD-PARTY-LICENSES.txt")
	if len(want) == 0 {
		t.Fatal("THIRD-PARTY-LICENSES.txt が空である")
	}
	if text != string(want) {
		t.Errorf("ThirdPartyLicenses（%d バイト）が、THIRD-PARTY-LICENSES.txt（%d バイト）と違う", len(text), len(want))
	}
	if tag := aboutReadManifest(t, root).Upstream; got.UpstreamVersion != tag {
		t.Errorf("UpstreamVersion = %q, want %q（manifest.json のタグ）", got.UpstreamVersion, tag)
	}
}

// T-82: New を呼ばなくても、About API の6項目を取得できる。
func TestT82_AboutWithoutRendering(t *testing.T) {
	aboutCheck(t, aboutValues{
		Author: markview.Author(), RepositoryURL: markview.RepositoryURL(), License: markview.License(),
		Version: markview.Version(), UpstreamVersion: markview.UpstreamVersion(), ThirdPartyLicenses: markview.ThirdPartyLicenses(),
	}, testenv.Root(t), "dev")
}

// T-83: 実行ファイルだけを空のフォルダーに置いても、About API と描画を使える。
// replace で参照した場合のバージョンは dev になる。
func TestT83_AboutAndRenderFromExecutableOnly(t *testing.T) {
	t.Parallel()
	root := testenv.Root(t)
	env := moduletest.Env(t, root)

	// ルートと同じ依存関係を書いた go.mod に、replace を加える。
	project := t.TempDir()
	gomod := string(aboutRead(t, root, "go.mod"))
	const module = "module github.com/kznagamori/MarkViewKit\n"
	if strings.Count(gomod, module) != 1 {
		t.Fatalf("ルートの go.mod に module の行がない:\n%s", gomod)
	}
	gomod = strings.Replace(gomod, module, "module example.com/app\n", 1)
	for name, data := range map[string]string{
		"go.mod":  gomod,
		"go.sum":  string(aboutRead(t, root, "go.sum")),
		"main.go": moduleProgram,
	} {
		if err := os.WriteFile(filepath.Join(project, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	moduletest.Go(t, project, env, "mod", "edit",
		"-require=github.com/kznagamori/MarkViewKit@v0.0.0",
		"-replace=github.com/kznagamori/MarkViewKit="+root)
	// -trimpath を付け、ソースの絶対パスをたどってリポジトリを読めないようにする。
	built := moduleBuild(t, project, env, "-mod=mod", "-trimpath")

	got := moduleRun(t, built)
	aboutCheck(t, got.About, root, "dev")
	moduleCheckRender(t, got)

	files := 0
	err := filepath.WalkDir(filepath.Join(root, "markview", "assets"), func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			files++
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if files == 0 {
		t.Fatal("markview/assets/ にファイルがない")
	}
	if len(got.Assets) != files {
		t.Errorf("Assets() のファイル = %d個, want %d個", len(got.Assets), files)
	}
}

// moduleBuild は、project をビルドし、実行ファイルのパスを返す。
func moduleBuild(t testing.TB, project string, env []string, flags ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "app")
	if runtime.GOOS == "windows" {
		path += ".exe"
	}
	moduletest.Go(t, project, env, append(append([]string{"build"}, flags...), "-o", path, ".")...)
	return path
}

// moduleRun は、実行ファイルだけを空のフォルダーに写し、ホームと一時フォルダーも
// 空のフォルダーに向けて実行し、出力を読む。
func moduleRun(t testing.TB, built string) moduleOutput {
	t.Helper()
	data, err := os.ReadFile(built)
	if err != nil {
		t.Fatal(err)
	}
	dir, home, temp := t.TempDir(), t.TempDir(), t.TempDir()
	path := filepath.Join(dir, filepath.Base(built))
	if err := os.WriteFile(path, data, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(path)
	cmd.Dir = dir
	cmd.Env = os.Environ()
	for _, name := range []string{"HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA", "XDG_CONFIG_HOME", "XDG_CACHE_HOME", "XDG_DATA_HOME"} {
		cmd.Env = append(cmd.Env, name+"="+home)
	}
	for _, name := range []string{"TEMP", "TMP", "TMPDIR"} {
		cmd.Env = append(cmd.Env, name+"="+temp)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("プログラムの実行に失敗した: %v\n%s", err, stderr.Bytes())
	}
	var out moduleOutput
	if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
		t.Fatalf("プログラムの出力を読めない: %v\n%s", err, stdout.Bytes())
	}
	return out
}
