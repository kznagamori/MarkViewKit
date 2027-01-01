# 実装仕様書

[全仕様書の索引](../README.md)

[要求仕様書](../requirements/README.md)の内容を、どのように実現するかを定める。見た目は[表示仕様書](../ui/README.md)、質問と決定は[質問と決定事項の記録](../decisions.md)を参照する。要求仕様書と内容が異なる場合は、要求仕様書を正とする。決定と食い違う場合は、仕様書の誤りとして直す。

## 構成

| 文書 | 内容 |
| --- | --- |
| [development.md](development.md) | 技術スタック、ディレクトリ構成、ビルド、バージョン、アイコン、テストのツール |
| [sync.md](sync.md) | 生成システム `mvksync` |
| [library.md](library.md) | 生成ライブラリの Go の部分（API、変換、画像、配信） |
| [frontend.md](frontend.md) | 生成ライブラリの JavaScript の部分（表示、図、通知、リンク） |
| [about.md](about.md) | About API と Third-party ライセンス |

## 全体の構造

```
go_MarkView のリリース
   │ mvksync（手動の同期。D-08〜D-17）
   ▼
markview/（生成ライブラリ）
   ├─ Go: Render … 本文の HTML と、エラー、表示設定をまとめた結果を返す
   ├─ Go: Middleware … /__markview/ 以下の CSS、JavaScript、画像を配信する
   └─ JavaScript: show … 表示領域に iframe を置き、本文、図、数式を描画して通知する
   ▼
利用アプリ（Wails v3・v2）
```

描画1回の流れは次のとおり。

1. 利用アプリの Go が `Render` を呼び、結果を画面に渡す（D-19、D-22）。
2. 利用アプリの JavaScript が `show` を呼ぶ（D-27）。
3. `show` が表示領域の iframe に本文を組み込み、図と数式を描く（D-28〜D-31）。
4. エラーを1件ずつ通知し、最後に完了を1回通知する（D-32、D-33）。

## 設計の方針

- 同期元のファイルは、内容をできるだけ変えずに写す。変える箇所は一覧で管理し、合わない版では同期を失敗にする（Q-61）。
- 本文は iframe の中に表示する。iframe の中を「go_MarkView の画面」の代わりにし、同期元の CSS と JavaScript をそのまま働かせる（Q-59）。
- 許可のない読み込みは、変換、配信、CSP の3か所で防ぐ（Q-70）。
- 似た機能の動作をそろえる。図、数式、Front Matter、画像のエラーは、同じ形で通知する（D-32）。

## 実装仕様の一覧

| ID | 項目 | 文書 |
| --- | --- | --- |
| D-01 | 技術スタック | [development.md](development.md#d-01-技術スタック) |
| D-02 | ディレクトリ構成とモジュール | [development.md](development.md#d-02-ディレクトリ構成とモジュール) |
| D-03 | ビルドと作業用のコマンド | [development.md](development.md#d-03-ビルドと作業用のコマンド) |
| D-04 | バージョンの生成と埋め込み | [development.md](development.md#d-04-バージョンの生成と埋め込み) |
| D-05 | アプリのアイコン | [development.md](development.md#d-05-アプリのアイコン) |
| D-06 | 自動テストのツールと構成 | [development.md](development.md#d-06-自動テストのツールと構成) |
| D-07 | 整形、静的解析、GitHub Actions | [development.md](development.md#d-07-整形静的解析github-actions) |
| D-08 | `mvksync` のコマンド | [sync.md](sync.md#d-08-mvksync-のコマンド) |
| D-09 | 同期の処理の順序と作業用フォルダー | [sync.md](sync.md#d-09-同期の処理の順序と作業用フォルダー) |
| D-10 | リリースの確認とソースの取得 | [sync.md](sync.md#d-10-リリースの確認とソースの取得) |
| D-11 | 表示設定への対応の確認 | [sync.md](sync.md#d-11-表示設定への対応の確認) |
| D-12 | 取り込みの一覧とファイルの生成 | [sync.md](sync.md#d-12-取り込みの一覧とファイルの生成) |
| D-13 | Go のパッケージのバージョン | [sync.md](sync.md#d-13-go-のパッケージのバージョン) |
| D-14 | 生成結果の確認 | [sync.md](sync.md#d-14-生成結果の確認) |
| D-15 | 生成物の入れ替えと復旧 | [sync.md](sync.md#d-15-生成物の入れ替えと復旧) |
| D-16 | 失敗の案内と中断 | [sync.md](sync.md#d-16-失敗の案内と中断) |
| D-17 | 同期元のタグの記録と生成の再現性 | [sync.md](sync.md#d-17-同期元のタグの記録と生成の再現性) |
| D-18 | 生成ライブラリの構成 | [library.md](library.md#d-18-生成ライブラリの構成) |
| D-19 | Go の API | [library.md](library.md#d-19-go-の-api) |
| D-20 | 表示設定の検証と既定値 | [library.md](library.md#d-20-表示設定の検証と既定値) |
| D-21 | OS のテーマの判定 | [library.md](library.md#d-21-os-のテーマの判定) |
| D-22 | HTML への変換 | [library.md](library.md#d-22-html-への変換) |
| D-23 | 開始行番号 | [library.md](library.md#d-23-開始行番号) |
| D-24 | 画像の読み込みの判定 | [library.md](library.md#d-24-画像の読み込みの判定) |
| D-25 | ローカル画像の配信 | [library.md](library.md#d-25-ローカル画像の配信) |
| D-26 | 同梱ファイルの配信と CSP | [library.md](library.md#d-26-同梱ファイルの配信と-csp) |
| D-27 | JavaScript の API | [frontend.md](frontend.md#d-27-javascript-の-api) |
| D-28 | iframe の作成と再利用 | [frontend.md](frontend.md#d-28-iframe-の作成と再利用) |
| D-29 | 本文の組み込みと後処理 | [frontend.md](frontend.md#d-29-本文の組み込みと後処理) |
| D-30 | 図と数式の描画 | [frontend.md](frontend.md#d-30-図と数式の描画) |
| D-31 | 図の中の外部の画像 | [frontend.md](frontend.md#d-31-図の中の外部の画像) |
| D-32 | エラーの検出と通知 | [frontend.md](frontend.md#d-32-エラーの検出と通知) |
| D-33 | 完了の判定と通知 | [frontend.md](frontend.md#d-33-完了の判定と通知) |
| D-34 | 描画依頼の打ち切り | [frontend.md](frontend.md#d-34-描画依頼の打ち切り) |
| D-35 | リンク | [frontend.md](frontend.md#d-35-リンク) |
| D-36 | キー操作の伝達 | [frontend.md](frontend.md#d-36-キー操作の伝達) |
| D-37 | About API | [about.md](about.md#d-37-about-api) |
| D-38 | ライセンスの走査 | [about.md](about.md#d-38-ライセンスの走査) |
| D-39 | `THIRD-PARTY-LICENSES.txt` の形式 | [about.md](about.md#d-39-third-party-licensestxt-の形式) |

## 事前に確かめたことと、実装の初めに確かめること

2027-01-01 に、同期元のソースと試作で次のことを確かめた。

| 確かめたこと | 結果 |
| --- | --- |
| Wails v3.2.0 と v2.17.8 の AssetServer の Middleware | どちらも `func(http.Handler) http.Handler` で、共通の関数を渡せる |
| Wails v2.17.8 の WebView2 での iframe の配信 | 同じオリジンの iframe を表示でき、CSP のヘッダーで外部の画像を止められた |
| D-26 の CSP と `sandbox` を付けた iframe での描画（Chrome） | Mermaid、PlantUML（Graphviz を使う図）、WaveDrom、数式を描け、違反は0件だった |
| 同期元の図の描画モジュールを変えずに使い、`state.js`、`media.js`、`search.js` だけを差し替えた描画（Chrome） | 図を描けた。許可のない外部の画像は止まり、図のほかの部分は描かれた |
| 応答しない画像を含む Mermaid の図を打ち切った後の描画（Chrome） | 次の図をすぐに描けた |
| 図の中の `//` で始まる画像の URL（Chrome） | 外部の画像の許可があっても、Mermaid が URL を取り除き、接続は発生しなかった |
| `vendor` という名前のフォルダーの配布 | `go get` すると、その下のフォルダーのファイルが届かなかった。このため名前を変える（D-18） |
| D-12 の一覧に対する `v1.2.0` のファイル | 過不足なし |
| 図の中のリンクの値（同梱の Mermaid、Chrome） | `click` に書いた URL が、日本語や相対パスも含めて、書いたとおりに属性に残った |
| Mermaid のスタイル指定の中の URL（Chrome） | フローチャートの `style` と `classDef` では構文エラーになり、クラス図と状態遷移図では Mermaid が URL を取り除いた。どれも接続は発生しなかった |
| GitHub view の数式の、未定義の命令（同期元の CSS と KaTeX、Chrome。2027-01-02） | 赤くならず、本文と同じ色で表示された。KaTeX は MathML の `mathcolor` に `var(--danger-fg)` を書くが、この属性では CSS の変数が働かないためである。エラーの色の指定は要素に残るので、エラーとして検出できる（D-32、U-10） |

2027-01-02 に、捨てる試作（Windows 11、WebView2 159.0.4402.78、Chrome 159）で次のことを確かめた。どれも問題はなく、仕様は変えていない。

| 確かめたこと | 結果 |
| --- | --- |
| Wails v3.2.0（Windows）での iframe の配信と CSP（D-26、D-28） | `http://wails.localhost` の同じオリジンの iframe を表示でき、Mermaid、PlantUML（Graphviz を使う図）、WaveDrom、数式とそのフォントを描け、描画中の CSP の違反は0件だった。`'self'` はそのまま働く。許可のない外部の画像、インラインのスクリプト、`eval`、`fetch` は CSP が、`window.open` と親の画面の移動は `sandbox` が止めた。許可がある場合は、外部の画像だけが読み込まれた。Wails v2.17.8 でも同じだった |
| 時間の上限を過ぎた Mermaid の図の後の描画（D-30。Wails v3・v2 の WebView2） | 応答しない画像を含む図を10秒で打ち切った後、次のフローチャートを約20ミリ秒、シーケンス図を約40ミリ秒で描けた |
| 画面が隠れている間の、WaveDrom の図の `image.decode()`（D-30、D-33） | ウィンドウの最小化（v3、v2）と非表示（v3）で `visibilityState` が `hidden` の間も、1枚30ミリ秒以内に終わった。Mermaid、PlantUML、数式も描き終えた。隠れている間に作った iframe でも同じだった。`requestAnimationFrame` は止まった（D-32 のとおり、使わない） |
| Mermaid の分割ファイルの読み込みの失敗と、構文エラーの見分け（D-32。Chrome と WebView2） | `render` の例外の `code` は、構文エラーでは `SYNTAX`（ほかに `SEMANTIC`、`UNSUPPORTED_DIAGRAM`、`LIMIT`）、分割ファイルの 404 と 500 では `INTERNAL` になり、`cause` に `import()` の `TypeError`（`Failed to fetch dynamically imported module: …`）が入っていた。図の種類、配置、HTML のラベル、アイコン、数式、手書き風の、どの分割ファイルでも同じだった。配置やラベルの部品は `parse` では読み込まれず、`render` で初めて失敗する |
| Wails v3 の確認用アプリの、アイコンとプロパティの入れ方（D-04、D-05） | `go-winres` で作った `.syso` を `main` パッケージのフォルダーに置いて `go build` すると、実行ファイルにアイコン、プロパティ、マニフェストが付いた。`wails3` は不要である |
| macOS（WKWebView）と Linux（WebKitGTK）での iframe の配信と CSP（D-26、D-28。Wails v3・v2、GitHub Actions の確認用アプリ） | `'self'` がそのまま働き、スキームの明記は要らない。図、数式とそのフォントを表示できた（T-102、T-112）。図の中の外部の画像は、許可がなければ要求が0件で、許可すると届いた（T-117 の要求の部分） |
| macOS と Linux の WebView での、時間の上限を過ぎた Mermaid の図の後の描画（D-30。Wails v3・v2、GitHub Actions の確認用アプリ） | 10秒で打ち切った後、次の図を描けた（T-132） |

次のことは未確認なので、実装の初めに確かめる。問題があれば、仕様を変える前にユーザに確認する。

| 確かめること | 関連 |
| --- | --- |
| macOS と Linux の WebView でも、Mermaid の分割ファイルの読み込みの失敗を、構文エラーと見分けられること（例外の文はブラウザごとに違うため、文の全体の一致では判定しない） | D-32 |
| 確認用アプリの自動確認のそれぞれの組が、GitHub Actions でも120秒に収まること | D-06 |
