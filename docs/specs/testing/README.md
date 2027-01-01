# テスト仕様書

[全仕様書の索引](../README.md)

[要求仕様書](../requirements/README.md)、[実装仕様書](../design/README.md)、[表示仕様書](../ui/README.md)の内容を、どのように確かめるかを定める。質問と決定は[質問と決定事項の記録](../decisions.md)を参照する。要求仕様書と内容が異なる場合は、要求仕様書を正とする。

## 構成

| 文書 | 内容 | ID |
| --- | --- | --- |
| [unit.md](unit.md) | 単体テストの対象、有効なテストを作るための指針、禁止事項、共通の準備、対象外 | — |
| [unit-sync.md](unit-sync.md) | 生成システム `mvksync` | T-01〜T-41 |
| [unit-library.md](unit-library.md) | 生成ライブラリの Go の部分 | T-42〜T-81 |
| [unit-about.md](unit-about.md) | About API、ライセンスの走査と形式、補助のプログラム | T-82〜T-101 |

ブラウザのテスト、取り込みのテスト、確認用アプリの自動確認（D-06）と、手動テストの仕様書は、まだ作成していない。

## ID の付け方

- ID は、確かめる動作ごとに付ける。1つの ID が、1つのテスト関数に対応する。入力の例は、そのテストの表に並べ、ID を付けない（Q-90）。
- 入力の例を増やしても、ID は変えない。別の動作を確かめる場合は、最後の番号の次を付ける。番号は、テストの種類が違っても、続けて付ける。
- そのほかの規則は、[ID の規則](../README.md#id-の規則)に従う。

## 単体テストの一覧

| ID | 確かめること | 文書 |
| --- | --- | --- |
| T-01 | 引数とフォルダーの誤りでは、通信も書き込みもせずに中止する | [unit-sync.md](unit-sync.md#t-01-引数とフォルダーの誤りでは通信も書き込みもせずに中止する) |
| T-02 | 結果に応じた終了コードと出力先を使う | [unit-sync.md](unit-sync.md#t-02-結果に応じた終了コードと出力先を使う) |
| T-03 | `-version` では、バージョンの1行だけを表示する | [unit-sync.md](unit-sync.md#t-03--version-ではバージョンの1行だけを表示する) |
| T-04 | 公開済みのリリースだけを認める | [unit-sync.md](unit-sync.md#t-04-公開済みのリリースだけを認める) |
| T-05 | 決めた接続先だけに、指定したタグのまま要求する | [unit-sync.md](unit-sync.md#t-05-決めた接続先だけに指定したタグのまま要求する) |
| T-06 | `GITHUB_TOKEN` は GitHub API にだけ送り、どこにも表示しない | [unit-sync.md](unit-sync.md#t-06-github_token-は-github-api-にだけ送りどこにも表示しない) |
| T-07 | 応答のない通信を、決めた時間で打ち切る | [unit-sync.md](unit-sync.md#t-07-応答のない通信を決めた時間で打ち切る) |
| T-08 | 失敗しても、自動では再試行しない | [unit-sync.md](unit-sync.md#t-08-失敗しても自動では再試行しない) |
| T-09 | ソースアーカイブを、内容を変えずに展開する | [unit-sync.md](unit-sync.md#t-09-ソースアーカイブを内容を変えずに展開する) |
| T-10 | 壊れたアーカイブと、危険なアーカイブを拒む | [unit-sync.md](unit-sync.md#t-10-壊れたアーカイブと危険なアーカイブを拒む) |
| T-11 | 対応していない設定名を、すべて集めて中止する | [unit-sync.md](unit-sync.md#t-11-対応していない設定名をすべて集めて中止する) |
| T-12 | `state.js` のキーを、コメントや入れ子と取り違えない | [unit-sync.md](unit-sync.md#t-12-statejs-のキーをコメントや入れ子と取り違えない) |
| T-13 | 使える値と既定値を、同期元から読み取る | [unit-sync.md](unit-sync.md#t-13-使える値と既定値を同期元から読み取る) |
| T-14 | 設定の構造を読めない場合は、不足ではなく生成の失敗とする | [unit-sync.md](unit-sync.md#t-14-設定の構造を読めない場合は不足ではなく生成の失敗とする) |
| T-15 | 一覧の4つの種類どおりにファイルを作る | [unit-sync.md](unit-sync.md#t-15-一覧の4つの種類どおりにファイルを作る) |
| T-16 | 一覧と合わない同期元では失敗する | [unit-sync.md](unit-sync.md#t-16-一覧と合わない同期元では失敗する) |
| T-17 | 一覧の版の範囲を、SemVer の順序で判断する | [unit-sync.md](unit-sync.md#t-17-一覧の版の範囲をsemver-の順序で判断する) |
| T-18 | 同期元の import パスを1つも残さない | [unit-sync.md](unit-sync.md#t-18-同期元の-import-パスを1つも残さない) |
| T-19 | 同期元と同じバージョンのパッケージだけを残す | [unit-sync.md](unit-sync.md#t-19-同期元と同じバージョンのパッケージだけを残す) |
| T-20 | 条件に合わない依存関係では失敗する | [unit-sync.md](unit-sync.md#t-20-条件に合わない依存関係では失敗する) |
| T-21 | 入れ替える前に、生成結果の問題をすべての条件で見つける | [unit-sync.md](unit-sync.md#t-21-入れ替える前に生成結果の問題をすべての条件で見つける) |
| T-22 | 取得したソースのプログラムを実行しない | [unit-sync.md](unit-sync.md#t-22-取得したソースのプログラムを実行しない) |
| T-23 | 開発者の環境の設定に影響されない | [unit-sync.md](unit-sync.md#t-23-開発者の環境の設定に影響されない) |
| T-24 | `manifest.json` が、生成したファイルと過不足なく一致する | [unit-sync.md](unit-sync.md#t-24-manifestjson-が生成したファイルと過不足なく一致する) |
| T-25 | 同じタグからは、いつ、どこで実行しても同じ内容を作る | [unit-sync.md](unit-sync.md#t-25-同じタグからはいつどこで実行しても同じ内容を作る) |
| T-26 | 成功すると4つの対象を更新し、一時ファイルを残さない | [unit-sync.md](unit-sync.md#t-26-成功すると4つの対象を更新し一時ファイルを残さない) |
| T-27 | 正式版とプレリリースのどちらも、指定した版だけから生成する | [unit-sync.md](unit-sync.md#t-27-正式版とプレリリースのどちらも指定した版だけから生成する) |
| T-28 | どの段階で失敗しても、既存の内容を変えずに片付ける | [unit-sync.md](unit-sync.md#t-28-どの段階で失敗しても既存の内容を変えずに片付ける) |
| T-29 | 中断すると、失敗として片付ける | [unit-sync.md](unit-sync.md#t-29-中断すると失敗として片付ける) |
| T-30 | 端末からの中断の合図を受け取る | [unit-sync.md](unit-sync.md#t-30-端末からの中断の合図を受け取る) |
| T-31 | 入れ替えのどこで止まっても、元の内容に戻せる | [unit-sync.md](unit-sync.md#t-31-入れ替えのどこで止まっても元の内容に戻せる) |
| T-32 | 前回の強制終了から復旧した後に、今回の失敗を扱う | [unit-sync.md](unit-sync.md#t-32-前回の強制終了から復旧した後に今回の失敗を扱う) |
| T-33 | 元に戻せない場合は、元の内容を消さない | [unit-sync.md](unit-sync.md#t-33-元に戻せない場合は元の内容を消さない) |
| T-34 | 残った一時ファイルは、次の結果に影響しない | [unit-sync.md](unit-sync.md#t-34-残った一時ファイルは次の結果に影響しない) |
| T-35 | 同時に2つの同期を実行しない | [unit-sync.md](unit-sync.md#t-35-同時に2つの同期を実行しない) |
| T-36 | 一時ファイルを削除できないときは、場所を知らせる | [unit-sync.md](unit-sync.md#t-36-一時ファイルを削除できないときは場所を知らせる) |
| T-37 | 失敗の原因ごとに、決めた4つの内容を表示する | [unit-sync.md](unit-sync.md#t-37-失敗の原因ごとに決めた4つの内容を表示する) |
| T-38 | 予想しない失敗も、同じ形で案内する | [unit-sync.md](unit-sync.md#t-38-予想しない失敗も同じ形で案内する) |
| T-39 | 成功したときに、続けて行うことを表示する | [unit-sync.md](unit-sync.md#t-39-成功したときに続けて行うことを表示する) |
| T-40 | 生成ライブラリが、手で編集されていない | [unit-sync.md](unit-sync.md#t-40-生成ライブラリが手で編集されていない) |
| T-41 | `README.md` に、生成元のタグが書かれている | [unit-sync.md](unit-sync.md#t-41-readmemd-に生成元のタグが書かれている) |
| T-42 | 省略した項目と不正な値の項目だけを、既定値にする | [unit-library.md](unit-library.md#t-42-省略した項目と不正な値の項目だけを既定値にする) |
| T-43 | 使える値をすべて受け取り、ほかの項目を変えない | [unit-library.md](unit-library.md#t-43-使える値をすべて受け取りほかの項目を変えない) |
| T-44 | テーマを省略すると、描画依頼のたびに OS の設定を調べる（macOS、Linux） | [unit-library.md](unit-library.md#t-44-テーマを省略すると描画依頼のたびに-os-の設定を調べるmacoslinux) |
| T-45 | テーマを省略すると、Windows の設定に従う | [unit-library.md](unit-library.md#t-45-テーマを省略するとwindows-の設定に従う) |
| T-46 | OS の設定を調べるコマンドが終わらなくても、描画を続ける（macOS、Linux） | [unit-library.md](unit-library.md#t-46-os-の設定を調べるコマンドが終わらなくても描画を続けるmacoslinux) |
| T-47 | 設定と許可を、次の依頼やほかの `Kit` に引き継がない | [unit-library.md](unit-library.md#t-47-設定と許可を次の依頼やほかの-kit-に引き継がない) |
| T-48 | 同時に呼んでも、結果が混ざらない | [unit-library.md](unit-library.md#t-48-同時に呼んでも結果が混ざらない) |
| T-49 | 基準フォルダーの誤りを、種類に応じて扱う | [unit-library.md](unit-library.md#t-49-基準フォルダーの誤りを種類に応じて扱う) |
| T-50 | 結果に、依頼の識別子と、JSON に変換できる値を入れる | [unit-library.md](unit-library.md#t-50-結果に依頼の識別子とjson-に変換できる値を入れる) |
| T-51 | GFM の記法を、同期元と同じ構造に変換する | [unit-library.md](unit-library.md#t-51-gfm-の記法を同期元と同じ構造に変換する) |
| T-52 | 文字コードと改行の違いをそろえる | [unit-library.md](unit-library.md#t-52-文字コードと改行の違いをそろえる) |
| T-53 | 本文の HTML に、CSS と JavaScript を埋め込まない | [unit-library.md](unit-library.md#t-53-本文の-html-にcss-と-javascript-を埋め込まない) |
| T-54 | 危険な内容を取り除く | [unit-library.md](unit-library.md#t-54-危険な内容を取り除く) |
| T-55 | 本文に書かれた、内部用の目印を信用しない | [unit-library.md](unit-library.md#t-55-本文に書かれた内部用の目印を信用しない) |
| T-56 | 本文に含まれる図と数式の種類だけを、画面に伝える | [unit-library.md](unit-library.md#t-56-本文に含まれる図と数式の種類だけを画面に伝える) |
| T-57 | PlantUML の取り込みの指定を拒む | [unit-library.md](unit-library.md#t-57-plantuml-の取り込みの指定を拒む) |
| T-58 | エラーになりうる箇所に、本文の行番号を付ける | [unit-library.md](unit-library.md#t-58-エラーになりうる箇所に本文の行番号を付ける) |
| T-59 | Front Matter のある本文でも、渡された本文の行で数える | [unit-library.md](unit-library.md#t-59-front-matter-のある本文でも渡された本文の行で数える) |
| T-60 | 行番号を足しても、同期元が取り除く画像を残さない | [unit-library.md](unit-library.md#t-60-行番号を足しても同期元が取り除く画像を残さない) |
| T-61 | 本文に書かれたとおりのリンク先を残す | [unit-library.md](unit-library.md#t-61-本文に書かれたとおりのリンク先を残す) |
| T-62 | 基準フォルダーの中の画像を、どの書き方でも読み込む | [unit-library.md](unit-library.md#t-62-基準フォルダーの中の画像をどの書き方でも読み込む) |
| T-63 | 読み込まない画像を枠に置き換え、理由に合うコードを付ける | [unit-library.md](unit-library.md#t-63-読み込まない画像を枠に置き換え理由に合うコードを付ける) |
| T-64 | 複数の理由に当たる画像は、決めた順序で判定する | [unit-library.md](unit-library.md#t-64-複数の理由に当たる画像は決めた順序で判定する) |
| T-65 | 許可があるときだけ、基準フォルダーの外の画像を読み込む | [unit-library.md](unit-library.md#t-65-許可があるときだけ基準フォルダーの外の画像を読み込む) |
| T-66 | 共有フォルダーのパスは、許可があっても読み込まない | [unit-library.md](unit-library.md#t-66-共有フォルダーのパスは許可があっても読み込まない) |
| T-67 | Windows の絶対パスの書き方を、ローカルの画像として扱う | [unit-library.md](unit-library.md#t-67-windows-の絶対パスの書き方をローカルの画像として扱う) |
| T-68 | たどり続けるリンクと、共有フォルダーへのリンクで止まる | [unit-library.md](unit-library.md#t-68-たどり続けるリンクと共有フォルダーへのリンクで止まる) |
| T-69 | 基準フォルダーが共有フォルダーの場合だけ、その中の画像を読み込む（Windows） | [unit-library.md](unit-library.md#t-69-基準フォルダーが共有フォルダーの場合だけその中の画像を読み込むwindows) |
| T-70 | 画像ではないファイルの内容を渡さない | [unit-library.md](unit-library.md#t-70-画像ではないファイルの内容を渡さない) |
| T-71 | `<picture>` は、読み込めない候補だけを除く | [unit-library.md](unit-library.md#t-71-picture-は読み込めない候補だけを除く) |
| T-72 | 除いた画像の URL と、内部の目印を HTML に残さない | [unit-library.md](unit-library.md#t-72-除いた画像の-url-と内部の目印を-html-に残さない) |
| T-73 | 許可があるときだけ、外部の画像の URL を残す | [unit-library.md](unit-library.md#t-73-許可があるときだけ外部の画像の-url-を残す) |
| T-74 | 署名の合わない画像の要求を拒む | [unit-library.md](unit-library.md#t-74-署名の合わない画像の要求を拒む) |
| T-75 | 配信のときに、場所をもう一度調べる | [unit-library.md](unit-library.md#t-75-配信のときに場所をもう一度調べる) |
| T-76 | 画像を書き換えると、URL が変わる | [unit-library.md](unit-library.md#t-76-画像を書き換えるとurl-が変わる) |
| T-77 | 画像の応答に、形式に合うヘッダーを付ける | [unit-library.md](unit-library.md#t-77-画像の応答に形式に合うヘッダーを付ける) |
| T-78 | ライブラリの URL だけを処理し、ほかは利用アプリに渡す | [unit-library.md](unit-library.md#t-78-ライブラリの-url-だけを処理しほかは利用アプリに渡す) |
| T-79 | 同梱のファイルを、すべて正しい種類で配信する | [unit-library.md](unit-library.md#t-79-同梱のファイルをすべて正しい種類で配信する) |
| T-80 | iframe の中身に、許可に合う CSP を付ける | [unit-library.md](unit-library.md#t-80-iframe-の中身に許可に合う-csp-を付ける) |
| T-81 | 同梱のファイルに不足がなく、独立したフォントは KaTeX だけである | [unit-library.md](unit-library.md#t-81-同梱のファイルに不足がなく独立したフォントは-katex-だけである) |
| T-82 | 描画する前でも、6項目を取得できる | [unit-about.md](unit-about.md#t-82-描画する前でも6項目を取得できる) |
| T-83 | 実行ファイルだけを置いた環境で、About API と描画を使える | [unit-about.md](unit-about.md#t-83-実行ファイルだけを置いた環境でabout-api-と描画を使える) |
| T-84 | 文書からライセンスの種類を決める | [unit-about.md](unit-about.md#t-84-文書からライセンスの種類を決める) |
| T-85 | 複数のライセンスを、適用のしかたに合わせて判断する | [unit-about.md](unit-about.md#t-85-複数のライセンスを適用のしかたに合わせて判断する) |
| T-86 | 種類の判定に使う文書と、載せるだけの文書を分ける | [unit-about.md](unit-about.md#t-86-種類の判定に使う文書と載せるだけの文書を分ける) |
| T-87 | 著作権表示の有無を、条文の説明と区別して調べる | [unit-about.md](unit-about.md#t-87-著作権表示の有無を条文の説明と区別して調べる) |
| T-88 | 補足の情報は、確かめた版にだけ使う | [unit-about.md](unit-about.md#t-88-補足の情報は確かめた版にだけ使う) |
| T-89 | 生成ライブラリのビルドに使うパッケージだけを対象にする | [unit-about.md](unit-about.md#t-89-生成ライブラリのビルドに使うパッケージだけを対象にする) |
| T-90 | 同梱の部品の記載漏れを見つける | [unit-about.md](unit-about.md#t-90-同梱の部品の記載漏れを見つける) |
| T-91 | `THIRD_PARTY_NOTICES` を、部品の節ごとに読む | [unit-about.md](unit-about.md#t-91-third_party_notices-を部品の節ごとに読む) |
| T-92 | 同期元のプログラムに書かれた部品を、実行せずに読む | [unit-about.md](unit-about.md#t-92-同期元のプログラムに書かれた部品を実行せずに読む) |
| T-93 | KaTeX フォントの著作権表示を、フォントから読む | [unit-about.md](unit-about.md#t-93-katex-フォントの著作権表示をフォントから読む) |
| T-94 | 問題をすべて集めてから、同期を失敗にする | [unit-about.md](unit-about.md#t-94-問題をすべて集めてから同期を失敗にする) |
| T-95 | 決めた形式と順序で、ライセンスファイルを作る | [unit-about.md](unit-about.md#t-95-決めた形式と順序でライセンスファイルを作る) |
| T-96 | 同じ文書は1回だけ載せ、場所を示す | [unit-about.md](unit-about.md#t-96-同じ文書は1回だけ載せ場所を示す) |
| T-97 | 記載した Go のパッケージが、実際の依存関係と一致する | [unit-about.md](unit-about.md#t-97-記載した-go-のパッケージが実際の依存関係と一致する) |
| T-98 | 記載した部品が、同梱のファイルと一致する | [unit-about.md](unit-about.md#t-98-記載した部品が同梱のファイルと一致する) |
| T-99 | フォントのライセンス文書がそろっている | [unit-about.md](unit-about.md#t-99-フォントのライセンス文書がそろっている) |
| T-100 | Git の状態から、埋め込むバージョンを決める | [unit-about.md](unit-about.md#t-100-git-の状態から埋め込むバージョンを決める) |
| T-101 | Windows のプロパティの版を、数字だけにする | [unit-about.md](unit-about.md#t-101-windows-のプロパティの版を数字だけにする) |
