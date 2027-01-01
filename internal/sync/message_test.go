package sync

import (
	"bytes"
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kznagamori/MarkViewKit/internal/githubtest"
)

// originMark は、期待する文のファイルで、元のエラーの内容の行を示す文字。
const originMark = "    <元のエラー>"

// normalizeFailure は、失敗の案内のうち、OS や Go の版で変わる部分と、書き方が決まっていない部分だけを、
// 空でないことなどを確かめてから、決まった文字に置き換える。
func normalizeFailure(t testing.TB, text string, license ...string) string {
	t.Helper()
	var out []string
	in, origins := false, 0
	for line := range strings.Lines(text) {
		line = strings.TrimSuffix(line, "\n")
		switch {
		case strings.HasPrefix(line, "  エラーの詳細: "):
			in = true
		case strings.HasPrefix(line, "  対処方法: "):
			if origins > 0 {
				out = append(out, originMark)
			}
			in = false
		case in && strings.HasPrefix(line, "    - "):
			if len(license) > 0 && strings.Contains(line, license[0]) {
				// ライセンスの問題は、名称、版、理由があることを確かめる（書き方は決まっていない）。
				rest := line[len("    - "):]
				for _, word := range license {
					if !strings.Contains(rest, word) {
						t.Errorf("ライセンスの問題の行に %q がない: %q", word, line)
					}
					rest = strings.Replace(rest, word, "", 1)
				}
				if strings.Trim(rest, " :：（）()、-") == "" {
					t.Errorf("ライセンスの問題の行に、理由がない: %q", line)
				}
				line = "    - <" + license[0] + " " + license[1] + " と理由>"
			}
		case in:
			origins++
			if content, ok := strings.CutPrefix(line, "    "); !ok || strings.TrimSpace(content) == "" {
				t.Errorf("元のエラーの行が、4文字下げた空でない行ではない: %q", line)
			}
			continue
		case strings.Contains(line, usage):
			line = "<使い方>"
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n") + "\n"
}

// T-37: F-10 の表の失敗ごとに、決めた4つの内容を、決めた形式の全体で表示することを確かめる。
func TestT37_EachFailureShowsItsGuide(t *testing.T) {
	useGoProxy(t)
	release := func(w *world) {
		w.gh.Handle(githubtest.ReleaseURL(tagV120), githubtest.ReleaseHandler(tagV120, false, false))
	}
	// publish は、change で変えた同期元を用意する。
	publish := func(change func(map[string][]byte)) func(testing.TB, *world) {
		return func(_ testing.TB, w *world) {
			files := upstreamFiles()
			change(files)
			w.gh.Publish(tagV120, files)
		}
	}
	// archive は、リリースの確認には正常に応答し、ソースアーカイブの応答だけを変える。
	archive := func(h http.HandlerFunc) func(testing.TB, *world) {
		return func(_ testing.TB, w *world) {
			release(w)
			w.gh.Handle(githubtest.ArchiveURL(tagV120), h)
		}
	}
	status := func(code int) func(testing.TB, *world) {
		return func(_ testing.TB, w *world) {
			w.gh.Handle(githubtest.ReleaseURL(tagV120), githubtest.StatusHandler(code, nil))
		}
	}
	nothing := func(testing.TB, *world) {}

	tests := []struct {
		name      string // 期待する文のファイルの名前
		noLibrary bool   // 既存の生成ライブラリがない
		args      []string
		code      int
		prepare   func(testing.TB, *world)
		license   []string // ライセンスの問題の行にあるもの。名称、版の順
		// 元のエラーの行を表示するかどうかが、仕様書から決まらないもの。あれば空でないことだけを確かめる。
		originOptional bool
	}{
		{name: "tag-missing", args: []string{}, code: 2, prepare: nothing},
		{name: "tag-missing-no-library", noLibrary: true, args: []string{}, code: 2, prepare: nothing},
		{name: "unknown-argument", args: []string{"-tag", tagV120, "extra1", "extra2"}, code: 2, prepare: nothing},
		{name: "not-root", code: 2, prepare: func(t testing.TB, w *world) {
			writeFile(t, filepath.Join(w.repo, "go.mod"), []byte("module example.com/other\n\ngo 1.26.0\n"))
		}, originOptional: true},
		{name: "no-release", code: 1, prepare: status(404), originOptional: true},
		{name: "no-release-no-library", noLibrary: true, code: 1, prepare: status(404), originOptional: true},
		{name: "release-network", code: 1, prepare: func(_ testing.TB, w *world) { w.gh.Refuse(githubtest.APIHost) }},
		{name: "release-500", code: 1, prepare: status(500), originOptional: true},

		{name: "archive-refused", code: 1, prepare: func(_ testing.TB, w *world) { release(w); w.gh.Refuse(githubtest.CodeloadHost) }},
		{name: "archive-cut", code: 1, prepare: archive(abort)},
		{name: "archive-404", code: 1, prepare: archive(githubtest.StatusHandler(404, nil)), originOptional: true},
		{name: "archive-500", code: 1, prepare: archive(githubtest.StatusHandler(500, nil)), originOptional: true},
		{name: "archive-broken", code: 1, prepare: archive(githubtest.BytesHandler("application/x-gzip", []byte("<html>error</html>")))},
		{name: "settings", code: 1, prepare: publish(func(f map[string][]byte) {
			newSettings().drop("gitHubView", "frontMatter", "mermaidTheme", "mermaidColor", "plantumlTheme", "plantumlColor", "wavedromTheme").put(f)
		})},

		{name: "write-folder", code: 1, prepare: func(t testing.TB, w *world) {
			writeFile(t, filepath.Join(w.repo, ".mvksync"), []byte("フォルダーではない\n"))
		}},
		{name: "write-download", code: 1, prepare: func(t testing.TB, w *world) {
			w.gh.Publish(tagV120, upstreamFiles())
			w.gh.Handle(githubtest.ReleaseURL(tagV120), func(rw http.ResponseWriter, r *http.Request) {
				path := filepath.Join(w.repo, ".mvksync", "download")
				if err := os.RemoveAll(path); err != nil {
					t.Errorf("準備: %v", err)
				}
				if err := os.WriteFile(path, []byte("フォルダーではない\n"), 0o644); err != nil {
					t.Errorf("準備: %v", err)
				}
				githubtest.ReleaseHandler(tagV120, false, false)(rw, r)
			})
		}},
		{name: "packages", code: 1, prepare: publish(withAbsentModule)},
		{name: "license-unknown", code: 1, prepare: publish(func(f map[string][]byte) { require(f, "example.com/unknown", "v1.0.0") }),
			license: []string{"example.com/unknown", "v1.0.0"}},
		{name: "license-disallowed", code: 1, prepare: publish(func(f map[string][]byte) { require(f, "example.com/gpl", "v1.0.0") }),
			license: []string{"example.com/gpl", "v1.0.0", "GPL-3.0"}},
		{name: "cannot-extract", code: 1, prepare: publish(func(f map[string][]byte) { remove(f, "frontend/js/util.js") })},
		{name: "cannot-build", code: 1, prepare: publish(breakBuild)},
		{name: "interrupted", code: 130, prepare: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, !tt.noLibrary)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if tt.prepare == nil {
				interruptDownload(w, cancel)
			} else {
				tt.prepare(t, w)
			}
			args := tt.args
			if args == nil {
				args = []string{"-tag", tagV120}
			}
			r := w.runContext(ctx, args...)
			if r.code != tt.code {
				t.Errorf("終了コード = %d, want %d", r.code, tt.code)
			}
			got := normalizeFailure(t, r.err, tt.license...)
			if tt.originOptional {
				got = strings.Replace(got, originMark+"\n", "", 1)
			}
			if want := golden(t, "failures/"+tt.name+".txt"); got != want {
				t.Errorf("標準エラー出力（置き換えた後）=\n%s\nwant\n%s\n置き換える前 =\n%s", got, want, r.err)
			}
		})
	}
}

// panicWriter は、ライブラリの生成が始まった表示を受け取ったときに panic を起こす、進み具合の受け取り先。
type panicWriter struct {
	bytes.Buffer
	panicked bool
}

func (w *panicWriter) Write(p []byte) (int, error) {
	n, err := w.Buffer.Write(p)
	if !w.panicked && strings.Contains(w.String(), "[4/7]") {
		w.panicked = true
		panic("検証用の予想しない異常")
	}
	return n, err
}

// T-38: 予想しない異常（panic）が起きても、後始末をし、同じ形で案内することを確かめる。
func TestT38_PanicIsReportedAsFailure(t *testing.T) {
	t.Parallel()
	w := newWorld(t, true)
	w.gh.Publish(tagV120, upstreamFiles())
	before := readTree(t, w.repo)
	stdout := &panicWriter{}
	w.cfg.Stdout = stdout
	r := w.sync(tagV120)
	if !stdout.panicked {
		t.Fatalf("対照: panic を起こしていない: %s\n%s", r, stdout.String())
	}
	if r.code != 1 {
		t.Errorf("終了コード = %d, want 1", r.code)
	}
	if got, want := normalizeFailure(t, r.err), golden(t, "failures/unexpected.txt"); got != want {
		t.Errorf("標準エラー出力（置き換えた後）=\n%s\nwant\n%s\n置き換える前 =\n%s", got, want, r.err)
	}
	expectTree(t, "リポジトリの内容が変わった", readTree(t, w.repo), before)
}

// summaryRows は、THIRD-PARTY-LICENSES.txt の一覧の行数を数える。
func summaryRows(t testing.TB, text string) int {
	t.Helper()
	_, rest, ok := strings.Cut(text, "\nSummary\n=======\n")
	if !ok {
		t.Fatalf("一覧がない:\n%.300s", text)
	}
	table, _, ok := strings.Cut(rest, "\n\n")
	if !ok {
		t.Fatalf("一覧の終わりがない:\n%.300s", rest)
	}
	return strings.Count(table, "\n") // 見出しの行を除いた数
}

// T-39: 成功したときに、7つの段階、タグ、実際の件数、続けて行うことを表示することを確かめる。
func TestT39_SuccessShowsNextSteps(t *testing.T) {
	useGoProxy(t)
	tests := []struct {
		name   string // 期待する文のファイルの名前
		count  int
		change func(files map[string][]byte)
	}{
		// go_MarkView 1、Go のパッケージ 3、vendor.json 6、KaTeX fonts、github-markdown-css、Octicons
		{"thirteen", 13, func(map[string][]byte) {}},
		// 上から、winonly と tiny-dep を除いたもの
		{"eleven", 11, func(f map[string][]byte) {
			f["internal/ostheme/ostheme_windows.go"] = []byte("package ostheme\n\nfunc name() string { return \"windows\" }\n")
			remove(f, "frontend/vendor/mermaid/THIRD_PARTY_NOTICES")
			replaceIn(f, "frontend/vendor/vendor.json", `  {"name": "tiny-dep", "version": "", "spdx": "MIT", "license": "mermaid/THIRD_PARTY_NOTICES", "bundledIn": "Mermaid"},`+"\n", "")
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			files := upstreamFiles()
			tt.change(files)
			w := newWorld(t, true)
			w.cfg.Version = "v1.0.0-rc.3"
			w.gh.Publish(tagV120, files)
			r := w.sync(tagV120)
			if r.code != 0 || r.err != "" {
				t.Errorf("終了コード 0 と、空の標準エラー出力にならない: %s", r)
			}
			if want := golden(t, "success/"+tt.name+".txt"); r.out != want {
				t.Errorf("標準出力 =\n%s\nwant\n%s", r.out, want)
			}
			if t.Failed() {
				return // 同期に成功していないので、ファイルは調べられない
			}
			if got := summaryRows(t, readFile(t, w.repo, "THIRD-PARTY-LICENSES.txt")); got != tt.count {
				t.Errorf("THIRD-PARTY-LICENSES.txt の一覧の行数 = %d, want %d", got, tt.count)
			}
		})
	}
}
