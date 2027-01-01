// Package sync は、go_MarkView の指定版から生成ライブラリを作る（D-08〜D-17）。
package sync

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/kznagamori/MarkViewKit/internal/licenses"
)

// 終了コード（D-08）。
const (
	ExitOK          = 0
	ExitFailed      = 1
	ExitUsage       = 2
	ExitInterrupted = 130
)

// modulePath は、mvksync を実行するリポジトリのモジュール名。
const modulePath = "github.com/kznagamori/MarkViewKit"

// Config は、mvksync の1回の実行に渡すもの。接続先の URL は変えられない。
type Config struct {
	Args    []string // プログラムの名前を除いた引数
	Version string   // 埋め込んだ mvksync のバージョン。空なら dev
	Dir     string   // 実行するフォルダー

	// DialContext は、ネットワークの接続を作る。nil なら通常の接続を使う。
	DialContext func(ctx context.Context, network, addr string) (net.Conn, error)
	// RootCAs は、信頼する証明書。nil なら OS のものを使う。
	RootCAs *x509.CertPool

	Plan      Plan  // 取り込みの一覧（D-12）
	Templates fs.FS // 生成ライブラリに入れるひな形（*.tmpl）

	Stdout io.Writer // 進み具合と結果
	Stderr io.Writer // 失敗の案内
}

// Main は、引数を調べて同期を行い、終了コードを返す。ctx の取り消しを中断とみなす。
func Main(ctx context.Context, cfg Config) int {
	title := "mvksync " + cmp.Or(cfg.Version, "dev")
	opts, f := parseArgs(cfg.Args)
	if f == nil && opts.version {
		fmt.Fprintln(cfg.Stdout, title)
		return ExitOK
	}
	if f == nil {
		f = checkRoot(cfg.Dir)
	}
	s := &session{cfg: cfg, tag: opts.tag, stage: stageTag}
	if f != nil {
		s.report(f)
		return ExitUsage
	}
	fmt.Fprintf(cfg.Stdout, "%s\n同期元: go_MarkView %s\n", title, s.tag)
	return s.run(ctx)
}

// MainWithSignals は、端末からの中断の合図を受け取れるようにして Main を呼ぶ（D-16）。
// 2回目からの合図は、後始末を途中でやめないように、受け取るだけにする。
func MainWithSignals(cfg Config) int {
	// Windows では、os.Interrupt が Ctrl+C と Ctrl+Break に当たる。
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return Main(ctx, cfg)
}

// options は、読み取った引数。
type options struct {
	tag     string // 空なら未指定
	version bool
}

// parseArgs は、引数を読む（D-08）。使えないものがあれば、すべて集めて失敗にする。
func parseArgs(args []string) (opts options, f *failure) {
	var unusable []string
	for i := 0; i < len(args); i++ {
		name, value, hasValue := strings.Cut(args[i], "=")
		switch name {
		case "-tag", "--tag":
			if !hasValue && i+1 < len(args) {
				i++
				value = args[i]
			}
			if opts.tag = value; strings.TrimSpace(value) == "" {
				opts.tag = ""
			}
			continue
		case "-version", "--version":
			if !hasValue {
				opts.version = true
				continue
			}
		}
		unusable = append(unusable, args[i])
	}
	switch {
	case len(unusable) > 0:
		return opts, failUsage("使えない引数があります", "使い方を確認し、正しい引数で実行してください。", unusable...)
	case opts.tag == "" && !opts.version:
		return opts, failUsage("タグが指定されていません", "公開済みの正式版またはプレリリースのタグを指定してください。")
	}
	return opts, nil
}

// checkRoot は、dir が MarkViewKit のリポジトリのルートかを、go.mod のモジュール名で確かめる。
func checkRoot(dir string) *failure {
	if data, err := os.ReadFile(filepath.Join(dir, TargetGoMod)); err == nil && moduleName(data) == modulePath {
		return nil
	}
	return failUsage("MarkViewKit のリポジトリのルートではありません", "リポジトリのルートで実行してください。")
}

// moduleName は、go.mod のモジュール名を返す。なければ空とする。
func moduleName(gomod []byte) string {
	lines := bufio.NewScanner(bytes.NewReader(gomod))
	for lines.Scan() {
		line, _, _ := strings.Cut(lines.Text(), "//")
		if words := strings.Fields(line); len(words) == 2 && words[0] == "module" {
			if name, err := strconv.Unquote(words[1]); err == nil {
				return name
			}
			return words[1]
		}
	}
	return ""
}

// session は、1回の同期。
type session struct {
	cfg   Config
	tag   string
	stage string     // 今の処理の、案内に表示する名前
	temp  *workspace // ロックを取るまでは nil

	software int // 載せた第三者のソフトウェアの件数
}

// run は、同期を行い、後始末をしてから結果を表示する。
func (s *session) run(ctx context.Context) int {
	var f *failure
	if err := s.guarded(ctx); err != nil {
		f = asFailure(err)
		if ctx.Err() != nil && !f.running {
			stopped := failInterrupted()
			if f.unrestored {
				stopped.unrestored, stopped.err = true, f.err
			}
			f = stopped
		}
	}
	f, left := s.cleanUp(f)
	if f == nil {
		fmt.Fprint(s.cfg.Stdout, successMessage(s.tag, s.software), left)
		return ExitOK
	}
	s.report(f)
	if left != "" {
		fmt.Fprint(s.cfg.Stderr, left)
	}
	if f.interrupted {
		return ExitInterrupted
	}
	return ExitFailed
}

// guarded は、同期の処理を行い、プログラムの異常（panic）もエラーとして返す。
func (s *session) guarded(ctx context.Context) (err error) {
	defer func() {
		if v := recover(); v != nil {
			err = failUnexpected(fmt.Errorf("panic: %v", v))
		}
	}()
	return s.steps(ctx)
}

// progress は、進み具合を表示し、失敗の案内に使う処理の名前を変える。
func (s *session) progress(number int, title, stage string) {
	s.stage = stage
	fmt.Fprintf(s.cfg.Stdout, "[%d/7] %s\n", number, title)
}

// steps は、同期の処理を、D-09 の順序で行う。
func (s *session) steps(ctx context.Context) error {
	s.stage = stageGenerate
	temp, err := openWorkspace(s.cfg.Dir)
	if err != nil {
		return err
	}
	s.temp = temp
	restored, err := Recover(s.cfg.Dir)
	if err != nil {
		return failUnrestored(nil, err)
	}
	if restored {
		fmt.Fprintln(s.cfg.Stdout, "前回の同期が途中で終わっていたため、生成物を元に戻しました。")
	}
	fmt.Fprintln(s.cfg.Stdout)
	if err := temp.prepare(); err != nil {
		return failWrite(err)
	}

	s.progress(1, "タグの確認", stageTag)
	github := newGitHub(s.cfg)
	if err := github.checkRelease(ctx, s.tag); err != nil {
		return err
	}

	s.progress(2, "ソースのダウンロード", stageDownload)
	if err := s.fetch(ctx, github); err != nil {
		return err
	}

	s.progress(3, "設定の対応状況の確認", stageSettings)
	source := os.DirFS(temp.path(sourceDir))
	config, err := checkSettings(source)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	s.progress(4, "ライブラリの生成", stageGenerate)
	settings, err := config.read()
	if err != nil {
		return err
	}
	work, err := filepath.Abs(temp.path(workDir))
	if err != nil {
		return failUnexpected(err)
	}
	g := &generator{source: source, templates: s.cfg.Templates, tag: s.tag, dir: filepath.Join(work, TargetLibrary)}
	if err := g.generate(ctx, s.cfg.Plan, settings); err != nil {
		return err
	}
	goTemp := filepath.Join(filepath.Dir(work), goTempDir)
	modules, err := prepareModules(ctx, goCommand{dir: work, temp: goTemp}, source)
	if err != nil {
		return err
	}

	s.progress(5, "ライセンスの走査", stageLicenses)
	if s.software, err = writeLicenses(g, source, s.tag, modules, filepath.Join(work, TargetLicenses)); err != nil {
		return err
	}
	if err := g.writeManifest(); err != nil {
		return err
	}

	s.progress(6, "生成結果の確認", stageGenerate)
	if err := CheckGenerated(ctx, work); err != nil {
		return upstreamUnlessCanceled(ctx, err)
	}

	s.progress(7, "生成物の入れ替え", stageGenerate)
	if err := NewSwap(s.cfg.Dir).Run(ctx); err != nil {
		var f *failure
		if ctx.Err() != nil || errors.As(err, &f) {
			return err
		}
		return failWrite(err)
	}
	return nil
}

// upstreamUnlessCanceled は、中断のほかのエラーを、生成の失敗にする。
func upstreamUnlessCanceled(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return failUpstream(err)
}

// writeLicenses は、第三者のライセンスを走査し、ルートと markview/ の両方のファイルに書く。載せた件数を返す。
func writeLicenses(g *generator, source fs.FS, tag string, modules []licenses.Module, rootFile string) (count int, err error) {
	list, problems, err := licenses.Scan(source, tag, modules, licenses.Supplements())
	if err != nil {
		return 0, failLicenses(err, nil, nil)
	}
	if len(problems) > 0 {
		var unknown, disallowed []string
		for _, p := range problems {
			if p.Disallowed {
				disallowed = append(disallowed, fmt.Sprintf("%s %s: %s（%s）", p.Name, p.Version, p.Reason, p.License))
			} else {
				unknown = append(unknown, fmt.Sprintf("%s %s: %s", p.Name, p.Version, p.Reason))
			}
		}
		return 0, failLicenses(nil, unknown, disallowed)
	}
	data, err := licenses.Format(list)
	if err != nil {
		return 0, failLicenses(err, nil, nil)
	}
	if err := os.WriteFile(rootFile, data, 0o644); err != nil {
		return 0, failWrite(err)
	}
	return len(list), g.write(TargetLicenses, KindGenerated, "", data)
}

// fetch は、ソースアーカイブを取得して展開する。
func (s *session) fetch(ctx context.Context, github *gitHub) error {
	path := s.temp.path(downloadDir, "source.tar.gz")
	if err := github.download(ctx, s.tag, path); err != nil {
		return err
	}
	archive, err := os.Open(path)
	if err != nil {
		return failWrite(err)
	}
	defer func() { _ = archive.Close() }()
	return Extract(ctx, archive, s.temp.path(sourceDir))
}

// cleanUp は、作業用フォルダーを片付ける。片付けられずに残った場合は、知らせる文を left で返す。
func (s *session) cleanUp(f *failure) (result *failure, left string) {
	if s.temp == nil {
		return f, ""
	}
	if f != nil && !f.unrestored {
		// 入れ替えの途中で異常が起きた場合も、元に戻す。
		if _, err := Recover(s.cfg.Dir); err != nil {
			f.unrestored, f.err = true, errors.Join(f.err, err)
		}
	}
	if f != nil && f.unrestored {
		// 復旧に必要なものだけを残す。ほかの残りは、次の同期が削除する。
		_ = s.temp.clean(lockName, backupDir, journalFile)
		s.temp.release()
		return f, ""
	}
	if err := s.temp.clean(lockName); err != nil {
		left = fmt.Sprintf("\n一時ファイルを削除できませんでした。次のフォルダーは、手で削除してください。\n  %s\n", s.temp.dir)
	}
	s.temp.remove()
	return f, left
}

// successMessage は、成功したときの結果と、続けて行うことの表示を作る（U-14）。
func successMessage(tag string, software int) string {
	return fmt.Sprintf(`
同期に成功しました。
  生成ライブラリ: markview/
  同期元のタグ: %[1]s
  第三者のソフトウェア: %[2]d件（THIRD-PARTY-LICENSES.txt）

続けて、次のことを行ってください。
  - task tidy を実行し、tests/ と確認用アプリの依存関係を更新する
  - README.md に記載した同期元のバージョンを %[1]s に更新する
`, tag, software)
}

// report は、失敗の案内を表示する。
func (s *session) report(f *failure) {
	library, _ := pathExists(filepath.Join(s.cfg.Dir, TargetLibrary))
	fmt.Fprint(s.cfg.Stderr, f.guide(s.tag, s.stage, library))
}
