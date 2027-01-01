# 実装進捗管理

MarkViewKit の初版の実装を、1回のセッションで完了できる大きさの「区切り」に分けて、実装する順に並べたもの。会話の履歴がない新しいセッションでも、このファイルと[コード実装実行プロンプト](prompt.md)だけで、続きから始められるように書く。

- 進め方（開始、一時停止、再開、仕様の誤りの扱いなど）は[コード実装実行プロンプト](prompt.md)に従う。
- 何を作るかは[仕様書](../specs/README.md)を正とする。このファイルには、仕様を写さず、ID で示す。
- このファイルは、メインのエージェントだけが更新する。

## 今の状態

| 項目 | 内容 |
| --- | --- |
| 次に行う区切り | 11 |
| 状態 | 未着手（区切り 1〜10 は完了） |
| 次に行うこと | 区切り 11（画像の表示と外部との通信）を始める |
| ブランチ | `feature/initial-implementation` |
| プルリクエスト | [#7](https://github.com/kznagamori/MarkViewKit/pull/7)（下書き） |
| 最後の更新 | 2027-01-02 |

## 区切りの一覧

「状態」は、未着手、作業中、一時停止、完了のどれかとする。「CI」は、push した内容で、その区切りまでのテストが GitHub Actions の macOS と Linux（対象のもの）でも合格したら「済」とする。push するのは区切り 5 からなので、2〜4 の CI は 5 でまとめて確かめる。

| 番号 | 内容 | 前提 | 主な仕様 | 状態 | CI | 完了した日 |
| --- | --- | --- | --- | --- | --- | --- |
| [1](#区切り-1-未確認のことを試作で確かめる) | 未確認のことを試作で確かめる（Windows） | — | D-04〜D-06、D-26、D-28、D-30、D-32 | 完了 | 不要 | 2027-01-02 |
| [2](#区切り-2-ライセンスの判定とバージョンの決定) | ライセンスの判定と、バージョンの決定 | — | D-04、D-38、D-39 | 完了 | 済 | 2027-01-02 |
| [3](#区切り-3-同期の前半引数取得設定の確認入れ替え) | 同期の前半（引数、取得、設定の確認、入れ替え） | 2 | D-08〜D-11、D-15、D-16 | 完了 | 済 | 2027-01-02 |
| [4](#区切り-4-同期の後半生成と確認) | 同期の後半（生成と確認） | 3 | D-12〜D-14、D-17、D-38 | 完了 | 済 | 2027-01-02 |
| [5](#区切り-5-同期の中断復旧案内) | 同期の中断、復旧、案内。下書きのプルリクエスト | 4 | D-09、D-15、D-16、U-14 | 完了 | 済 | 2027-01-02 |
| [6](#区切り-6-取り込みの一覧と最初の生成) | 取り込みの一覧と、最初の生成 | 5 | D-12、D-18、D-37、D-38 | 完了 | 済 | 2027-01-02 |
| [7](#区切り-7-go-の変換設定配信) | Go の変換、設定、配信 | 6 | D-19〜D-23、D-26、D-35 | 完了 | 済 | 2027-01-02 |
| [8](#区切り-8-画像の判定と配信) | 画像の判定と配信 | 7 | D-22〜D-25 | 完了 | 済 | 2027-01-02 |
| [9](#区切り-9-画面側の土台) | 画面側の土台（iframe、本文、図と数式） | 1、8 | D-27〜D-30 | 完了 | 済 | 2027-01-02 |
| [10](#区切り-10-エラーと完了の通知打ち切り) | エラーと完了の通知、打ち切り | 9 | D-30、D-32〜D-34 | 完了 | 済 | 2027-01-02 |
| [11](#区切り-11-画像の表示と外部との通信) | 画像の表示と、外部との通信 | 10 | D-29、D-31、D-32 | 未着手 | 未 | |
| [12](#区切り-12-リンクキースクロール表示領域) | リンク、キー、スクロール、表示領域 | 11 | D-28、D-29、D-35、D-36 | 未着手 | 未 | |
| [13](#区切り-13-同期元との表示の比較) | 同期元との表示の比較（Chrome） | 12 | D-12、D-28、U-01〜U-12 | 未着手 | 未 | |
| [14](#区切り-14-確認用アプリの受け入れ条件と取り込み) | 確認用アプリ: 受け入れ条件と取り込み | 13 | D-04〜D-06、U-15、U-16 | 未着手 | 未 | |
| [15](#区切り-15-確認用アプリの-e2e-と比較) | 確認用アプリ: E2E と比較、3つの OS | 14 | D-06、D-07 | 未着手 | 未 | |
| [16](#区切り-16-本物の同期と描画時間) | 本物の同期と描画時間 | 15 | D-06、D-08〜D-17 | 未着手 | 不要 | |
| [17](#区切り-17-仕上げと回帰の確認) | 仕上げと、すべてのテストの回帰の確認 | 16 | すべて | 未着手 | 未 | |

区切り 1 と 2 は互いに依存しないので、どちらから始めてもよい。ほかは順に行う。

この順にする理由は次のとおり。

- 同期のテストの多くは、ライセンスの走査まで成功しないと合格しない。このため、ライセンスを先に作る。
- 生成ライブラリのテスト（`internal/markviewtest/`、ブラウザ、確認用アプリ）は、生成した `markview/` を対象にする。手で作った `markview/` に処理を足しても、同期で失われる。
- 生成結果の確認（D-14）は、画面側の JavaScript の `import` も調べる。このため、区切り 6 で、画面側のひな形も最小限のものを用意する。

## 共通の完了の条件

どの区切りも、区切りごとの条件に加えて、次のすべてを満たしたら完了とする。

1. 「テスト」に挙げた ID が、対象の環境ですべて合格する。環境が足りずにスキップされたものは、合格としない。
2. それまでの区切りで合格したテストが、すべて合格する。後の区切りのテストは、失敗していてよい（Q-134）。
3. `task build` と `task lint:common` が合格する。`tests/apps/` か `markview/` を変えた区切りでは `task lint` も合格する。
4. 区切り 6 からは、ひな形、取り込みの一覧、生成システムを変えたら `task sync TAG=v1.2.0` で再生成し、T-40 が合格する。`markview/` を手で直さない。
5. このファイルを更新し、コミットする。区切り 5 からは push もする。

テストのコマンドの例を示す。時間を短くするため、直している間は ID を絞り、区切りの終わりに全体を実行する。

```
go test -run "TestT(84|85|87)_" ./internal/licenses
go test -run "TestT42_" ./internal/markviewtest
go -C tests test -run "TestT119_" ./browser
go -C tests test -tags apps -count=1 -run "TestApps/wailsv3/accept" ./apptest
```

- ブラウザのテストの前に `task testdocs`、T-106 と T-107 の前に `task upstream` が必要である。
- 確認用アプリのテストの前に `task app:v3` と `task app:v2` でビルドする。`markview/` を変えたら、ビルドし直す。
- `moduletest.CopyRepo` を使うテスト（T-147、T-149、T-150、T-170、T-171）は、コミットした内容だけを使う。変更をコミットしてから実行する。

## 区切りの詳細

「並列に進められる作業」は、変更するファイルが重ならないように分けている。ファイル名のうち、まだないものは予定であり、変えてもよい。変えた場合は「決めた内容と理由」に書く。「メイン」は、メインのエージェントが行う。

### 区切り 1: 未確認のことを試作で確かめる

[実装仕様書の「未確認のこと」](../specs/design/README.md#事前に確かめたことと実装の初めに確かめること)のうち、Windows で確かめられるものを、捨てる試作で確かめる。試作はリポジトリの外に作り、コミットしない。

| 関連 | ID |
| --- | --- |
| 仕様 | D-04、D-05、D-06、D-26、D-28、D-30、D-32、D-33 |
| テスト | なし（結果は、後の区切りのテストで使う） |

| 並列に進められる作業 | 変更するファイル |
| --- | --- |
| A: Wails v3 の WebView2 で、D-26 の CSP と `sandbox` を付けた iframe が表示できること | 試作だけ |
| B: WebView2 で、時間の上限を過ぎた Mermaid の図の後に次の図を描けること。画面が隠れている間も `image.decode()` が終わること | 試作だけ |
| C: Chrome で、Mermaid の分割ファイルの読み込みの失敗と構文エラーを、例外の `code` と `cause` で見分けられること | 試作だけ |
| D: `wails3` を使わずに、Wails v3 の確認用アプリの実行ファイルに、アイコンとプロパティを入れる方法 | 試作だけ |
| メイン: 結果の記録 | `docs/specs/design/README.md`、このファイル |

完了の条件:

- 4つの結果が、`docs/specs/design/README.md` の表（確かめたことの表へ移す）と、このファイルの「未確認のことの結果」に書かれている。
- D の方法を、D-04 と D-05 に反映している。
- 問題があった場合は、仕様を変える前にユーザに確認し、決定を記録している。

macOS と Linux の iframe と CSP は区切り 9、120秒の上限は区切り 14 と 15 で、GitHub Actions を使って確かめる（Q-134）。

### 区切り 2: ライセンスの判定とバージョンの決定

同期とは独立して動く関数を作る。

| 関連 | ID |
| --- | --- |
| 要求 | F-18、NF-07 |
| 仕様 | D-04、D-38、D-39 |
| テスト | T-84〜T-88、T-90〜T-93、T-95、T-96、T-100、T-101 |
| 読む仕様書 | [about.md](../specs/design/about.md)、[development.md](../specs/design/development.md) の D-04、[unit-about.md](../specs/testing/unit-about.md) |

先にメインが、`internal/licenses/licenses.go` の関数の定義を、下のファイルに分ける。型は `licenses.go` に残す。

| 並列に進められる作業 | 変更するファイル |
| --- | --- |
| A: 種類と著作権表示の判定（T-84、T-85、T-87） | `internal/licenses/detect.go` |
| B: 文書の選択と補足（T-86、T-88） | `internal/licenses/document.go`、`internal/licenses/texts/`（MarkViewKit が持つ Apache-2.0 と OFL-1.1 の全文） |
| C: 同梱の部品の読み取り（T-90〜T-93） | `internal/licenses/bundled.go` |
| D: ファイルの形式（T-95、T-96） | `internal/licenses/format.go` |
| E: バージョン（T-100、T-101） | `scripts/version/main.go` |

完了の条件: 上の ID が合格する。C は A と B の関数を使うので、C のテストは A と B の後に実行する。

### 区切り 3: 同期の前半（引数、取得、設定の確認、入れ替え）

`mvksync` の入口から設定の確認までと、単独で確かめられる入れ替えの関数を作る。

| 関連 | ID |
| --- | --- |
| 要求 | F-03、F-04、F-08〜F-10 |
| 仕様 | D-08〜D-11、D-15、D-16、U-14 |
| テスト | T-01、T-03〜T-05、T-07、T-09〜T-12、T-14、T-17、T-31、T-32、T-26 のうち `TestT26_SwapRetriesWhileFileIsOpen` |
| 読む仕様書 | [sync.md](../specs/design/sync.md)、[tools.md](../specs/ui/tools.md) の U-14、[unit-sync.md](../specs/testing/unit-sync.md)、[unit.md](../specs/testing/unit.md) |

先にメインが、失敗を表す型（失敗した処理、タグ、詳細、対処方法の4つ。D-16）と、処理の段階の呼び出しを決める。

| 並列に進められる作業 | 変更するファイル |
| --- | --- |
| A: リリースの確認、ダウンロード、展開（T-04、T-05、T-07、T-09、T-10） | `internal/sync/github.go`、`internal/sync/archive.go` |
| B: `config.go` と `state.js` の読み取り（T-11、T-12、T-14） | `internal/sync/settings.go` |
| C: 入れ替えと復旧（T-31、T-32、T-26 の一部） | `internal/sync/swap.go` |
| D: ロックと、版の範囲の比較（T-17） | `internal/sync/lock_windows.go`、`internal/sync/lock_unix.go`、`internal/sync/semver.go` |
| メイン: 引数、全体の流れ、失敗の型と表示（T-01、T-03） | `internal/sync/sync.go`、`internal/sync/failure.go`、`internal/sync/plan.go` |

完了の条件: 上の ID が合格する。

注意: 生成システムは標準ライブラリだけで作る。Windows のロック（共有なしで開く）も `syscall` で行い、`golang.org/x/sys` を加えない。

### 区切り 4: 同期の後半（生成と確認）

ファイルの生成、`go.mod`、ライセンスの走査、生成結果の確認を作り、検証用の同期元で、同期を最後まで成功させる。

| 関連 | ID |
| --- | --- |
| 要求 | F-04、F-06、F-08、F-09、F-18、NF-06、NF-09 |
| 仕様 | D-09、D-12〜D-15、D-17、D-38、U-14 |
| テスト | T-06、T-08、T-13、T-15、T-16、T-18〜T-27、T-34、T-39、T-89、T-94 |
| 読む仕様書 | [sync.md](../specs/design/sync.md) の D-12〜D-17、[about.md](../specs/design/about.md) の D-38、[unit-sync.md](../specs/testing/unit-sync.md) |

| 並列に進められる作業 | 変更するファイル |
| --- | --- |
| A: 取り込みの一覧の処理、`settings_gen.go`、`upstream_gen.go`、`manifest.json`（T-13、T-15、T-16、T-18、T-24） | `internal/sync/generate.go`、`internal/sync/manifest.go` |
| B: `go` コマンドの実行と、`go.mod`、`go.sum`（T-19、T-20、T-22、T-23） | `internal/sync/gocmd.go`、`internal/sync/modules.go` |
| C: 生成結果の確認（T-21） | `internal/sync/check.go` |
| D: Go のパッケージのライセンスの走査（T-89、T-94） | `internal/licenses/modules.go` |
| メイン: 全体のつなぎ込みと、成功の表示（T-06、T-08、T-25〜T-27、T-34、T-39） | `internal/sync/sync.go`、`internal/sync/message.go` |

完了の条件: 上の ID が合格する。T-26 は、すべてのテスト関数が合格する。

### 区切り 5: 同期の中断、復旧、案内

中断と失敗の後始末を仕上げ、`mvksync` の単体テストを、コミット済みの生成物を調べるもの（T-40、T-41）を除いてすべて合格させる。

| 関連 | ID |
| --- | --- |
| 要求 | F-09、F-10 |
| 仕様 | D-07、D-09、D-15、D-16、U-14 |
| テスト | T-02、T-28〜T-30、T-33、T-35〜T-38 |
| 読む仕様書 | [sync.md](../specs/design/sync.md) の D-09、D-15、D-16、[tools.md](../specs/ui/tools.md) の U-14 |

| 並列に進められる作業 | 変更するファイル |
| --- | --- |
| A: 子プロセスをまとめて止める処理（T-29、T-30） | `internal/sync/process_windows.go`、`internal/sync/process_unix.go` |
| B: 原因ごとの失敗の案内（T-37、T-38） | `internal/sync/failure.go` |
| メイン: 合図の受け取り、復旧の失敗、同時の実行（T-02、T-28、T-33、T-35、T-36） | `internal/sync/sync.go`、`internal/sync/swap.go`、`cmd/mvksync/main.go` |

完了の条件:

- 上の ID と、`go test ./internal/sync ./internal/licenses ./scripts/version` の T-40、T-41 を除くすべてが合格する。
- ブランチを push し、`main` への下書きのプルリクエストを作っている（Q-131）。番号を「今の状態」に書く。
- GitHub Actions の `unit` ジョブで、区切り 2〜5 のテストが macOS と Linux でも合格する（Linux は `-race` 付き）。ジョブの全体は、後の区切りのテストのために失敗していてよい。
- `CLAUDE.md` の「現状」の項目を、実装した部分に合わせて直している。

注意: Linux と macOS の `lock_unix.go` と `process_unix.go` は、手元では動かせない。push する前に `GOOS=linux go vet ./internal/sync` と `GOOS=darwin go vet ./internal/sync` で、ビルドできることを確かめる。

### 区切り 6: 取り込みの一覧と最初の生成

`v1.2.0` の取り込みの一覧とひな形を作り、本物の同期で `markview/` を生成する。

| 関連 | ID |
| --- | --- |
| 要求 | F-04、F-06、F-11、F-17、F-18、NF-03、NF-07、NF-09、NF-10 |
| 仕様 | D-01、D-02、D-12〜D-14、D-17〜D-19、D-21、D-37、D-38 |
| テスト | T-40、T-41、T-81〜T-83、T-97〜T-99 |
| 読む仕様書 | [sync.md](../specs/design/sync.md) の D-12、D-13、[library.md](../specs/design/library.md) の D-18、D-19、[about.md](../specs/design/about.md)、[frontend.md](../specs/design/frontend.md) の D-28 |

| 並列に進められる作業 | 変更するファイル |
| --- | --- |
| A: 公開する API のひな形（型、`New`、`Render` の基本の流れ、`Assets` など、About API） | `internal/template/` の `markview.go.tmpl`、`settings.go.tmpl`、`about.go.tmpl`、`assets.go.tmpl` |
| B: 画面側のひな形の最小限のもの。差し替える7つのファイルは、写すファイルが読み込む名前をすべて用意する | `internal/template/assets/` |
| C: 補足の一覧（Graphviz、PlantUML のテーマなど） | `internal/licenses/supplements.go` |
| D: macOS のテーマの判定 | `internal/template/internal/upstream/ostheme/mvk_*.go.tmpl` |
| メイン: 取り込みの一覧、ひな形の埋め込み、同期の実行、設定ファイル | `internal/sync/plan.go`、`internal/template/template.go`、`Taskfile.yml`、`README.md`、`CLAUDE.md`、`markview/` ほかの生成物（同期が書く） |

完了の条件:

- `task sync TAG=v1.2.0` が成功し、4つの生成物をコミットしている。続けて `task tidy` を実行している。
- 上の ID が合格する。
- `Taskfile.yml` の `lint:common` で、Go のひな形（`internal/template/` の `*.go.tmpl`）も `gofmt -d` で調べている（D-07）。`gofmt` は、ファイルの名前を指定すれば、拡張子が `.tmpl` でも調べる。
- `README.md` の「生成元の go_MarkView のバージョン」が `v1.2.0` になっている。
- `CLAUDE.md` の「現状」の項目を直している。

注意:

- この時点では、行番号と画像の書き換え（D-23、D-24）を一覧に入れなくてよい。区切り 7 と 8 で加える。
- 補足の一覧に書く内容は、配布元で確かめ、確認した場所を書く。推測で書かない。

### 区切り 7: Go の変換、設定、配信

| 関連 | ID |
| --- | --- |
| 要求 | F-01、F-02、F-05、F-11〜F-13、F-15、F-16、NF-02〜NF-04 |
| 仕様 | D-12、D-19〜D-23、D-26、D-35（目印だけ） |
| テスト | T-42〜T-46、T-50、T-51、T-53、T-56、T-57、T-61、T-78〜T-80 |
| 読む仕様書 | [library.md](../specs/design/library.md) の D-19〜D-23、D-26、[frontend.md](../specs/design/frontend.md) の D-35、[unit-library.md](../specs/testing/unit-library.md) |

| 並列に進められる作業 | 変更するファイル |
| --- | --- |
| A: 行番号とリンク先の目印（T-51、T-56、T-57、T-61） | `internal/template/internal/upstream/renderer/mvk_*.go.tmpl` |
| B: 設定の検証と OS のテーマ（T-42〜T-46） | `internal/template/settings.go.tmpl`、`internal/template/theme.go.tmpl`、`internal/template/internal/upstream/ostheme/mvk_*.go.tmpl` |
| C: 同梱ファイルの配信と CSP（T-78〜T-80） | `internal/template/serve.go.tmpl` |
| メイン: 書き換える箇所の追加、`Render` のつなぎ込み、同期（T-50、T-53） | `internal/sync/plan.go`、`internal/template/markview.go.tmpl`、生成物 |

完了の条件: 上の ID が合格する。T-44 と T-46 は macOS と Linux だけのテストなので、push した後の `unit` ジョブで確かめる。

注意: 行番号（D-23）はここで作るが、テスト（T-58〜T-60）は画像の扱いも含むため、区切り 8 で合格させる。ここでは、T-58 の図と数式の行の例が合うことを見ておく。

T-50 は、読めない画像の通知が1件あることを前提にするので、画像の判定（D-24）ができる区切り 8 で合格させる。ここでは、`ID` の部分の合格と、JSON のキーを見ておく。

### 区切り 8: 画像の判定と配信

| 関連 | ID |
| --- | --- |
| 要求 | F-01、F-02、F-05、F-14、F-16、F-17、NF-01、NF-04、NF-09 |
| 仕様 | D-12、D-19、D-22〜D-25、D-32（コードと文）、U-11 |
| テスト | T-47〜T-50、T-52、T-54、T-55、T-58〜T-60、T-62〜T-77、T-147（取り込み） |
| 読む仕様書 | [library.md](../specs/design/library.md) の D-22〜D-25、[frontend.md](../specs/design/frontend.md) の D-32、[unit-library.md](../specs/testing/unit-library.md) |

先にメインが、3つの作業の間の関数の形（判定の入力と結果）を決める。

| 並列に進められる作業 | 変更するファイル |
| --- | --- |
| A: 場所の確定と判定（T-62〜T-70） | `internal/template/imageplace.go.tmpl` |
| B: 変換した HTML の書き換え、枠、`<picture>`（T-63、T-71〜T-73） | `internal/template/imagehtml.go.tmpl` |
| C: 署名付きの URL と配信（T-74〜T-77） | `internal/template/imageserve.go.tmpl` |
| メイン: `imageurl.go` の書き換え、`Render` のつなぎ込み、同期（T-47〜T-49、T-52、T-54、T-55、T-58〜T-60） | `internal/sync/plan.go`、`internal/template/markview.go.tmpl`、`internal/template/internal/upstream/renderer/mvk_*.go.tmpl`、生成物 |

完了の条件: 上の ID と、`task test:unit` のすべてが合格する。T-147 は、コミットしてから実行する。

注意: シンボリックリンクと管理用の共有フォルダーを使えないと、T-65〜T-69、T-75 の一部がスキップされる。スキップされたら、ユーザに、開発者モードなどの準備を依頼する。

### 区切り 9: 画面側の土台

`show` で iframe を作り、本文、図、数式を表示し、完了を1回通知するところまでを作る。

| 関連 | ID |
| --- | --- |
| 要求 | F-01、F-02、F-07、F-11〜F-13、NF-05、NF-10 |
| 仕様 | D-20、D-26〜D-30、D-33、U-01〜U-08、U-10、U-13 |
| テスト | T-102、T-104、T-107、T-108、T-111、T-112、T-123、T-130、T-141（どれも Chrome） |
| 読む仕様書 | [frontend.md](../specs/design/frontend.md) の D-27〜D-30、D-33、[content.md](../specs/ui/content.md)、[system.md](../specs/testing/system.md)、[system-rendering.md](../specs/testing/system-rendering.md) |

| 並列に進められる作業 | 変更するファイル |
| --- | --- |
| A: `show`、iframe の作成、再利用、入れ替え（T-112、T-123） | `internal/template/assets/markview.js.tmpl` |
| B: 本文の組み込みと後処理、図と数式の描画、完了（T-102、T-104、T-108、T-111、T-130） | `internal/template/assets/frame.js.tmpl` |
| C: iframe の枠と、余白の上書き（T-107、T-141） | `internal/template/assets/frame.html.tmpl`、`internal/template/assets/frame.css.tmpl` |
| D: 差し替えるファイル（ボタンを付けない画像の枠など） | `internal/template/assets/js/` の `state`、`media`、`search`、`linenumbers`、`toolbar`、`api`、`status` |
| メイン: 取り込みの一覧の調整と同期 | `internal/sync/plan.go`、生成物 |

先にメインが、`markview.js` と `frame.js` が呼び合う関数と、`frame.js` と `state.js` が共有する値を決める。

完了の条件:

- 上の ID が合格する。
- 確認用アプリを `task app:v3`、`task app:v2` でビルドでき、`all.md` が表示される（Windows）。
- push した後の `apps` ジョブの結果で、macOS と Linux の Wails v3・v2 の T-102 と T-112 を調べ、iframe の配信と CSP が働くことを確かめ、「未確認のことの結果」に書いている。独自のスキームで `'self'` が働かない場合は、D-26 と D-28 の直し方をユーザに確認する。

### 区切り 10: エラーと完了の通知、打ち切り

| 関連 | ID |
| --- | --- |
| 要求 | F-02、F-05、F-07、F-12、F-13 |
| 仕様 | D-19、D-27、D-28、D-30、D-32〜D-34、U-04、U-10、U-13 |
| テスト | T-109、T-119〜T-122、T-125、T-128、T-129、T-131〜T-133（どれも Chrome） |
| 読む仕様書 | [frontend.md](../specs/design/frontend.md) の D-30、D-32〜D-34、[system-interaction.md](../specs/testing/system-interaction.md) |

| 並列に進められる作業 | 変更するファイル |
| --- | --- |
| A: Mermaid の時間の上限と打ち切り（T-132） | `internal/template/assets/js/mermaidlimit.js.tmpl`、`internal/template/assets/js/state.js.tmpl` |
| B: エラーの検出、通知の列、完了の判定（T-119、T-125、T-128、T-131、T-133） | `internal/template/assets/frame.js.tmpl` |
| C: 利用アプリの関数を呼ぶ部分と、iframe の確認（T-109、T-120〜T-122、T-129） | `internal/template/assets/markview.js.tmpl` |
| メイン: 取り込みの一覧の調整と同期 | `internal/sync/plan.go`、生成物 |

完了の条件: 上の ID が合格する。

注意: 変換時に分かった画像のエラー（`View` の一覧）の通知も、ここで作る。T-120 が使うためである。分割ファイルの読み込みの失敗の見分け方は、区切り 1 の結果に従う。

### 区切り 11: 画像の表示と外部との通信

| 関連 | ID |
| --- | --- |
| 要求 | F-05、F-14、F-16、NF-04 |
| 仕様 | D-24〜D-26、D-29〜D-32、U-05、U-10〜U-12 |
| テスト | T-113〜T-115、T-117、T-118、T-124、T-126、T-127、T-144、T-145（どれも Chrome） |
| 読む仕様書 | [frontend.md](../specs/design/frontend.md) の D-29、D-31、D-32、[content.md](../specs/ui/content.md) の U-10〜U-12、[system-rendering.md](../specs/testing/system-rendering.md)、[system-platform.md](../specs/testing/system-platform.md) |

| 並列に進められる作業 | 変更するファイル |
| --- | --- |
| A: 本文の画像の枠と、読み込みの失敗（T-113〜T-115） | `internal/template/assets/js/media.js.tmpl` |
| B: 図の中の外部の画像と、エラーの内容（T-117、T-118、T-124、T-126、T-127） | `internal/template/assets/frame.js.tmpl` |
| メイン: 安全性の確認、Go の側の直し、同期（T-144、T-145） | `internal/template/` の Go のひな形、`internal/sync/plan.go`、生成物 |

完了の条件: 上の ID が合格する。T-116 はアプリだけのテストなので、区切り 14 で確かめる。

### 区切り 12: リンク、キー、スクロール、表示領域

| 関連 | ID |
| --- | --- |
| 要求 | F-02、F-13、F-15、NF-04、NF-05 |
| 仕様 | D-27〜D-29、D-34〜D-36、U-09 |
| テスト | T-110、T-134〜T-140、T-142、T-143、T-160〜T-162（どれも Chrome） |
| 読む仕様書 | [frontend.md](../specs/design/frontend.md) の D-28、D-29、D-34〜D-36、[content.md](../specs/ui/content.md) の U-09、[system-interaction.md](../specs/testing/system-interaction.md) |

| 並列に進められる作業 | 変更するファイル |
| --- | --- |
| A: リンク、ドロップ、キーの受け取り、スクロールの位置（T-110、T-134〜T-139、T-142、T-143、T-162） | `internal/template/assets/frame.js.tmpl` |
| B: 表示領域の変更、フォーカスと位置の引き継ぎ、画面への影響（T-140、T-160、T-161） | `internal/template/assets/markview.js.tmpl` |
| メイン: 同期 | 生成物 |

完了の条件: 上の ID と、T-106 を除く `task test:browser` のすべてが合格する。

### 区切り 13: 同期元との表示の比較

[比較用の同期元の画面](../specs/testing/system.md#比較用の同期元の画面)と比べ、違いをなくす。

| 関連 | ID |
| --- | --- |
| 要求 | F-01、F-02、F-12、F-14、F-16、NF-01 |
| 仕様 | D-06、D-12、D-22、D-28〜D-30、U-01〜U-12 |
| テスト | T-106（Chrome） |
| 読む仕様書 | [system-rendering.md](../specs/testing/system-rendering.md) の T-106、[frontend.md](../specs/design/frontend.md) の D-28、D-29、[content.md](../specs/ui/content.md) |

先にメインが T-106 を1回実行し、違いを原因ごとに分けてから分担する。

| 並列に進められる作業 | 変更するファイル |
| --- | --- |
| A: 余白と書式の違い | `internal/template/assets/frame.css.tmpl`、`internal/template/assets/frame.html.tmpl` |
| B: 後処理と図の違い | `internal/template/assets/frame.js.tmpl`、`internal/template/assets/js/` |
| C: 変換した HTML の違い | `internal/template/internal/upstream/renderer/mvk_*.go.tmpl` |
| メイン: 取り込みの一覧の調整と同期 | `internal/sync/plan.go`、生成物 |

完了の条件: T-106 と、`task test` のすべてが合格する。push した後の `browser` ジョブが、Windows と Linux で合格する。

注意: 違いをなくすために、テストの側の隠す部品の一覧や、許す差を変えない。一覧の漏れと考えられる場合は、操作部品であることを確かめ、ユーザに確認する。

### 区切り 14: 確認用アプリの受け入れ条件と取り込み

本物の WebView で、受け入れ条件の組と、`go get` した形の組を合格させる。

| 関連 | ID |
| --- | --- |
| 要求 | F-01、F-02、F-05〜F-07、F-11〜F-17、NF-02〜NF-05、NF-09、NF-10 |
| 仕様 | D-02〜D-06、D-21、D-37、U-02、U-15、U-16 |
| テスト | T-103、T-105、T-116、T-146、T-148、T-147（アプリ（取り込み））。アプリでも行う T-102、T-104、T-107、T-108、T-110〜T-115、T-117〜T-122、T-124〜T-128、T-130〜T-132、T-134〜T-136、T-140〜T-145 |
| 読む仕様書 | [development.md](../specs/design/development.md) の D-04〜D-06、[tools.md](../specs/ui/tools.md) の U-15、U-16、[system.md](../specs/testing/system.md) |

| 並列に進められる作業 | 変更するファイル |
| --- | --- |
| A: Wails v3 の実行ファイルのアイコンとプロパティ（区切り 1 の結果に従う） | `scripts/buildapp/main.go`、`scripts/version/main.go` |
| B: 受け入れ条件の組の失敗の原因の調査 | なし（調べて報告する） |
| メイン: 直しと同期 | `internal/template/`、`internal/sync/plan.go`、生成物 |

完了の条件:

- Windows で、`TestApps/<アプリ>/accept`、`TestT105_`、`TestT147_` が、Wails v3 と v2 の両方で合格する。
- Wails v3 の実行ファイルに、アイコンとプロパティが付いている。
- push した後の `apps` ジョブで、macOS と Linux の同じ組の結果を調べ、失敗があれば「注意点」に書いて、区切り 15 に引き継いでいる。

注意: 確認用アプリの画面（`tests/apps/`）は作成済みである（Q-113）。テストの内容（`web/checks/`）と、確かめる条件を変えない。

### 区切り 15: 確認用アプリの E2E と比較

| 関連 | ID |
| --- | --- |
| 要求 | F-01、F-02、F-05、F-07、F-12〜F-17、NF-01〜NF-05 |
| 仕様 | D-06、D-07、D-27〜D-35、D-37、U-01〜U-16 |
| テスト | T-163〜T-169、T-106（アプリ（比較）） |
| 読む仕様書 | [e2e.md](../specs/testing/e2e.md)、[e2e-auto.md](../specs/testing/e2e-auto.md)、[development.md](../specs/design/development.md) の D-06、D-07 |

| 並列に進められる作業 | 変更するファイル |
| --- | --- |
| A: E2E の組の失敗の原因の調査 | なし（調べて報告する） |
| B: macOS と Linux の `apps` ジョブの失敗の原因の調査 | なし（調べて報告する） |
| メイン: 直しと同期 | `internal/template/`、`internal/sync/plan.go`、生成物、必要な場合は `.github/workflows/ci.yml` |

完了の条件:

- 手元で `task test` と `task test:apps` がすべて合格する。
- GitHub Actions の4つのジョブ（`lint`、`unit`、`browser`、`apps`）が、対象のすべての OS で合格する。
- それぞれの組が GitHub Actions でも120秒に収まることを確かめ、「未確認のことの結果」に書いている。収まらない場合は、上限も内容も変えずに、ユーザに確認する。

### 区切り 16: 本物の同期と描画時間

| 関連 | ID |
| --- | --- |
| 要求 | F-03、F-04、F-06、F-08〜F-10、F-17、F-18、NF-01、NF-03、NF-06、NF-08、NF-09 |
| 仕様 | D-06、D-08〜D-18、D-28、D-30、D-34、D-37〜D-39、U-14 |
| テスト | T-149、T-150、T-170、T-171（`task test:sync`）、T-151（`task test:perf`） |
| 読む仕様書 | [system-platform.md](../specs/testing/system-platform.md)、[e2e.md](../specs/testing/e2e.md)、[e2e-auto.md](../specs/testing/e2e-auto.md) |

| 並列に進められる作業 | 変更するファイル |
| --- | --- |
| A: 失敗の原因の調査 | なし（調べて報告する） |
| メイン: 直しと同期 | 原因のある場所、生成物 |

描画時間の測定は、ほかの作業と同時に行わない。測った値に影響するためである。

完了の条件: `task test:sync` と `task test:perf` がすべて合格する。T-151 の測った値を「注意点」に書いている。

注意:

- `task test:perf` の前に、ユーザに、電源につなぐこと、ほかのアプリを閉じること、測っている間は PC を操作しないことを依頼する（Q-134）。
- `task test:sync` はインターネットに接続する。コミットしてから実行する。

### 区切り 17: 仕上げと回帰の確認

| 関連 | ID |
| --- | --- |
| 要求 | すべて（F-01〜F-18、NF-01〜NF-10） |
| 仕様 | すべて（D-01〜D-39、U-01〜U-16） |
| テスト | 自動テストのすべて（T-01〜T-151、T-160〜T-171） |
| 読む仕様書 | [testing/README.md](../specs/testing/README.md)、[traceability.md](../specs/traceability.md) |

| 並列に進められる作業 | 変更するファイル |
| --- | --- |
| A: 仕様と実装の食い違いの確認（Go の部分） | なし（調べて報告する） |
| B: 仕様と実装の食い違いの確認（画面側） | なし（調べて報告する） |
| メイン: 直し、文書の更新、すべてのテスト | `README.md`、`CLAUDE.md`、`docs/specs/`、原因のある場所、生成物 |

完了の条件:

- 最後の変更をコミットした後に、`task lint`、`task test`、`task test:apps`、`task test:sync`、`task test:perf` がすべて合格し、デグレードがない。スキップされたテストがあれば、ID と理由をユーザに報告している。
- GitHub Actions のすべてのジョブが合格する。
- 未実装を示す定義（`errNotImplemented` など）が残っていない。
- `README.md` の機能、開発状況、ビルドとテストの記載が、実際と合っている。インストール方法と使い方の説明は、使用方法ドキュメントの作業で書く（Q-133）。
- `CLAUDE.md` の「現状」の項目を削除している。
- プルリクエストの説明に、変更の内容と、テストが壊すと失敗することを確かめた結果を書いている。下書きの解除とマージは、ユーザが行う。

## 未確認のことの結果

[実装仕様書の「未確認のこと」](../specs/design/README.md#事前に確かめたことと実装の初めに確かめること)の結果を書く。

| 確かめること | 区切り | 結果 |
| --- | --- | --- |
| Wails v3（Windows）での iframe の配信と CSP | 1 | 問題なし。`'self'` がそのまま働き、図と数式を違反0件で描けた。許可のない読み込みは止まった（v2 でも同じ） |
| macOS と Linux での iframe の配信と CSP | 9 | 問題なし。Wails v3・v2 のどちらも `'self'` がそのまま働き、T-102 と T-112 が合格した。許可のない外部の画像は要求が0件、許可すると届いた（実行 53207998463） |
| WebView で、時間の上限を過ぎた Mermaid の図の後に、次の図を描けること | 1（macOS と Linux は 14、15 の T-132） | Windows（v3、v2）は問題なし。10秒で打ち切った後、次の図を約20ミリ秒で描けた。macOS と Linux（v3、v2）も、GitHub Actions の T-132 が合格した（実行 53214978211） |
| 画面が隠れている間も、WaveDrom の `image.decode()` が終わること | 1 | 問題なし。最小化（v3、v2）と非表示（v3）の間も、1枚30ミリ秒以内に終わった |
| Mermaid の分割ファイルの読み込みの失敗を、構文エラーと見分けられること | 1（macOS と Linux は 14、15） | 見分けられる（Chrome、WebView2）。読み込みの失敗は、`render` の例外の `code` が `INTERNAL` で、`cause` が `import()` の `TypeError`。構文エラーは `SYNTAX` など別の `code` になる |
| 確認用アプリのそれぞれの組が、GitHub Actions でも120秒に収まること | 14、15 | |
| Wails v3 の確認用アプリの、アイコンとプロパティの入れ方 | 1（実装は 14） | `go-winres` v0.3.3 を `go run` で呼び、`.syso` を作って `go build` に取り込ませる（D-04、D-05） |

## 決めた内容と理由

実装中に決めたことを、新しいものを下に加える。仕様に関わる決定は [decisions.md](../specs/decisions.md) に記録し、ここには ID だけを書く。

| 日付 | 区切り | 決めた内容 | 理由 |
| --- | --- | --- | --- |
| 2027-01-02 | 全体 | 下書きのプルリクエストは区切り 5 で作る（Q-131）。`task sync TAG=v1.2.0` は Claude Code が実行してよい（Q-132）。`docs/guide/` は含めない（Q-133）。進め方の細かい決まり（Q-134） | decisions.md を参照 |
| 2027-01-02 | 1 | Wails v3 の実行ファイルのアイコンとプロパティは、`go-winres` を `go run <パス>@<版>` で呼んで入れる（D-05） | 外部のツールの呼び方の決まり（D-03）に合い、`wails3` を導入せずに済む。標準ライブラリだけで `.syso` を作る処理を書くより、保守するものが少ない |
| 2027-01-02 | 2 | `internal/licenses/` に、予定のファイルのほか `fonts.go`（フォントの名前の表）と `supplements.go`（補足の一覧 `Supplements()`）を加えた | `bundled.go` が大きくなり、補足は版が変わるたびに見直すため |
| 2027-01-02 | 2 | ライセンス文書の名前は、大文字と小文字を区別せずに探し、拡張子が `.go`、`.js`、`.mjs`、`.css` のものは除く | `License.txt` を見落とさず、`license.go` などのソースを文書とみなさないため |
| 2027-01-02 | 2 | 判定に使う文書のうち1つでも種類を特定できなければ、ほかの文書で特定できていても問題とする。補足の種類は、特定できない場合だけ使う | 見落としより、確認を求めるほうが安全なため |
| 2027-01-02 | 2 | D-38 の `THIRD_PARTY_NOTICES` の節と項目の対応の文を、T-90 の正しい構成に合わせて明確にした | 前の「過不足なく一致」では、`licenses/` の文書を示す部品に節がない構成が誤りとも読めたため。決定の変更ではない |
| 2027-01-02 | 2 | バージョンの決定で Git のコマンドが1つでも失敗したら `dev` とする。Windows のファイルの版は、数が 65535 を超えたら `0.0.0.0` とする | リリースの版と誤って表示しないため。Windows の版の数の上限のため |
| 2027-01-02 | 3 | 予定のファイルのほか、`workspace.go`（作業用フォルダー）、`jstoken.go`（JavaScript の字句の分割）、`generate.go`（一覧から作るファイルを決め、同期元にないものを見つける部分だけ）を加えた | T-11 と T-12 は、写すファイルがない失敗まで進むことを調べるため、この区切りで要る。`jstoken.go` は、区切り 4 の `import` と `export` の確認にも使える |
| 2027-01-02 | 3 | 認めない転送先は、U-14 の表にないので「そのほか」の文で案内し、転送先を元のエラーとして示す | 通信環境の確認を求めても解決しないため |
| 2027-01-02 | 3 | 元に戻すとき、今ある `markview/` は、削除せずに `.mvksync/` の中へ名前の変更で移す | 使われているファイルがあると、途中まで削除した状態になるため。D-15 の「除く」に当たり、決定の変更ではない |
| 2027-01-02 | 3 | 後始末では、`journal.json` が残っていれば必ず元に戻す | 入れ替えの途中でプログラムの異常が起きても、元の内容に戻すため |
| 2027-01-02 | 4 | ファイルの分け方を変えた。`manifest.json` は `generate.go`、成功の表示は `sync.go` に入れ、`settings_gen.go` を作る処理は `settingsgen.go` に分けた。子プロセスをまとめて止める処理は、区切り 5 の `process_*.go` ではなく、`gocmd_windows.go`（ジョブオブジェクト）と `gocmd_unix.go`（プロセスグループ）に作った | 小さい処理を分けず、`go` コマンドの起動と停止を一緒に作るほうが、漏れがないため |
| 2027-01-02 | 4 | タグに当てはまる取り込みの一覧の項目が1つもなければ、生成の失敗にする | 一覧が空の間や、範囲の指定の誤りで、空に近い生成ライブラリに置き換えないため |
| 2027-01-02 | 4 | `settings_gen.go` には、使える値の定数のほか、既定値（`default…`）と、項目ごとの値の一覧 `settingValues` を入れる。`Theme` の空文字（OS の設定に従う）は、選べる値に入れない | D-20 の値の検査と既定値に、区切り 6 と 7 のひな形が使うため |
| 2027-01-02 | 4 | ライセンスの記載の漏れや、文書を読めないエラーは、「ライセンスを確認できないソフトウェアがあります」の案内にし、元のエラーを示す | U-14 の表に専用の行がなく、対処方法も同じため |
| 2027-01-02 | 4 | Mermaid の `import(関数("chunks/….mjs"))` の形も、`lib/mermaid/` からの相対パスとして調べる | `v1.2.0` に多くあり、D-14 の 3 の「Mermaid が相対パスで参照する同梱ファイル」に当たるため |
| 2027-01-02 | 5 | この区切りではコードを変えていない。中断、復旧、案内の処理は区切り 3 と 4 で作り終えていたので、仕様（D-09、D-15、D-16、U-14）との照合と、3つの OS での確認だけを行った | 予定していた `process_*.go` などの処理は、`gocmd_*.go`、`failure.go`、`sync.go` に入っている |
| 2027-01-02 | 6 | 取り込みの一覧では、ファイルを1つずつ書いた項目を、同じファイルを含むフォルダーの項目より優先する。`renderer` などのフォルダーは「写す」、import パスを置き換えるファイルは「書き換える」として1つずつ書く | `manifest.json` の種類を実際の処理に合わせ、T-40 の「当てはまる項目はちょうど1件」を満たすため。区切り 7 と 8 の書き換えも、この形で加える |
| 2027-01-02 | 6 | `Settings` の適用と OS のテーマの判定は、`settings.go.tmpl` に作った（`theme.go.tmpl` は作らない）。`ostheme` を使わないと、`golang.org/x/sys` の記載が T-97 の依存関係と合わないためでもある | 小さい処理なので分けない |
| 2027-01-02 | 6 | `Middleware` は、今は `/__markview/` のすべてに 404 を返す。`View` の `frameURL` は空、画面側の `show` は必ず失敗する。写す `.js` が使う名前だけを用意した | 区切り 7〜9 で作る |
| 2027-01-02 | 6 | iframe の用意ができた印は `window.markviewFrameReady = true` とし、3つの初期化の後に置く | D-28 に名前の定めがなく、初期化に失敗した場合を見分けるため |
| 2027-01-02 | 6 | ルートの `go vet`、`staticcheck`、`govulncheck` は、`./cmd/... ./internal/... ./scripts/... ./markview` だけを調べる | D-07 のとおり、同期元のコード（`markview/internal/upstream/`）を除くため |
| 2027-01-02 | 7 | 生 HTML の中の画像と数式の行は、書き出すとき（`renderHTMLBlock`、`renderRawHTML`）に、tagfilter を当てた後の綴りのタグに付ける。本文に書かれた `data-mvk-line` は、ここで置き換える。改行の数は変えない | tagfilter の前に読むと、`<style>` などの後ろのタグを読み違える。HTML ブロックの中の数式の行は、後で改行を数えて求めるため |
| 2027-01-02 | 7 | HTML ブロックの中の数式の行は、同期元がブロックの前に置く `data-line` の行に、改行の数を足して求める。`<pre lang>` の置き換えで変わる改行の数は、`mvkLines` に控えて補正する。`mvkLines` は `renderer` の `Options` に非公開の項目として加えた | 書き換える箇所を増やさずに、変換1回分の値を渡すため |
| 2027-01-02 | 7 | 脚注のリンクには、リンク先の目印を付けない。同期元と同じく `role` の値（`doc-noteref`、`doc-backlink`）で見分ける | D-35 で「目印のないリンク」としているため |
| 2027-01-02 | 7 | TOML の本文の部分には、同期元の `refKeyKey` ではなく、別の鍵の名前（`mvkBodyKeyKey`）で目印の鍵を渡す | `refKeyKey` を渡すと、裸の URL の扱いが変わるため |
| 2027-01-02 | 7 | 配信は `serve.go.tmpl` にまとめ、`Middleware` もここに置く。URL のハッシュは、同梱ファイルの名前と内容の SHA-256 の先頭32桁とし、初めて使うときに1回だけ計算する。GET と HEAD のほかは 405 を返す | 起動を遅くしない。D-26 に定めのない部分は、HTTP の一般的な動作に合わせる |
| 2027-01-02 | 8 | 判定の関数は `newImageJudge(基準フォルダー, 外の許可).judge(書かれた URL)` とし、変換と配信の両方で使う。3つのファイル（`imageplace`、`imagehtml`、`imageserve`）は結び付きが強いので分担せず、セキュリティの確認だけをサブエージェントに任せた | 変換と配信の判定が食い違わないようにするため |
| 2027-01-02 | 8 | Windows の名前の比較は、`CompareStringOrdinal`（`imagename_windows.go.tmpl`）で行う。`strings.EqualFold` は使わない | `EqualFold` は `s` と `ſ` を同じとみなし、隣の別のフォルダーを「中」と判定したため（T-65 に例を追加） |
| 2027-01-02 | 8 | リンクを調べる途中でファイルがなくなったら、残りの段を調べずにつなぐ。同じ URL の判定は、1回の変換の中で使い回す | 128 KB の長いパス1つで変換が約30秒かかったため（T-68 に例を追加） |
| 2027-01-02 | 8 | 隠れている TOML の中の画像かどうかは、鍵の合う Front Matter の器の中の `front-matter-body` だけで見分け、Go の側で通知の一覧から除く | 本文に同じクラスを書いて、画像の通知を消せたため（T-59 に例を追加） |
| 2027-01-02 | 8 | `<picture>` は、初めの `<img>` までを1つの画像として扱う。`<img>` のない `<picture>` と、`<img>` の後の `<source>` は、`<picture>` の外の `<source>` と同じく、候補を除くだけにし、通知しない | ブラウザが表示に使わないため。閉じ忘れた `<picture>` の後ろの画像を巻き込まないためでもある |
| 2027-01-02 | 8 | 必ず 404 になる候補の URL は `/__markview/image/missing` とする。署名に入れる基準フォルダーはバイト列とする | UTF-8 でないフォルダー名を変えないため |
| 2027-01-02 | 8 | T-58 の4行の数式の本文の `+ y` を `y` に直した（ユーザの承認済み） | `+ y` は箇条書きになり、GitHub の変換でも数式にならないため |
| 2027-01-02 | 8 | T-07 の `lastData` を `atomic.Value` にした（ユーザの承認済み） | Linux の `-race` で、テスト自身の変数の競合が検出され、同時に動くほかのテストも失敗になったため（実行 53198072695） |
| 2027-01-02 | 9 | 用意ができた印は、`markviewFrameReady` の代わりに、関数をまとめた `window.markviewFrame` とする。`leave()`（打ち切り、位置を返す）、`embed(result, {keepScroll, place, notify})`、`focus()` の3つを持つ。通知は `notify("error" か "complete", 中身)` で渡し、`markview.js` が `id` を付けて利用アプリの関数を呼ぶ | 印と関数を1つにし、親の画面から直接呼ぶため（D-28） |
| 2027-01-02 | 9 | エラーの検出、通知の列、完了（D-32、D-33）の基本と、依頼の番号に当たる打ち切り（D-34）を、区切り 10 から前に移して作った。残りは、Mermaid の時間の上限と打ち切り、分割ファイルと PlantUML のテーマの定義の読み込みの失敗の見分け（区切り 10）、図の中の外部の画像（区切り 11） | T-107 と T-108 が、通知の件数、種類、行も調べるため |
| 2027-01-02 | 9 | iframe は、`area` の中に置いた入れ物（`position: relative` の `div`）の中に重ねて置く | `area` の CSS を変えずに、入れ替える2つの iframe を同じ位置に重ねるため |
| 2027-01-02 | 9 | 通知の列は、1つの `setTimeout` の連なりで1件ずつ送る | 通知ごとに `setTimeout` を呼ぶと、ブラウザの待ち時間の下限の違いで順序が入れ替わりうるため |
| 2027-01-02 | 10 | 打ち切りの合図と失敗の種類は、`state.js` の `mermaidRun`（`abort`、`failure`）に置く。合図は `AbortController` で、`leave` で打ち切り、`embed` で新しくする。図ごとに、始めたときの合図を控える | `frame.js` が `mermaidlimit.js` を読み込まずに済む（D-30）。打ち切った後に前の依頼の `render` が始まっても、控えた合図ですぐに失敗にできる（D-34） |
| 2027-01-02 | 10 | 分割ファイルの読み込みの失敗は、例外（`cause` があればそれ）が `TypeError` で、文に `module` と、`import`、`load`、`fetch` のどれかを含むかで見分ける | 例外の文がブラウザごとに違うため。Chrome でだけ確かめた。macOS と Linux は区切り 14、15 |
| 2027-01-02 | 10 | 作業は分担しなかった | 区切り 9 で B と C の大部分ができており、残りは `state.js` を介して依存する小さな変更だったため |
| 2027-01-02 | 9 | 本文の組み込みの全体を、同期元の `withoutTransitions` で囲む（D-29 に追記）。T-123 に「動きを減らす」設定がある場合と、Light に変える場合の例を加えた | 設定がある環境（GitHub Actions の Windows と macOS を含む）で、テーマを変えると前の色が1フレーム残ったため（T-104、T-110、T-123 が失敗した） |
| 2027-01-02 | 9 | `Taskfile.yml` の `lint:apps` は、Linux のタグを `env` ではなく変数で渡す | Task の `env` は呼び出し先のタスクに渡らず、Linux の `apps` のジョブが静的解析で止まっていたため |
| 2027-01-02 | 9 | `frame.html.tmpl`、`frame.css.tmpl`、`plan.go`、ほかの差し替えるファイルは、区切り 6 のもので足りたので変えていない | T-107、T-141 が合格したため |

## 注意点

実装中に分かったことを、新しいものを下に加える。

| 日付 | 区切り | 注意点 |
| --- | --- | --- |
| 2027-01-02 | 全体 | 始める前の状態: `task build` と `task lint:common` は合格する。ルートのモジュールのテストは、どれも未実装のために失敗する。ブラウザのテストは Chrome を起動でき、`T-102` と `T-106` が失敗することを確かめた。`tests/.upstream/v1.2.0/` は取得済みである |
| 2027-01-02 | 全体 | 既にあるファイルは、テスト、確認用アプリ、補助のプログラムと、ビルドのための定義（`internal/sync/`、`internal/licenses/`、`markview/`、`scripts/version`）である。定義にある関数の名前と型は、テストが使うので変えない |
| 2027-01-02 | 6、9 | `v1.2.0` の写すファイルが、差し替えるファイルから読み込む名前: `state.js` は `state`、`diagramLook`、`saveConfig`。`media.js` は `onDiagramSettled`、`onAllDiagramsSettled`、`onImageBroken`、`leaveExpand`。`search.js` は `syncHits`。`linenumbers.js` は `requestLineNumbers`。`toolbar.js` は `setTip`。`status.js` は `notifyError`。`api.js` は `copy.js` が `import * as api` で読み込む |
| 2027-01-02 | 9〜13 | 加える画面側のファイルの名前は、D-12 で決まっている。`frame.js` を別のファイルに分けるには、仕様の変更が必要である。このため、`frame.js` の中の作業は並列に分けられない |
| 2027-01-02 | 10 | Mermaid の読み込みの失敗の見分け方: `INTERNAL` はほかの内部エラーにも使われるので、`cause` が `import()` の失敗かも調べる。例外の文は、Chrome と WebView2 では `Failed to fetch dynamically imported module: <URL>` だが、WebKit では違う文になりうる。配置、HTML のラベル、アイコン、数式の部品は `parse` では読み込まれず、`render` で失敗する。404 で失敗した部品は、次の `render` で読み直される。中身が JavaScript として壊れているファイルでは、`cause` が `SyntaxError` になり、読み直されない |
| 2027-01-02 | 10 | 応答しない画像を待たせるには、図の `<img>` に `width` と `height` を書き、同期元の設定（`mermaidConfig`）で初期化する。既定の設定では画像を読まず、すぐに描き終わる |
| 2027-01-02 | 9〜13 | iframe の中の関数を親から呼んで `top.location` を変えると、親の権限で実行され、`sandbox` で止まらない。`sandbox` の確認は、iframe の中のコードから行う |
| 2027-01-02 | 14 | Wails v2 の `WindowHide` では、`visibilityState` が `visible` のままになる。隠れた画面の確認には、最小化を使う |
| 2027-01-02 | 2 | 検証: `go test -run "TestT(8[4-8]\|9[012356])_" ./internal/licenses` と `go test -run "TestT10[01]_" ./scripts/version` の13件が合格。`task build`、`task lint:common` も合格。`go test ./...` のほかの失敗は、どれも後の区切りのテストである（T-89、T-94 は区切り 4、T-97〜T-99 は区切り 6） |
| 2027-01-02 | 2、4、6 | 使い捨てのテストで `v1.2.0` の実データも確かめた。同梱の部品は、KaTeX fonts を含めて31件、直接書かれた部品は2件、`internal/` が使う Go のパッケージは Windows、macOS、Linux とも、問題なく種類と著作権表示を読めた。同期では `ScanBundled` に `Supplements()` を渡す |
| 2027-01-02 | 2 | Graphviz の補足の著作権表示は、配布元の `main` の `lib/gvc/gvc.c` で確かめた。PlantUML の版が変わると補足は使われず、同期が失敗するので、確認し直して `supplements.go` を更新する |
| 2027-01-02 | 2 | `Copyright foo` のように、年も `(c)` もなく小文字で始まる名前は、文の中の語と区別できないため、著作権表示とみなさない。補足では `Copyright (c) …` と書く |
| 2027-01-02 | 3 | 検証: T-01、T-03〜T-05、T-07、T-09〜T-12、T-14、T-17、T-31、T-32、`TestT26_SwapRetriesWhileFileIsOpen` が合格。区切り 2 のテスト、`task build`、`task lint:common` も合格。`GOOS=linux` と `GOOS=darwin` の `go vet` も合格したが、実行は CI で確かめる（区切り 5）。T-30 と T-38 も、もう合格する（区切り 5 で再確認）。`internal/sync` のほかの失敗は、どれも生成が未実装のためで、区切り 4〜6 で確かめる |
| 2027-01-02 | 3 | `task sync TAG=v1.2.0` は、本物の取得、展開、設定の確認まで通り、`[4/7]` で「未実装」の失敗になる。生成物は変わらず、`.mvksync/` も残らない |
| 2027-01-02 | 3 | `http.Transport` は、要求を取り消しても、接続と TLS の処理を続ける。`github.go` の `dialForRequest` で、要求と一緒に終わらせている（T-07 で見つかった） |
| 2027-01-02 | 3、5 | Windows では、前の同期がフォルダーの削除を試みる間、次の同期が `.mvksync/` の一覧を読めないことがある（T-35 で、ときどき失敗した）。一覧の取得とフォルダーの作成も試し直すようにし、60回の繰り返しで合格した |
| 2027-01-02 | 4 | 設定の使える値と既定値は、`config.read()` が JSON のキーと同期元の書き方のまま返す。図の色の空文字を `none` に、`gitHubView` の真偽を `on` と `off` に変えるのは、`settings_gen.go` を作る側で行う。`Swap` のエラーは分類していないので、つなぐときに、`*failure` でなければ `failWrite` にする。最後に、`sync.go` の先頭の「実装していない」の記載と `errNotImplemented` を消す |
| 2027-01-02 | 4 | 検証（Windows）: 区切り 4 の T-06、T-08、T-13、T-15、T-16、T-18〜T-27、T-34、T-39、T-89、T-94 が合格。区切り 2 と 3 のテスト、`task build`、`task lint:common`、`GOOS=linux` と `GOOS=darwin` の `go vet` も合格。区切り 5 の T-02、T-28〜T-30、T-33、T-35〜T-38 も合格した（区切り 5 で再確認し、macOS と Linux は CI で確かめる）。`internal/sync` の残りの失敗は T-40 と T-41 だけ（区切り 6） |
| 2027-01-02 | 4 | `task sync TAG=v1.2.0` は、取り込みの一覧が空なので、`[4/7]` で「当てはまる項目がない」失敗になる（区切り 6 で一覧を作る）。生成物は変わらず、`.mvksync/` も残らない |
| 2027-01-02 | 4 | `v1.2.0` の実データを使い捨てのテストで確かめた。JavaScript 104件、Mermaid の分割ファイル 191件、CSS を問題なく読め、参照先がないのは、取り込まない `api.js` と `dnd.js` の `wailsjs/` だけだった。`settings_gen.go` も正しく作れた |
| 2027-01-02 | 4 | `internal/sync` のテストは `go` コマンドを多く並列に動かす。全部を5つ以上に分けて同時に実行すると負荷で何倍も遅くなるので、2つ程度に分ける（それぞれ2分前後） |
| 2027-01-02 | 5 | 検証（Windows）: T-01〜T-39、`go test ./internal/licenses ./scripts/version`、`task build`、`task lint:common` が合格。`internal/sync` の失敗は T-40 と T-41 だけ（区切り 6） |
| 2027-01-02 | 5 | 検証（GitHub Actions、`e857146`、[実行 53194494045](https://github.com/kznagamori/MarkViewKit/actions/runs/53194494045)）: `lint` が合格。`unit` は Windows、macOS、Linux（`-race` 付き）のどれでも、失敗は T-40、T-41（区切り 6）と `internal/markviewtest`（区切り 6〜8、T-147 は 14）だけで、区切り 2〜5 のテストはすべて合格した。環境の不足は GitHub Actions では失敗になるので、スキップはない。`browser` と `apps` の失敗は、区切り 9 からの対象である |
| 2027-01-02 | 5 | `gh api …/actions/jobs/<ID>/logs` でログを取るには `--allow-escape-sequences` が要る。`unit` のジョブは6分前後で終わる |
| 2027-01-02 | 6 | 検証（Windows）: `task sync TAG=v1.2.0` が34秒で成功（第三者のソフトウェア 46件、生成したファイル 416個）。2回の結果は同じで、`.mvksync/` は残らない。T-40、T-41、T-81〜T-83、T-97〜T-99 と、T-01〜T-39、`./internal/licenses`、`./scripts/version`、`task build`、`task lint`（確認用アプリを含む）が合格。`task tidy` も実行した |
| 2027-01-02 | 6 | `internal/markviewtest` の残りの失敗は、T-50、T-61、T-78〜T-80（区切り 7）、T-47〜T-49、T-52、T-54、T-55、T-58〜T-60、T-62〜T-67、T-69〜T-77（区切り 8）、T-147（区切り 8、14）である。T-42、T-43、T-45、T-51、T-53、T-56、T-57 は、もう合格する |
| 2027-01-02 | 6 | 手元では `TestT68_LinkToShareIsRefused` が、環境の不足でスキップされる。区切り 8 までに準備が要る（区切り 8 の注意） |
| 2027-01-02 | 6 | 一覧のフォルダーの項目は `/*` か `/**` で書く。`/*.go` も生成はできるが、T-40 が当てはまる項目と認めない |
| 2027-01-02 | 6 | 同期元の新しい版で、import パスを置き換えるファイルが増えると、同期は成功しても T-40 が失敗する。`DefaultPlan` の「書き換える」の一覧に加える |
| 2027-01-02 | 6 | 表の見出しの余白の上書き（D-28、Q-117）は、同期元の規則が並べ替えボタンのある見出しだけに効くので、今の表示は変えない。区切り 13 の比較で確かめる |
| 2027-01-02 | 6 | `media.js` の `onImageBroken` は、外した画像の中にフォーカスがあった場合の `#viewer` への移動を、まだ行わない。区切り 11 で、要るかを確かめる |
| 2027-01-02 | 7 | 検証（Windows）: T-42、T-43、T-45、T-51、T-53、T-56、T-57、T-61、T-78〜T-80 と、T-01〜T-41、T-60、T-81〜T-83、T-97〜T-99、`./internal/licenses`、`./scripts/version`、`task build`、`task lint` が合格。T-61 と T-78〜T-80 は、実装前に失敗していた |
| 2027-01-02 | 7 | 手元の370個の Markdown（同期元、検証用の文書、仕様書）で、変更前（同期元の描画処理のまま）と出力を比べ、`data-mvk-line` と `data-link` のほかは1バイトも変わらないことを確かめた。区切り 8 の変更の後も、画像のほかが変わらないことを同じ方法で確かめるとよい |
| 2027-01-02 | 7 | T-58 と T-59 の、図と数式の行の例は、どれも合う。残りの失敗は、画像の通知と `<picture>` の行だけである。`<picture>` には目印を付けてあるので、区切り 8 で、中の `<img>` の行を `<picture>` の行に直す |
| 2027-01-02 | 7 | `internal/markviewtest` の残りの失敗は、T-47〜T-50、T-52、T-54、T-55、T-58、T-59、T-62〜T-67、T-69〜T-77（すべて区切り 8）である。T-147 は、コミットした `markview/` があるので、取り込みの部分が合格するようになった。区切り 8 の後にも確かめる |
| 2027-01-02 | 7 | 区切り 6 の CI（`6578c8c`、実行 53196486129）: `lint` と、3つの OS の `internal/sync`、`internal/licenses`、`scripts/version` が合格。`internal/markviewtest` の失敗は区切り 7、8 の対象だけで、macOS と Linux の T-44、T-46 は失敗していない |
| 2027-01-02 | 7 | CI の Windows では `TestT68_LinkToShareIsRefused` が実行される（スキップされない）。手元で準備できない場合は、区切り 8 の結果を CI で確かめられる |
| 2027-01-02 | 8 | 検証（Windows）: `internal/markviewtest` の全件（T-42〜T-83、T-97〜T-99 など）、`internal/sync` の全件、`internal/licenses`、`scripts/version`、`task build`、`task lint` が合格。T-07 と T-48 は手元の `-race` でも合格。対象のテストは、実装前に失敗していた。加えた3つの例も、直す前に失敗することを確かめた |
| 2027-01-02 | 8 | 384個の Markdown で変更前と出力を比べ、画像に関わるタグのほかは、鍵を除いて一致した |
| 2027-01-02 | 8 | この PC では、シンボリックリンクを作れず、T-65、T-68、T-69、T-70、T-75 の 12 件がスキップされる。ユーザの判断で、開発者モードは有効にせず、GitHub Actions の Windows で確かめる |
| 2027-01-02 | 8 | 閉じ忘れた引用符で、画像の記法が `title` 属性に取り込まれると、`/__local/…` がただの文字として残る。読み込みは起きず、絶対パスも含まない。同期元も同じ形になるので、そのままにした |
| 2027-01-02 | 8 | 大文字と小文字を区別する設定にした Windows のフォルダー（`fsutil`）では、名前の大文字と小文字だけが違う隣のフォルダーも「中」になる。D-24 のとおりの動作である |
| 2027-01-02 | 8 | 区切り 7 の CI（`3939975`、実行 53198072695）: 区切り 7 の対象（T-44、T-46 を含む）は3つの OS で合格。Linux の `internal/sync` は T-07 の競合で失敗した（上のとおり直した）。区切り 7 の記録の「T-58 の数式の例はどれも合う」は誤りで、4行の数式だけは合っていなかった |
| 2027-01-02 | 8 | 検証（GitHub Actions、実行 53201016104）: `lint` と、3つの OS の `unit`（Linux は `-race` 付き）がすべて合格。環境の不足は失敗になるので、この PC でスキップした 12 件も Windows で合格している。コミットの後に、T-40、T-41、T-147 を手元でも確かめた。`browser` と `apps` は、区切り 9 からの対象である |
| 2027-01-02 | 9 | 検証（Windows）: 実装前に、対象の9件が「show はまだ実装されていません」で失敗することを確かめた。実装後は T-102、T-104、T-107、T-108、T-111、T-112、T-123、T-130、T-141 がすべて合格（Chrome）。`internal/markviewtest`、`internal/sync`、`internal/licenses`、`scripts/version`、`task build`、`task lint` も合格。確認用アプリは v3、v2 ともビルドでき、T-102、T-104、T-107、T-108、T-111、T-112（`all.md`）、T-130 が合格した |
| 2027-01-02 | 10〜13 | ブラウザの残りの失敗: T-115、T-117、T-127（区切り 11）、T-134〜T-139、T-142、T-161、T-162（区切り 12）。これらに挙げていない ID は、T-113（シンボリックリンクを作れず手元ではスキップ）と T-106 を除いて合格した |
| 2027-01-02 | 9 | 検証（GitHub Actions、`78554e2`、[実行 53207998463](https://github.com/kznagamori/MarkViewKit/actions/runs/53207998463)）: `lint` と、3つの OS の `unit` が合格。`browser`（Windows、Linux）の区切り 9 の9件がすべて合格。`apps` は、3つの OS の v3・v2 のどれも、T-102、T-104、T-107、T-108、T-110〜T-112、T-130 が合格した。ジョブの残りの失敗は、後の区切りの ID と、120秒の上限で実行されなかったもの（T-141 を含む。区切り 14）である |
| 2027-01-02 | 9 | 検証（GitHub Actions、`ce676c8`、[実行 53210370559](https://github.com/kznagamori/MarkViewKit/actions/runs/53210370559)）: `lint` と、3つの OS の `unit` が合格。区切り 9 の ID に失敗はない。テストの補助の修正で、T-129 と、T-120 の「待たずに続けて3回呼ぶ」も Windows と Linux の Chrome で合格した |
| 2027-01-02 | 14、15 | GitHub Actions の確認用アプリで、後の区切りで調べること: T-131 は Chrome では合格するが、アプリでは3つの OS とも失敗する（手元の Windows でも同じ）。T-106 は、Windows のアプリの `gfm.md` で、リストの中のコードブロックの改行と空白の要素の構成が同期元と違う（18件） |
| 2027-01-02 | 13 | T-106 は、全体を1回通して合格することもあるが、安定しない（全体の実行4回のうち2回が合格）。`external.md` と `images.md` の失敗は、どれも同期元の画面の側だけで外部の画像が読めず、枠になったためである。`frontmatter-alias.md` も1回失敗したが、詳細を取れていない（その後の8回ほどでは再現しない）。区切り 13 で原因を調べる。GitHub Actions の Windows では「対照」（色だけの違いを見つける）も失敗した。「動きを減らす」設定で色の変化が遅れるためと見られる（未確認） |
| 2027-01-02 | 10 | T-120 の「待たずに続けて3回呼ぶ」と T-129 は、テストの補助の誤りで失敗していた。`runner.js` の `Run.start` が呼び出しごとに `import()` を待ち、初めての読み込みでは逆の順に終わるためである。ユーザの承認を得て、待ちを1つの Promise にまとめ（`loadMarkview`）、どちらも合格した。期待する値と条件は変えていない。T-140 が「最初の `show` まで読み込まない」ことを使うので、先読みにはしない |
| 2027-01-02 | 10 | 検証（手元の Windows、`82b0dea`）: T-109、T-119〜T-122、T-125、T-128、T-129、T-131〜T-133（Chrome）がすべて合格。T-120、T-128、T-132 は、実装前に失敗していた（実行 53210370559）。`task build`、`task lint`、`internal/markviewtest`、`internal/sync`、`internal/licenses`、`scripts/version` と、コミット後の T-40、T-41、T-147 も合格。ほかのブラウザのテストの失敗は T-115、T-117、T-127（区切り 11）だけで、T-107 と T-144 は下の `ERR_SSL_PROTOCOL_ERROR` で一度失敗し、やり直して合格した。この回では、T-106 と、区切り 12 の T-134〜T-139、T-142、T-161、T-162 は実行していない |
| 2027-01-02 | 10 | 検証（GitHub Actions、`8436b87`、[実行 53214978211](https://github.com/kznagamori/MarkViewKit/actions/runs/53214978211)）: `lint` と、3つの OS の `unit` が合格。`browser`（Windows、Linux）で区切り 10 の11件に失敗はない。`apps` は、3つの OS の v3・v2 のどれも T-119〜T-122、T-125、T-132 が合格した。T-128 は、120秒の上限で実行されなかった Linux の v3 を除いて合格した。T-131 は、手元と同じ2つの理由で3つの OS とも失敗した（区切り 14、15） |
| 2027-01-02 | 10 | T-132 の図は `parse` を通らない（色なしの Default のため）。Mono と、色を付けた Default でも10秒で `timeout` になり、画面に余分な要素が残らないことを、一時的な確認で確かめた（確認のコードは戻した） |
| 2027-01-02 | 14、15 | 手元の Windows の確認用アプリ（v3、v2）で、T-120、T-128、T-132 も合格した。T-131 が失敗する理由は2つある。(1) `t.extRequests()` に、前の確認（T-117 など）の要求が残っている（テストの補助の問題と見られる）。(2) 通信を切っても、30秒以内に画像が枠にならない（原因は未確認）。テストを変える場合は、先にユーザに確認する |
| 2027-01-02 | 10〜13 | 手元の Windows のブラウザのテストで、ときどき `net::ERR_SSL_PROTOCOL_ERROR` でページを開けずに失敗する（T-112、T-114、T-123、T-133、T-144 で1回ずつ、T-107 で2回。やり直すと合格）。T-106 で外部の画像がときどき読めないことと、同じ原因の可能性がある（未確認）。区切り 13 までに調べる |
| 2027-01-02 | 14 | 確認用アプリの受け入れ条件の組は、後の区切りのテストが待ち時間を使うため、今は120秒の上限で途中で終わる。終わらなかった T-141 などは、区切り 14 で確かめる |

## 実装が終わった後に行うこと

この計画には含めない。終わったら、ユーザに伝える。

1. 使用方法ドキュメント（`docs/guide/`）の作成（Q-133）。次の5つの注意を必ず書く。T-173 で確かめる。
   - 表示領域に高さを指定する（U-01）。
   - 表示領域は、画面に表示した状態で `show` に渡す（D-27）。
   - 続けて `Render` を呼ぶ場合は、最後に依頼した結果だけを `show` に渡す（D-27）。
   - 表示領域を取り除いて戻した場合や、別の場所に移した場合は、`show` を呼び直す（D-34）。
   - 本文から伝わるキーのイベントは、`isTrusted` が `false` になる（D-36）。
2. 手動テスト（T-152〜T-159、T-172〜T-174）。記録用のエクセルファイルは `go -C tests run ./manualsheet` と `-kind e2e` で作る。
3. リリース。マージとタグの付与はユーザが行う。
