# 実装仕様書: 開発環境と構成

[実装仕様書の目次](README.md)

## D-01 技術スタック

| 用途 | 使うもの | 根拠 |
| --- | --- | --- |
| 生成ライブラリ、生成システム | Go。バージョンは同期元の `go.mod` に合わせる（`v1.2.0` では `go 1.26.0`、`toolchain go1.26.12`） | Q-07 |
| 生成ライブラリの Go のパッケージ | 同期元と同じもの、同じバージョン（D-13） | Q-53 |
| 生成システムのパッケージ | Go の標準ライブラリだけ | Q-73 |
| 画面側 | ブラウザの標準の JavaScript（ES モジュール）と CSS。変換やまとめの処理（バンドラー）は使わない。同期元も使っていない | Q-61 |
| 図と数式 | 同期元が同梱する Mermaid、PlantUML、WaveDrom、KaTeX | Q-61 |
| 作業用のコマンド | Task（`Taskfile.yml`）。開発環境には 3.54.0 が導入済み | Q-64 |
| 自動テスト | `go test`、chromedp、Wails v3・v2 の確認用アプリ | Q-63 |
| 補助のプログラム（`scripts/`） | Go の標準ライブラリだけ | Q-62 |

## D-02 ディレクトリ構成とモジュール

```
MarkViewKit/
├─ go.mod, go.sum              ルートのモジュール（同期で更新する）
├─ Taskfile.yml                作業用のコマンド
├─ THIRD-PARTY-LICENSES.txt    同期で作成する
├─ assets/                     アプリのアイコン
├─ cmd/mvksync/                生成システムの入口
├─ internal/
│  ├─ sync/                    同期の処理（取得、確認、生成、入れ替え）
│  ├─ licenses/                ライセンスの走査と、補う文書
│  ├─ markviewtest/            生成ライブラリの単体テスト
│  └─ template/                生成ライブラリに入れる MarkViewKit のファイル（*.tmpl）
├─ markview/                   生成ライブラリ（生成物。手で編集しない）
├─ scripts/                    補助のプログラム（checkclaudemd、version など）
└─ tests/                      別のモジュール。ブラウザを使うテスト
   ├─ testdata/                検証用の文書とソース
   ├─ .upstream/               比較に使う同期元のソース（Git の管理対象外）
   ├─ results/                 出力先（Git の管理対象外）
   └─ apps/
      ├─ wailsv3/              別のモジュール。Wails v3 の確認用アプリ
      └─ wailsv2/              別のモジュール。Wails v2 の確認用アプリ
```

- モジュールは4つとする（Q-62）。

| モジュール | 場所 | 依存してよいもの |
| --- | --- | --- |
| `github.com/kznagamori/MarkViewKit` | ルート | 生成ライブラリが使うパッケージだけ |
| `…/MarkViewKit/tests` | `tests/` | ルート、chromedp、手動テスト用エクセルファイルの作成に使うパッケージ |
| `…/MarkViewKit/tests/apps/wailsv3` | `tests/apps/wailsv3/` | ルート、Wails v3 |
| `…/MarkViewKit/tests/apps/wailsv2` | `tests/apps/wailsv2/` | ルート、Wails v2 |

- ルート以外のモジュールは、`replace` でルートのフォルダーを参照する。利用アプリが `go get` しても、`tests/` 以下のモジュールは取り込まれない。
- import パス `github.com/kznagamori/MarkViewKit/markview` は、ルートのモジュールの中のパッケージとして提供する。このため、タグは `vX.Y.Z` のままで `go get` できる（Q-03）。
- `internal/template/` のファイルは、ルートのモジュールのビルドに含まれないように、拡張子の末尾を `.tmpl` とする。
- 生成ライブラリの単体テストは `internal/markviewtest/` に置き、公開の API で確かめる。`markview/` は同期のたびにすべて入れ替わるため、テストを置けない。
- `.gitignore` に `/.mvksync/`、`/.task/`、`/tests/results/`、`/tests/.upstream/`、確認用アプリのビルドの出力を加える。
- `.gitattributes` は、`* text=auto eol=lf` を基本とし、`markview/**` は `-text`（改行を変換しない）、画像は `binary` とする。改行の種類を確かめる検証用の文書も `-text` とする。Windows で取得しても、生成の元になるひな形、ライセンスの文書、Go のコードの改行が変わらないようにするためである。
- ルートのパッケージのバージョンが変わったら、ほかの3つのモジュールで `go mod tidy` を行う（`task tidy`）。行わないと、`replace` で参照するモジュールをビルドできない。

**根拠**: Q-02、Q-03、Q-62

## D-03 ビルドと作業用のコマンド

`Taskfile.yml` に次のタスクを用意する。中身は `go` と `gofmt` のコマンドだけとし、Task のないところでも同じコマンドを直接実行できるようにする。補助のプログラムは `go run scripts/…`、外部のツール（`staticcheck`、`govulncheck`、Wails v2 の CLI）は `go run <パス>@<版>` の形で呼ぶ。`staticcheck` と `govulncheck` の版は `Taskfile.yml` の変数に1か所だけ書き、Wails v2 の CLI の版は確認用アプリの `go.mod` から `go list -m` で読む。ルートの `go.mod` には、ツールを書かない。

| タスク | 内容 |
| --- | --- |
| `task sync TAG=v1.2.0` | `mvksync` をバージョン付きで実行する。`TAG` を省くと、空の値を `-tag ""` として渡し、`mvksync` が未指定のエラーを表示する |
| `task build` | ルートのモジュールをビルドする |
| `task test` | `test:unit`、`test:browser` を順に実行する |
| `task test:unit` | ルートのモジュールの `go test ./...`（取り込みのテストを含む） |
| `task test:browser` | `tests/` の `go test ./...`（chromedp） |
| `task test:apps` | 確認用アプリをビルドし、自動確認モードで、受け入れ条件の組と、Windows では比較の組を実行する |
| `task test:perf` | 確認用アプリをビルドし、描画時間の組を実行する。開発者の Windows 11 で、リリースの前に実行する |
| `task test:sync` | GitHub から本物の版を取得し、リポジトリの写しで同期して確かめる。開発者の Windows で、同期の後とリリースの前に実行する（Q-99）。`task test` には含めない |
| `task upstream` | 比較に使う同期元のソースを GitHub から取得し、ハッシュを確かめて `tests/.upstream/` に置く。`test:browser`、`test:apps`、`test:sync` の前に実行する（Q-98） |
| `task app:v3`、`task app:v2` | 確認用アプリをビルドする |
| `task lint` | 整形と静的解析（D-07） |
| `task tidy` | ルート以外の3つのモジュールで `go mod tidy` を行う。同期の後に実行する |
| `task apps:update` | 確認用アプリの Wails を最新版に上げる。リリースの前の確認で実行する（Q-33） |
| `task version` | 埋め込むバージョンを表示する |

- 生成ライブラリは Go のパッケージなので、配布用のビルドは行わない。利用アプリが `go get` してビルドする。

**根拠**: Q-33、Q-64

## D-04 バージョンの生成と埋め込み

対象は `mvksync` と確認用アプリとする。About API のバージョンは、Go が利用アプリに記録した値を使う（D-37）。

- `scripts/version` が Git の情報からバージョンを決めて表示する。`Taskfile.yml` がその値を、ビルド時に `-ldflags "-X main.version=<値>"` で埋め込む。手で書き換える場所は作らない。

| ビルドするコミット | バージョン |
| --- | --- |
| `vX.Y.Z` か `vX.Y.Z-rc.N` のタグがあり、未コミットの変更がない | タグと同じ（例: `v1.0.0`、`v1.0.0-rc.1`） |
| 上の形式のタグがない | `dev-<コミットの短いハッシュ>`（例: `dev-272112c`） |
| 未コミットの変更がある（タグの有無を問わない。`git status --porcelain` に何か表示される場合とし、新しいファイルも含む） | `dev-<コミットの短いハッシュ>-dirty` |
| Git の情報がない、または埋め込まずにビルドした | `dev` |

- 1つのコミットに複数のタグがある場合は、SemVer で最も新しいものを使う。
- 確認用アプリの、Windows のファイルのプロパティには、数字だけの値を入れる（`v1.0.0` と `v1.0.0-rc.1` は `1.0.0.0`、開発版は `0.0.0.0`）。製品バージョンの文字列には、上の表の値を入れる。Wails v2 では、ビルドの前に補助のプログラムが、この値を入れた `build/windows/info.json` を作る。作ったファイルは Git の管理対象外とする。Wails v3 での入れ方は、実装の初めに確かめて決める（[未確認のこと](README.md#事前に確かめたことと実装の初めに確かめること)）。
- バージョンは生成ライブラリのファイルには書かない。同じタグの同期で、同じ内容を出力するためである（D-17）。

**根拠**: Q-66、Q-76

## D-05 アプリのアイコン

- 確認用アプリに、`assets/` の次のファイルを使う（Q-65）。

| ファイル | 使うところ |
| --- | --- |
| `assets/icon.ico`（16〜256 px の8サイズ） | Windows の実行ファイルとウィンドウ |
| `assets/icon.icns` | macOS のアプリ。Wails v2 の CLI は PNG からアイコンを作るため、ビルドの後に、アプリの中のアイコンをこのファイルに置き換える |
| `assets/icon.png`（1024 × 1024 px） | Linux のウィンドウ、About の表示 |

- `assets/` を唯一の元とし、確認用アプリのビルドの前に、補助のプログラム（`scripts/copyicons`）が必要な場所へ写す。写したファイルは Git の管理対象外とする。
- `mvksync` はコマンドとして実行するため、アイコンを付けない。生成ライブラリにもアイコンを含めない。

確認用アプリのビルドは次のとおりとする。

| 対象 | 方法 |
| --- | --- |
| Wails v2 | 確認用アプリの `go.mod` と同じ版の Wails の CLI を `go run` で呼ぶ。`go build` だけでは、必要なビルドタグ、アイコン、プロパティが付かないためである |
| Wails v2（Linux） | `libgtk-3-dev` と `libwebkit2gtk-4.1-dev` を入れ、ビルドタグ `webkit2_41` を付ける |
| Wails v3 | 実装の初めに確かめて決める（[未確認のこと](README.md#事前に確かめたことと実装の初めに確かめること)） |

**根拠**: Q-65

## D-06 自動テストのツールと構成

テストの項目と合否の条件は、[テスト仕様書](../testing/README.md)で定める。ここでは、ツールと役割だけを定める（Q-63）。

| 種類 | ツール | 確認すること | 実行する OS |
| --- | --- | --- | --- |
| 単体テスト | `go test` | 同期、生成ライブラリ（変換、画像の判定と配信、About API）、ライセンス、バージョン | Windows、macOS、Linux |
| ブラウザのテスト | `go test` と chromedp（Chrome） | 図、数式、通知、リンク、CSP、通信の記録、1つの `Kit` を使う2つの画面が互いに影響しないこと（F-02 の受け入れ条件 5）、同期元との表示の比較 | Windows、Linux |
| 取り込みのテスト | `go test` | コミット済みの内容から、正式版とプレリリースのタグを付けた仮のモジュールを手元の Git で作り、新しいプロジェクトから `replace` を使わずに `go get` する。ビルドできること、`Assets` のファイルが `manifest.json` とすべて合うこと、`Version` がタグと合うことを確かめる | Windows、macOS、Linux |
| 確認用アプリの自動確認 | Wails v3・v2 の確認用アプリ | 実際の WebView での描画、通知、外部との接続の遮断、About API | Windows、macOS、Linux |

- 取り込みのテストが必要なのは、`replace` で参照するほかのテストでは、`go get` で届かないファイルを見つけられないためである（D-18）。`GOMODCACHE` はテスト用の一時フォルダーにし、仮のモジュールはチェックサムデータベースに問い合わせない設定（`GONOSUMDB` など）にする。開発者のキャッシュに、仮の版を残さないためである。
- 同期元との比較では、同じ Chrome で、同期元の画面と生成ライブラリの画面に同じ文書を表示し、操作部品と、そのための余白（D-28）を除いて要素の構成、位置、色を比べる。同期元のソースの入手と動かし方は、[テスト仕様書](../testing/system.md#比較用の同期元の画面)で定める。Windows では、確認用アプリの WebView の中でも、同じ方法で比べる（Q-100）。取得したソースを実行しない決まり（D-09）は、`mvksync` だけに適用する。
- 確認用アプリは、`-selftest <結果のファイル>` と `-group <組>` を付けて起動すると、決まった文書を順に描画し、結果を JSON で書いて終了する。組は、受け入れ条件（`accept`）、同期元との比較（`compare`）、描画時間（`perf`）の3つとする（Q-100）。結果には、OS の名前と版、Wails の版、WebView の版、MarkViewKit のコミットも書く。終了コードは、合格なら 0、不合格なら 1 とする。時間の上限は、組ごとに120秒とする。
- `tests/` のプログラムが2つの確認用アプリを起動し、検証用のサーバーと、比較用の同期元の画面を用意して、その URL を `-server` と `-upstream` で渡す。アプリは、比較用の画面を自分の配信に中継し、同じオリジンで表示する。
- 描画時間（NF-08）は、開発者の Windows 11 の Wails v3・v2 の確認用アプリで、次の区間を測る。GitHub Actions では測らない。アプリを起動して最初の1回は記録だけにし、続けて測った5回の中央値を結果に書いて、目標と比べる（Q-85）。

| 目標 | 測る区間 |
| --- | --- |
| HTML への変換 | `Render` の開始から終了まで |
| 描画依頼から描画完了まで、大規模文書の表示 | 画面側が `Render` を求めてから `onComplete` まで |
| Mermaid 図、PlantUML 図の描画 | 本文の組み込み（`show` の完了）から、対象の最後の図が表示されるまで。PlantUML は、その図だけの文書で、描画部品を読み込んだ後に測る |

- 外部の画像や、応答しないサーバーの確認には、テストの中で起動するローカルの HTTP サーバーを使い、インターネットには接続しない。
- 「描画を保留する」条件（F-05、F-07、F-13）は、テスト側の配信で、図や数式の描画部品の応答を遅らせて作る。生成ライブラリにテスト専用の処理を入れない。

- テストに使う同期元の版は `v1.2.0` 以上だけとする。同期の単体テストでは、本物のソースの代わりに、検証用の小さなソースを使う（Q-89）。本物の版の同期は、`task test:sync` で確かめる（Q-99）。

**根拠**: Q-31、Q-32、Q-33、Q-63、Q-85、Q-88、Q-89、Q-93、Q-95〜Q-100

## D-07 整形、静的解析、GitHub Actions

| ツール | 扱い |
| --- | --- |
| `gofmt`、`go vet`、`staticcheck` | 合否の条件にする。`markview/internal/upstream/` は同期元のコードなので、どれも対象から除く（D-14）。そこに加える `mvk_*.go` は、元のひな形を `gofmt` で確かめる。`gofmt -l` は整形が必要でも終了コードが 0 なので、`gofmt -d` の終了コードで判定する |
| `govulncheck` | 結果を記録するだけにする。生成ライブラリのパッケージは同期以外で変えないため（Q-53） |
| `go run scripts/checkclaudemd/main.go` | 合否の条件にする |

4つのモジュール（D-02）のそれぞれで実行する。確認用アプリは、確認用アプリのビルドに必要なものがある `apps` のジョブで調べる。

GitHub Actions は、プルリクエストと `main` への push で次を行う。権限は `contents: read` だけとする。

| ジョブ | 内容 |
| --- | --- |
| `lint` | 上の表の確認（Linux） |
| `unit` | 3つの OS での単体テストと、取り込みのテスト。Linux では、単体テストに `-race` も付ける |
| `browser` | Windows と Linux でのブラウザのテスト。先に `task upstream` を実行する |
| `apps` | 3つの OS での確認用アプリの自動確認（受け入れ条件の組。Windows では比較の組も行い、先に `task upstream` を実行する）。Linux では仮想の画面（Xvfb）を使う |

- 同期は GitHub Actions では行わない（F-08、Q-99）。比較に使うソースの取得（`task upstream`）は、生成ライブラリを変えないので、同期に当たらない。コミット済みの生成ライブラリを確認する。
- コミット済みの `THIRD-PARTY-LICENSES.txt` と、実際の依存関係が合っているかを単体テストで確かめる（D-38）。

**根拠**: Q-05、Q-46、Q-53、Q-75、Q-98、Q-99
