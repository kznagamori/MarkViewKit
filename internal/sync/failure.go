package sync

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// 案内に表示する処理の名前（D-09）。
const (
	stageTag      = "タグの確認"
	stageDownload = "ソースのダウンロード"
	stageSettings = "設定の対応状況の確認"
	stageGenerate = "ライブラリの生成"
	stageLicenses = "ライセンスの走査"
)

// failure は、案内に表示する失敗（D-16）。指定されたタグは、表示するときに加える。
type failure struct {
	stage  string // 失敗した処理。空なら、失敗したときに行っていた処理
	causes []cause
	err    error // 元のエラー。なければ nil

	usage       bool // 引数の誤り
	interrupted bool // 開発者による中断
	running     bool // 別の同期が実行中
	unrestored  bool // 生成物を元に戻せなかった
}

// cause は、失敗の原因の1つ。文は U-14 の「失敗の文」の表のとおりとする。
type cause struct {
	detail string   // エラーの詳細
	fix    string   // 対処方法
	items  []string // 1行に1つずつ、「- 」を付けて並べるもの
}

func (f *failure) Error() string {
	var parts []string
	for _, c := range f.causes {
		parts = append(parts, strings.Join(append([]string{c.detail}, c.items...), ", "))
	}
	if f.err != nil {
		parts = append(parts, f.err.Error())
	}
	return strings.Join(parts, ": ")
}

func (f *failure) Unwrap() error { return f.err }

// newFailure は、原因が1つの失敗を作る。
func newFailure(err error, detail, fix string, items ...string) *failure {
	return &failure{causes: []cause{{detail, fix, items}}, err: err}
}

func failUsage(detail, fix string, items ...string) *failure {
	f := newFailure(nil, detail, fix, items...)
	f.stage, f.usage = stageTag, true
	return f
}

func failNoRelease() *failure {
	return newFailure(nil, "公開済みのリリースがありません", "GitHub Releases でタグを確認し、指定を修正してください。")
}

// failNetwork は、GitHub に接続できないか、通信が途中で切れた失敗。
func failNetwork(err error) *failure {
	return newFailure(err, "GitHub に接続できないか、通信が途中で切れました", "通信環境を確認し、復旧後に再実行してください。")
}

const fixGitHub = "GitHub の状態を確認し、時間をおいて再実行してください。"

// failStatus は、GitHub がエラーを返した失敗。
func failStatus(status int) *failure {
	return newFailure(nil, fmt.Sprintf("GitHub がエラーを返しました（応答の番号: %d）", status), fixGitHub)
}

// failRateLimit は、利用回数の制限による失敗。reset は制限が解ける時刻で、分からなければゼロ値とする。
func failRateLimit(reset time.Time) *failure {
	detail := "GitHub の利用回数の制限に達しました"
	if !reset.IsZero() {
		detail += "（解除の時刻: " + reset.UTC().Format("2006-01-02 15:04") + " UTC）"
	}
	return newFailure(nil, detail, fixGitHub+"環境変数 GITHUB_TOKEN にトークンを設定すると、制限が緩くなります。")
}

// failBroken は、ソースアーカイブが壊れている失敗。
func failBroken(err error) *failure {
	return newFailure(err, "取得したソースが壊れていて展開できません", "再実行してください。")
}

// failSettings は、表示設定の不足による失敗。
func failSettings(missing []string) *failure {
	return newFailure(nil, "次の表示設定に対応していません", "4項目すべてに対応するリリースのタグを指定してください。", missing...)
}

// failWrite は、一時ファイルか生成物を書き込めない失敗。
func failWrite(err error) *failure {
	return newFailure(err, "一時ファイルの保存先か生成先に書き込めません", "書き込みの権限と空き容量を確認し、書き込める状態にしてから再実行してください。")
}

// failUpstream は、描画に必要な処理を取り出せないか、ビルドできない失敗。
// 設定の確認の途中で分かった場合も「ライブラリの生成」の失敗とする（D-11）。
func failUpstream(err error) *failure {
	f := newFailure(err, "描画に必要な処理を取り出せないか、ビルドできません", "別のリリースのタグを指定するか、生成システムを指定版の構成に合わせて修正してください。")
	f.stage = stageGenerate
	return f
}

// failPackages は、Go のパッケージを取得できない失敗。
func failPackages(err error) *failure {
	return newFailure(err, "Go のパッケージをダウンロードできません", "通信環境を確認し、復旧後に再実行してください。")
}

// failLicenses は、ライセンスの問題による失敗。unknown は確認できないもの、disallowed は許容していないもの。
// err は、ソフトウェアの記載の漏れなど、1つのソフトウェアの問題として示せないエラーで、なければ nil とする。
func failLicenses(err error, unknown, disallowed []string) *failure {
	f := &failure{stage: stageLicenses, err: err}
	if err != nil || len(unknown) > 0 {
		f.causes = append(f.causes, cause{"ライセンスを確認できないソフトウェアがあります", "配布元でライセンスを確認し、生成システムに情報を補うか、別のリリースのタグを指定してください。", unknown})
	}
	if len(disallowed) > 0 {
		f.causes = append(f.causes, cause{"許容していないライセンスのソフトウェアがあります", "そのソフトウェアを含まないリリースのタグを指定するか、取り除くか許容するかを判断して生成システムを修正してください。", disallowed})
	}
	return f
}

func failInterrupted() *failure {
	f := newFailure(nil, "開発者が中断しました", "必要に応じて再実行してください。")
	f.interrupted = true
	return f
}

func failRunning() *failure {
	f := newFailure(nil, "別の同期が実行中です", "実行中の同期が終わってから再実行してください。")
	f.stage, f.running = stageGenerate, true
	return f
}

// failUnexpected は、U-14 の表にない失敗。
func failUnexpected(err error) *failure {
	return newFailure(err, "予期しないエラーが発生しました", "エラーの詳細を確認し、原因を解消してから再実行してください。")
}

// failUnrestored は、生成物を元に戻せなかった失敗。cause は、入れ替えを止めた元の失敗で、なければ nil とする。
func failUnrestored(cause, err error) *failure {
	f := failWrite(errors.Join(cause, err))
	f.stage, f.unrestored = stageGenerate, true
	return f
}

// asFailure は、err を案内できる形にする。
func asFailure(err error) *failure {
	var f *failure
	if errors.As(err, &f) {
		return f
	}
	return failUnexpected(err)
}

// guide は、失敗の案内を作る（U-14）。library は、既存の生成ライブラリがあるかを示す。
func (f *failure) guide(tag, stage string, library bool) string {
	if f.stage != "" {
		stage = f.stage
	}
	if tag == "" {
		tag = "未指定"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "同期を中止しました。\n\n  指定されたタグ: %s\n  失敗した処理: %s\n", tag, stage)
	for _, c := range f.causes {
		fmt.Fprintf(&b, "  エラーの詳細: %s\n", c.detail)
		for _, item := range c.items {
			fmt.Fprintf(&b, "    - %s\n", item)
		}
	}
	if f.err != nil {
		for line := range strings.Lines(f.err.Error()) {
			if line = strings.TrimSpace(line); line != "" {
				fmt.Fprintf(&b, "    %s\n", line)
			}
		}
	}
	for _, c := range f.causes {
		fmt.Fprintf(&b, "  対処方法: %s\n", c.fix)
	}
	if f.usage {
		b.WriteString("\n使い方: go run ./cmd/mvksync -tag <タグ>\n")
	}
	switch {
	case f.running:
	case f.unrestored:
		b.WriteString("\n生成物を元に戻せませんでした。.mvksync/ に元の内容が残っています。削除しないでください。\n" +
			"markview/ のファイルを使っているプログラムを閉じてから、もう一度同期を実行すると、元に戻ります。\n")
	case library:
		b.WriteString("\n既存の生成ライブラリは変更していません。\n")
	default:
		b.WriteString("\n生成ライブラリは出力していません。\n")
	}
	return b.String()
}
