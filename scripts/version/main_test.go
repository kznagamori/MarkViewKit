package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kznagamori/MarkViewKit/internal/moduletest"
)

// T-100: Git のタグと未コミットの変更の有無から、埋め込むバージョンを決める。
func TestT100_ResolvesVersionFromGit(t *testing.T) {
	// 利用者の Git の設定と、親のフォルダーのリポジトリを使わせない。
	config := filepath.Join(t.TempDir(), "gitconfig")
	if err := os.WriteFile(config, []byte("[safe]\n\tdirectory = *\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	base := t.TempDir()
	t.Setenv("GIT_CONFIG_GLOBAL", config)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CEILING_DIRECTORIES", base)
	for _, name := range []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_CONFIG_COUNT", "GIT_CONFIG_PARAMETERS"} {
		t.Setenv(name, "") // 終わりに元へ戻すため
		if err := os.Unsetenv(name); err != nil {
			t.Fatal(err)
		}
	}

	write := func(t *testing.T, dir, name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	commit := func(t *testing.T, dir, text string) {
		t.Helper()
		write(t, dir, "file.txt", text)
		moduletest.Git(t, dir, "add", "-A")
		moduletest.Git(t, dir, "commit", "-q", "-m", "test")
	}
	change := func(t *testing.T, dir string) { write(t, dir, "file.txt", "changed\n") }

	// want の <hash> は、コミットの短いハッシュを表す。
	for _, e := range []struct {
		name  string
		tags  []string
		after func(t *testing.T, dir string) // タグを付けた後の変更
		want  string
	}{
		{"正式版のタグ", []string{"v1.0.0"}, nil, "v1.0.0"},
		{"プレリリースのタグ", []string{"v1.0.0-rc.1"}, nil, "v1.0.0-rc.1"},
		{"正式版とプレリリースのタグ", []string{"v1.0.0-rc.2", "v1.0.0-rc.10", "v1.0.0"}, nil, "v1.0.0"},
		{"2つのプレリリースのタグ", []string{"v1.0.0-rc.2", "v1.0.0-rc.10"}, nil, "v1.0.0-rc.10"},
		{"形式の違うタグだけ", []string{"1.0.0", "v1.0", "v1.0.0-beta"}, nil, "dev-<hash>"},
		{"1つ前のコミットのタグ", []string{"v1.0.0"}, func(t *testing.T, dir string) { commit(t, dir, "second\n") }, "dev-<hash>"},
		{"タグがなく、ファイルを変えた", nil, change, "dev-<hash>-dirty"},
		{"タグがあり、ファイルを変えた", []string{"v1.0.0"}, change, "dev-<hash>-dirty"},
		{"タグがあり、新しいファイルがある", []string{"v1.0.0"}, func(t *testing.T, dir string) { write(t, dir, "new.txt", "new\n") }, "dev-<hash>-dirty"},
	} {
		t.Run(e.name, func(t *testing.T) {
			dir, err := os.MkdirTemp(base, "repo")
			if err != nil {
				t.Fatal(err)
			}
			moduletest.Git(t, dir, "init", "-q", "-b", "main")
			commit(t, dir, "first\n")
			for _, tag := range e.tags {
				moduletest.Git(t, dir, "tag", tag)
			}
			if e.after != nil {
				e.after(t, dir)
			}
			hash := strings.TrimSpace(moduletest.Git(t, dir, "rev-parse", "--short", "HEAD"))
			want := strings.ReplaceAll(e.want, "<hash>", hash)
			if got := resolveVersion(dir); got != want {
				t.Errorf("バージョン = %q, want %q（タグ %q）", got, want, e.tags)
			}
		})
	}

	t.Run("Git の管理対象ではないフォルダー", func(t *testing.T) {
		dir, err := os.MkdirTemp(base, "plain")
		if err != nil {
			t.Fatal(err)
		}
		write(t, dir, "file.txt", "first\n")
		if got := resolveVersion(dir); got != "dev" {
			t.Errorf("バージョン = %q, want %q", got, "dev")
		}
	})
}

// T-101: Windows のプロパティの、ファイルの版は数字だけ、製品バージョンは元の値にする。
func TestT101_WindowsFileVersionIsNumeric(t *testing.T) {
	for _, e := range []struct{ version, file, product string }{
		{"v1.2.3", "1.2.3.0", "v1.2.3"},
		{"v1.2.3-rc.1", "1.2.3.0", "v1.2.3-rc.1"},
		{"dev-272112c-dirty", "0.0.0.0", "dev-272112c-dirty"},
		{"dev", "0.0.0.0", "dev"},
	} {
		t.Run(e.version, func(t *testing.T) {
			file, product := windowsVersion(e.version)
			if file != e.file || product != e.product {
				t.Errorf("ファイルの版、製品バージョン = %q、%q, want %q、%q", file, product, e.file, e.product)
			}
		})
	}
}
