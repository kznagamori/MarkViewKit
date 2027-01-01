package sync

import (
	"context"
	"net/http"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/kznagamori/MarkViewKit/internal/githubtest"
	"github.com/kznagamori/MarkViewKit/internal/testenv"
)

// usage は、使い方に表示するコマンド（U-14）。
const usage = "go run ./cmd/mvksync -tag <タグ>"

// T-01: 引数とフォルダーの誤りでは、通信も書き込みもせずに、終了コード 2 で中止することを確かめる。
func TestT01_InvalidArgumentsStopBeforeAnyWork(t *testing.T) {
	t.Parallel()
	// 対照: 正しい引数では、同じ調べ方で要求が届くことを確かめる。
	t.Run("対照: 正しい引数", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t, true)
		w.gh.Handle(githubtest.ReleaseURL(tagV120), githubtest.StatusHandler(http.StatusNotFound, nil))
		if r := w.sync(tagV120); len(w.gh.Requests()) == 0 {
			t.Errorf("要求が届かない: %s", r)
		}
	})

	tests := []struct {
		name         string
		args         []string
		gomod        string // 空なら変えない。"-" なら削除する
		tag, detail  string
		fix          string
		showsUsage   bool
		unusableArgs string
	}{
		{name: "引数なし", tag: "未指定", detail: "タグが指定されていません", fix: "公開済みの正式版またはプレリリースのタグを指定してください。", showsUsage: true},
		{name: "空のタグ", args: []string{"-tag", ""}, tag: "未指定", detail: "タグが指定されていません", fix: "公開済みの正式版またはプレリリースのタグを指定してください。", showsUsage: true},
		{name: "空白だけのタグ", args: []string{"-tag", "  "}, tag: "未指定", detail: "タグが指定されていません", fix: "公開済みの正式版またはプレリリースのタグを指定してください。", showsUsage: true},
		{name: "定めていない引数", args: []string{"-latest"}, tag: "未指定", detail: "使えない引数があります", fix: "使い方を確認し、正しい引数で実行してください。", showsUsage: true, unusableArgs: "-latest"},
		{name: "余分な値", args: []string{"-tag", "v1.2.0", "extra"}, tag: "v1.2.0", detail: "使えない引数があります", fix: "使い方を確認し、正しい引数で実行してください。", showsUsage: true, unusableArgs: "extra"},
		{name: "go.mod のないフォルダー", args: []string{"-tag", "v1.2.0"}, gomod: "-", tag: "v1.2.0", detail: "MarkViewKit のリポジトリのルートではありません", fix: "リポジトリのルートで実行してください。"},
		{name: "別のモジュール", args: []string{"-tag", "v1.2.0"}, gomod: "module github.com/kznagamori/MarkViewKit/tests\n\ngo 1.26.0\n", tag: "v1.2.0", detail: "MarkViewKit のリポジトリのルートではありません", fix: "リポジトリのルートで実行してください。"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			files := repoFiles(true)
			switch tt.gomod {
			case "":
			case "-":
				remove(files, "go.mod")
			default:
				files["go.mod"] = []byte(tt.gomod)
			}
			repo := filepath.Join(t.TempDir(), "repo")
			writeTree(t, repo, files)
			w := worldAt(t, repo)
			before := readTree(t, repo)

			r := w.run(tt.args...)
			expectFailure(t, r, 2, stepTag, tt.detail)
			if got := field(r.err, "指定されたタグ"); got != tt.tag {
				t.Errorf("指定されたタグ = %q, want %q", got, tt.tag)
			}
			if got := field(r.err, "対処方法"); got != tt.fix {
				t.Errorf("対処方法 = %q, want %q", got, tt.fix)
			}
			if tt.showsUsage && !strings.Contains(r.err, usage) {
				t.Errorf("使い方 %q を表示していない:\n%s", usage, r.err)
			}
			if got := strings.Join(bullets(r.err), ","); got != tt.unusableArgs {
				t.Errorf("使えない引数の一覧 = %q, want %q", got, tt.unusableArgs)
			}
			if r.out != "" {
				t.Errorf("標準出力 = %q, want 空", r.out)
			}
			if urls, dials := w.gh.URLs(), w.gh.Dials(); len(urls) != 0 || len(dials) != 0 {
				t.Errorf("要求 = %q、接続 = %q, want どちらもなし", urls, dials)
			}
			expectTree(t, "フォルダーの内容が変わった", readTree(t, repo), before)
		})
	}
}

// T-02: 結果に応じた終了コードになり、進み具合と結果は標準出力、失敗の案内は標準エラー出力だけに出ることを確かめる。
func TestT02_ExitCodeAndStreams(t *testing.T) {
	useGoProxy(t)
	const (
		guide    = "同期を中止しました。"
		progress = "[1/7] タグの確認\n"
	)

	t.Run("成功", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t, true)
		w.gh.Publish(tagV120, upstreamFiles())
		r := w.sync(tagV120)
		if r.code != 0 || r.err != "" {
			t.Errorf("終了コード 0 と、空の標準エラー出力にならない: %s", r)
		}
		for _, want := range []string{progress, "[7/7] 生成物の入れ替え\n", "同期に成功しました。\n"} {
			if !strings.Contains(r.out, want) {
				t.Errorf("標準出力に %q がない:\n%s", want, r.out)
			}
		}
	})
	t.Run("リリースがない", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t, true)
		w.gh.Handle(githubtest.ReleaseURL(tagV120), githubtest.StatusHandler(http.StatusNotFound, nil))
		r := w.sync(tagV120)
		if r.code != 1 || !strings.HasPrefix(r.err, guide+"\n") {
			t.Errorf("終了コード 1 と、標準エラー出力の失敗の案内にならない: %s", r)
		}
		if !strings.Contains(r.out, progress) || strings.Contains(r.out, guide) || strings.Contains(r.out, "[2/7]") {
			t.Errorf("標準出力が、始めた処理までの進み具合だけではない:\n%s", r.out)
		}
	})
	t.Run("引数の誤り", func(t *testing.T) {
		t.Parallel()
		r := newWorld(t, true).run()
		if r.code != 2 || r.out != "" {
			t.Errorf("終了コード 2 と、空の標準出力にならない: %s", r)
		}
		if !strings.HasPrefix(r.err, guide+"\n") || !strings.Contains(r.err, usage) {
			t.Errorf("標準エラー出力に、失敗の案内と使い方がない:\n%s", r.err)
		}
	})
	t.Run("ソースの取得中の中断", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t, true)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		interruptDownload(w, cancel)
		r := w.runContext(ctx, "-tag", tagV120)
		if r.code != 130 || !strings.HasPrefix(r.err, guide+"\n") || !strings.Contains(r.err, detailInterrupted) {
			t.Errorf("終了コード 130 と、標準エラー出力の中断の案内にならない: %s", r)
		}
		if !strings.Contains(r.out, progress+"[2/7] ソースのダウンロード\n") || strings.Contains(r.out, guide) || strings.Contains(r.out, "[3/7]") {
			t.Errorf("標準出力が、始めた処理までの進み具合だけではない:\n%s", r.out)
		}
	})
}

// interruptDownload は、ソースアーカイブの応答を途中で止め、cancel を呼ぶようにする。
func interruptDownload(w *world, cancel func()) {
	w.gh.Handle(githubtest.ReleaseURL(tagV120), githubtest.ReleaseHandler(tagV120, false, false))
	w.gh.Handle(githubtest.ArchiveURL(tagV120), func(rw http.ResponseWriter, r *http.Request) {
		startBody(rw)
		cancel()
		<-r.Context().Done()
	})
}

// T-03: -version では、埋め込んだ値の1行だけを表示し、同期を始めないことを確かめる。
func TestT03_VersionPrintsOneLine(t *testing.T) {
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOTOOLCHAIN", "local")
	root := testenv.Root(t)
	tests := []struct{ name, version, want string }{
		{"埋め込んだ値", "v1.0.0-rc.1", "mvksync v1.0.0-rc.1\n"},
		{"値なし", "", "mvksync dev\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			exe := filepath.Join(t.TempDir(), "mvksync")
			if runtime.GOOS == "windows" {
				exe += ".exe"
			}
			args := []string{"build", "-o", exe}
			if tt.version != "" {
				args = append(args, "-ldflags", "-X main.version="+tt.version)
			}
			mustGo(t, root, append(args, "./cmd/mvksync")...)
			ctx, cancel := context.WithTimeout(t.Context(), limit)
			defer cancel()
			cmd := exec.CommandContext(ctx, exe, "-version")
			cmd.Dir = t.TempDir()
			writeTree(t, cmd.Dir, repoFiles(false))
			var stderr strings.Builder
			cmd.Stderr = &stderr
			out, err := cmd.Output()
			if err != nil || string(out) != tt.want || stderr.String() != "" {
				t.Errorf("実行ファイル: エラー = %v、標準出力 = %q（want %q）、標準エラー出力 = %q（want 空）", err, out, tt.want, stderr.String())
			}

			// 要求と書き込みがないことは、プロセスの中で調べる。
			w := newWorld(t, true)
			w.cfg.Version = tt.version
			before := readTree(t, w.repo)
			r := w.run("-version")
			if r.code != 0 || r.out != tt.want || r.err != "" {
				t.Errorf("入口の処理: %s\nwant 標準出力 %q", r, tt.want)
			}
			if urls, dials := w.gh.URLs(), w.gh.Dials(); len(urls) != 0 || len(dials) != 0 {
				t.Errorf("要求 = %q、接続 = %q, want どちらもなし", urls, dials)
			}
			expectTree(t, "フォルダーの内容が変わった", readTree(t, w.repo), before)
		})
	}
}
