package markviewtest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"github.com/kznagamori/MarkViewKit/internal/moduletest"
	"github.com/kznagamori/MarkViewKit/internal/testenv"
)

// moduleProgram は、生成ライブラリを使い、6項目、同梱のファイル、変換の結果を JSON で出力する。
const moduleProgram = `package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"

	"github.com/kznagamori/MarkViewKit/markview"
)

const source = "# 見出し\n\n式 $a+b$ を含む段落。\n\n$$\nx^2\n$$\n\n" +
	"` + "```mermaid\\ngraph TD\\n  A --> B\\n```\\n\\n" +
	"```plantuml\\n@startuml\\nA -> B: hi\\n@enduml\\n```\\n\\n" +
	"```wavedrom\\n{ \\\"signal\\\": [{ \\\"name\\\": \\\"clk\\\", \\\"wave\\\": \\\"p..\\\" }] }\\n```\\n" + `"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	about := map[string]string{
		"Author": markview.Author(), "RepositoryURL": markview.RepositoryURL(), "License": markview.License(),
		"Version": markview.Version(), "UpstreamVersion": markview.UpstreamVersion(),
		"ThirdPartyLicenses": markview.ThirdPartyLicenses(),
	}
	assets := map[string]string{}
	err := fs.WalkDir(markview.Assets(), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(markview.Assets(), path)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		assets[path] = hex.EncodeToString(sum[:])
		return nil
	})
	if err != nil {
		return fmt.Errorf("Assets: %w", err)
	}
	result, err := markview.New().Render(markview.Request{Source: source})
	if err != nil {
		return fmt.Errorf("Render: %w", err)
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]any{
		"About": about, "Assets": assets, "HTML": result.HTML, "ID": result.ID,
	})
}
`

// moduleOutput は、moduleProgram の出力。
type moduleOutput struct {
	About  aboutValues
	Assets map[string]string // Assets の中のパスと SHA-256
	HTML   string
	ID     string
}

// moduleCheckRender は、変換の結果に、3種類の図と、2種類の数式の要素があることを確かめる。
func moduleCheckRender(t testing.TB, out moduleOutput) {
	t.Helper()
	if out.ID == "" {
		t.Error("Render の結果に識別子がない")
	}
	doc, err := html.Parse(strings.NewReader(out.HTML))
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		var classes []string
		for _, a := range n.Attr {
			if a.Key == "class" {
				classes = strings.Fields(a.Val)
			}
		}
		if slices.Contains(classes, "code-block") {
			for _, a := range n.Attr {
				switch a.Key {
				case "data-mermaid", "data-plantuml", "data-wavedrom":
					counts[a.Key]++
				}
			}
		}
		for _, name := range []string{"math-inline", "math-block"} {
			if slices.Contains(classes, name) {
				counts[name]++
			}
		}
	}
	for _, name := range []string{"data-mermaid", "data-plantuml", "data-wavedrom", "math-inline", "math-block"} {
		if counts[name] != 1 {
			t.Errorf("変換した HTML の %s の要素 = %d個, want 1個\n%s", name, counts[name], out.HTML)
		}
	}
}

// moduleFile は、go mod edit -json の結果の、テストで読む部分。
type moduleFile struct {
	Go        string
	Toolchain string
	Require   []struct{ Path, Version string }
	Replace   []struct {
		Old, New struct{ Path, Version string }
	}
}

func moduleReadFile(t testing.TB, env []string, path string) moduleFile {
	t.Helper()
	var m moduleFile
	out := moduletest.Go(t, filepath.Dir(path), env, "mod", "edit", "-json", path)
	if err := json.Unmarshal([]byte(out), &m); err != nil {
		t.Fatalf("%s を読めない: %v", path, err)
	}
	return m
}

// moduleCached は、GOMODCACHE に残る、MarkViewKit の版の記録を返す。
func moduleCached(t testing.TB, cache string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(cache, "cache", "download", "github.com", "kznagamori", "!mark!view!kit", "@v"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	names := []string{}
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

// T-147（環境「取り込み」）: タグを指定して go get した新しいプロジェクトで、ビルドと描画ができる。
func TestT147_GoGetByTag(t *testing.T) {
	t.Parallel()
	const kit = "github.com/kznagamori/MarkViewKit"
	root := testenv.Root(t)
	developerCache := strings.TrimSpace(moduletest.Go(t, root, os.Environ(), "env", "GOMODCACHE"))
	before := moduleCached(t, developerCache)

	repo := filepath.Join(t.TempDir(), "repo")
	moduletest.CopyRepo(t, repo)
	tags := []string{"v0.1.0-rc.1", "v0.1.0"}
	for _, tag := range tags {
		moduletest.Git(t, repo, "tag", tag)
	}
	env := moduletest.Env(t, repo)
	testCache := strings.TrimSpace(moduletest.Go(t, root, env, "env", "GOMODCACHE"))

	for _, tag := range tags {
		t.Run(tag, func(t *testing.T) {
			project := t.TempDir()
			moduletest.Go(t, project, env, "mod", "init", "example.com/app")
			moduletest.Go(t, project, env, "get", kit+"/markview@"+tag)
			if err := os.WriteFile(filepath.Join(project, "main.go"), []byte(moduleProgram), 0o644); err != nil {
				t.Fatal(err)
			}
			built := moduleBuild(t, project, env)

			mod := moduleReadFile(t, env, filepath.Join(project, "go.mod"))
			if len(mod.Replace) != 0 {
				t.Errorf("プロジェクトの go.mod に replace がある: %v", mod.Replace)
			}
			found := false
			for _, r := range mod.Require {
				found = found || r.Path == kit && r.Version == tag
				if strings.HasPrefix(r.Path, "github.com/wailsapp/") || strings.HasPrefix(r.Path, "github.com/chromedp/") {
					t.Errorf("プロジェクトの go.mod に %s がある", r.Path)
				}
			}
			if !found {
				t.Errorf("プロジェクトの go.mod に %s %s がない: %v", kit, tag, mod.Require)
			}

			// 取り込んだモジュールの go と toolchain の行（同期元 v1.2.0 の値）。
			path := strings.TrimSpace(moduletest.Go(t, project, env, "list", "-m", "-f", "{{.GoMod}}", kit))
			kitMod := moduleReadFile(t, env, path)
			if kitMod.Go != "1.26.0" || kitMod.Toolchain != "go1.26.12" {
				t.Errorf("取り込んだ go.mod の go と toolchain = %q、%q, want %q、%q", kitMod.Go, kitMod.Toolchain, "1.26.0", "go1.26.12")
			}

			// 対照: 同じ調べ方で、テスト用のキャッシュには仮の版が見つかる。
			if cached := moduleCached(t, testCache); !slices.Contains(cached, tag+".zip") {
				t.Errorf("対照: テスト用のキャッシュに %s.zip がない: %q", tag, cached)
			}

			got := moduleRun(t, built)
			aboutCheck(t, got.About, repo, tag)
			moduleCheckRender(t, got)

			want := map[string]string{}
			for _, f := range aboutReadManifest(t, repo).Files {
				if name, ok := strings.CutPrefix(f.Path, "assets/"); ok {
					want[name] = f.SHA256
				}
			}
			if len(want) == 0 {
				t.Fatal("manifest.json に assets/ のファイルがない")
			}
			for name, sum := range want {
				if g, ok := got.Assets[name]; !ok {
					t.Errorf("Assets() に %s がない", name)
				} else if g != sum {
					t.Errorf("Assets() の %s の SHA-256 = %s, want %s", name, g, sum)
				}
			}
			for name := range got.Assets {
				if _, ok := want[name]; !ok {
					t.Errorf("manifest.json にない %s が Assets() にある", name)
				}
			}
		})
	}

	if after := moduleCached(t, developerCache); !slices.Equal(after, before) {
		t.Errorf("開発者のキャッシュの MarkViewKit の版 = %q, want %q（実行前と同じ）", after, before)
	}
}
