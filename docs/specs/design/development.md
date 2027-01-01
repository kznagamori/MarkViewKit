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
│  └─ template/                生成ライブラリに入れる MarkViewKit のファイル（*.tmpl）
├─ markview/                   生成ライブラリ（生成物。手で編集しない）
├─ scripts/                    補助のプログラム（checkclaudemd、version など）
└─ tests/                      別のモジュール。ブラウザを使うテスト
   ├─ testdata/                検証用の文書とソース
   ├─ results/                 出力先（Git の管理対象外）
   └─ apps/
      ├─ wailsv3/              別のモジュール。Wails v3 の確認用アプリ
      └─ wailsv2/              別のモジュール。Wails v2 の確認用アプリ
```

- モジュールは4つとする（Q-62）。

| モジュール | 場所 | 依存してよいもの |
| --- | --- | --- |
| `github.com/kznagamori/MarkViewKit` | ルート | 生成ライブラリが使うパッケージだけ |
| `…/MarkViewKit/tests` | `tests/` | ルート、chromedp |
| `…/MarkViewKit/tests/apps/wailsv3` | `tests/apps/wailsv3/` | ルート、Wails v3 |
| `…/MarkViewKit/tests/apps/wailsv2` | `tests/apps/wailsv2/` | ルート、Wails v2 |

- ルート以外のモジュールは、`replace` でルートのフォルダーを参照する。利用アプリが `go get` しても、`tests/` 以下のモジュールは取り込まれない。
- import パス `github.com/kznagamori/MarkViewKit/markview` は、ルートのモジュールの中のパッケージとして提供する。このため、タグは `vX.Y.Z` のままで `go get` できる（Q-03）。
- `internal/template/` のファイルは、ルートのモジュールのビルドに含まれないように、拡張子の末尾を `.tmpl` とする。
- `.gitignore` に `/.mvksync/`、`/.task/`、`/tests/results/`、確認用アプリのビルドの出力を加える。
- 同梱するファイルは1バイトも変えないため、`.gitattributes` で `markview/` の改行の変換を止める。

## D-03 ビルドと作業用のコマンド

`Taskfile.yml` に次のタスクを用意する。中身は Go のコマンドだけとし、Task のないところでも同じコマンドを直接実行できるようにする。

| タスク | 内容 |
| --- | --- |
| `task sync TAG=v1.2.0` | `mvksync` をバージョン付きで実行する。`TAG` を省くと、`mvksync` が未指定のエラーを表示する |
| `task build` | ルートのモジュールをビルドする |
| `task test` | `test:unit`、`test:browser` を順に実行する |
| `task test:unit` | ルートのモジュールの `go test ./...` |
| `task test:browser` | `tests/` の `go test ./...`（chromedp） |
| `task test:apps` | 確認用アプリをビルドし、自動確認モードで実行する |
| `task app:v3`、`task app:v2` | 確認用アプリをビルドする |
| `task lint` | 整形と静的解析（D-07） |
| `task version` | 埋め込むバージョンを表示する |

- 生成ライブラリは Go のパッケージなので、配布用のビルドは行わない。利用アプリが `go get` してビルドする。

## D-04 バージョンの生成と埋め込み

対象は `mvksync` と確認用アプリとする。About API のバージョンは、Go が利用アプリに記録した値を使う（D-37）。

- `scripts/version` が Git の情報からバージョンを決めて表示する。`Taskfile.yml` がその値を、ビルド時に `-ldflags "-X main.version=<値>"` で埋め込む。手で書き換える場所は作らない。

| ビルドするコミット | バージョン |
| --- | --- |
| `vX.Y.Z` か `vX.Y.Z-rc.N` のタグがあり、未コミットの変更がない | タグと同じ（例: `v1.0.0`、`v1.0.0-rc.1`） |
| 上の形式のタグがない | `dev-<コミットの短いハッシュ>`（例: `dev-272112c`） |
| 未コミットの変更がある（タグの有無を問わない） | `dev-<コミットの短いハッシュ>-dirty` |
| Git の情報がない、または埋め込まずにビルドした | `dev` |

- 1つのコミットに複数のタグがある場合は、SemVer で最も新しいものを使う。
- Windows のファイルのプロパティには、数字だけの値を入れる（`v1.0.0` は `1.0.0.0`、開発版は `0.0.0.0`）。製品バージョンの文字列には、上の表の値を入れる。
- バージョンは生成ライブラリのファイルには書かない。同じタグの同期で、同じ内容を出力するためである（D-17）。

**根拠**: Q-66、Q-76

## D-05 アプリのアイコン

- 確認用アプリに、`assets/` の次のファイルを使う（Q-65）。

| ファイル | 使うところ |
| --- | --- |
| `assets/icon.ico`（16〜256 px の8サイズ） | Windows の実行ファイルとウィンドウ |
| `assets/icon.icns` | macOS のアプリ |
| `assets/icon.png`（1024 × 1024 px） | Linux のウィンドウ、About の表示 |

- `assets/` を唯一の元とし、確認用アプリのビルドの前に `Taskfile.yml` が必要な場所へ写す。写したファイルは Git の管理対象外とする。
- `mvksync` はコマンドとして実行するため、アイコンを付けない。生成ライブラリにもアイコンを含めない。

## D-06 自動テストのツールと構成

テストの項目と合否の条件は、テスト仕様書で定める。ここでは、ツールと役割だけを定める（Q-63）。

| 種類 | ツール | 確認すること | 実行する OS |
| --- | --- | --- | --- |
| 単体テスト | `go test` | 同期、変換、画像の判定と配信、About API、ライセンス、バージョン | Windows、macOS、Linux |
| ブラウザのテスト | `go test` と chromedp（Chrome） | 図、数式、通知、リンク、CSP、通信の記録、同期元との表示の比較 | Windows、Linux |
| 確認用アプリの自動確認 | Wails v3・v2 の確認用アプリ | 実際の WebView での描画、通知、外部との接続の遮断、About API | Windows、macOS、Linux |

- 同期元との比較では、同じ Chrome で、同期元の画面と生成ライブラリの画面に同じ文書を表示し、操作部品を除いて要素の構成、位置、色を比べる。
- 確認用アプリは、`-selftest <結果のファイル>` を付けて起動すると、決まった文書を順に描画し、結果を JSON で書いて終了する。終了コードは、合格なら 0、不合格なら 1 とする。全体の時間の上限は120秒とする。
- 描画時間（NF-08）は、Windows の確認用アプリで測る。`Render` の時間と、`show` から `onComplete` までの時間を、初回と2回目以降に分けて結果に書く。
- 外部の画像や、応答しないサーバーの確認には、テストの中で起動するローカルの HTTP サーバーを使い、インターネットには接続しない。
- 「描画を保留する」条件（F-05、F-07、F-13）は、テスト側の配信で、図や数式の描画部品の応答を遅らせて作る。生成ライブラリにテスト専用の処理を入れない。

## D-07 整形、静的解析、GitHub Actions

| ツール | 扱い |
| --- | --- |
| `gofmt`、`go vet`、`staticcheck` | 合否の条件にする。`markview/internal/upstream/` は同期元のコードなので、`gofmt` と `staticcheck` の対象から除く |
| `govulncheck` | 結果を記録するだけにする。生成ライブラリのパッケージは同期以外で変えないため（Q-53） |
| `go run scripts/checkclaudemd/main.go` | 合否の条件にする |

GitHub Actions は、プルリクエストと `main` への push で次を行う。権限は `contents: read` だけとする。

| ジョブ | 内容 |
| --- | --- |
| `lint` | 上の表の確認 |
| `unit` | 3つの OS での単体テスト |
| `browser` | Windows と Linux でのブラウザのテスト |
| `apps` | 3つの OS での確認用アプリの自動確認。Linux では仮想の画面（Xvfb）を使う |

- 同期は GitHub Actions では行わない（F-08）。コミット済みの生成ライブラリを確認する。
- コミット済みの `THIRD-PARTY-LICENSES.txt` と、実際の依存関係が合っているかを単体テストで確かめる（D-38）。

**根拠**: Q-05、Q-75
