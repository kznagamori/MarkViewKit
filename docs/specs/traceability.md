# ID 対応表

[全仕様書の索引](README.md)

要求仕様書の各項目を、どの実装仕様と表示仕様で実現し、どのテスト仕様で確かめるかを示す。仕様書の項目を追加、変更、削除したら、この表も更新する。ID の規則は[全仕様書の索引](README.md#id-の規則)に従う。

テスト仕様は、単体テストだけを作成済みである。「単体テストの対象外」の要求と、単体テストでは一部だけを確かめる要求は、[単体テストで確かめる範囲](testing/unit.md#単体テストで確かめる範囲)に示す。ブラウザのテストなど、ほかのテスト仕様書を作成するときに、対応を加える。

## 要求から実装仕様、表示仕様、テスト仕様

表示仕様の「—」は、画面や端末に表示するものがないことを示す。

| 要求 | 内容 | 実装仕様 | 表示仕様 | テスト仕様 |
| --- | --- | --- | --- | --- |
| [F-01](requirements/rendering.md#f-01-表示設定の受け取りと既定値の適用) | 表示設定の受け取りと既定値の適用 | [D-11](design/sync.md#d-11-表示設定への対応の確認)、[D-19](design/library.md#d-19-go-の-api)、[D-20](design/library.md#d-20-表示設定の検証と既定値)、[D-21](design/library.md#d-21-os-のテーマの判定) | [U-02](ui/content.md#u-02-テーマと配色)、[U-04](ui/content.md#u-04-github-view)、[U-05](ui/content.md#u-05-front-matter)、[U-06](ui/content.md#u-06-図) | [T-11](testing/unit-sync.md#t-11-対応していない設定名をすべて集めて中止する)、[T-13](testing/unit-sync.md#t-13-使える値と既定値を同期元から読み取る)、[T-42](testing/unit-library.md#t-42-省略した項目と不正な値の項目だけを既定値にする)、[T-43](testing/unit-library.md#t-43-使える値をすべて受け取りほかの項目を変えない)、[T-44](testing/unit-library.md#t-44-テーマを省略すると描画依頼のたびに-os-の設定を調べるmacoslinux)、[T-45](testing/unit-library.md#t-45-テーマを省略するとwindows-の設定に従う)、[T-46](testing/unit-library.md#t-46-os-の設定を調べるコマンドが終わらなくても描画を続けるmacoslinux)、[T-47](testing/unit-library.md#t-47-設定と許可を次の依頼やほかの-kit-に引き継がない)、[T-48](testing/unit-library.md#t-48-同時に呼んでも結果が混ざらない) |
| [F-02](requirements/rendering.md#f-02-gfm-の描画) | GFM の描画 | [D-19](design/library.md#d-19-go-の-api)、[D-22](design/library.md#d-22-html-への変換)、[D-27](design/frontend.md#d-27-javascript-の-api)、[D-28](design/frontend.md#d-28-iframe-の作成と再利用)、[D-29](design/frontend.md#d-29-本文の組み込みと後処理)、[D-30](design/frontend.md#d-30-図と数式の描画)、[D-32](design/frontend.md#d-32-エラーの検出と通知) | [U-01](ui/content.md#u-01-表示領域と本文の配置)、[U-03](ui/content.md#u-03-フォント)、[U-06](ui/content.md#u-06-図)、[U-07](ui/content.md#u-07-数式)、[U-08](ui/content.md#u-08-表示しない操作部品と残す操作)、[U-09](ui/content.md#u-09-スクロールリンクフォーカス)、[U-10](ui/content.md#u-10-図と数式のエラー)、[U-13](ui/content.md#u-13-描画中と描画し直すときの表示) | [T-48](testing/unit-library.md#t-48-同時に呼んでも結果が混ざらない)、[T-49](testing/unit-library.md#t-49-基準フォルダーの誤りを種類に応じて扱う)、[T-51](testing/unit-library.md#t-51-gfm-の記法を同期元と同じ構造に変換する)、[T-52](testing/unit-library.md#t-52-文字コードと改行の違いをそろえる)、[T-56](testing/unit-library.md#t-56-本文に含まれる図と数式の種類だけを画面に伝える)、[T-60](testing/unit-library.md#t-60-行番号を足しても同期元が取り除く画像を残さない) |
| [F-03](requirements/sync.md#f-03-リリースのソースコード取得) | リリースのソースコード取得 | [D-08](design/sync.md#d-08-mvksync-のコマンド)、[D-09](design/sync.md#d-09-同期の処理の順序と作業用フォルダー)、[D-10](design/sync.md#d-10-リリースの確認とソースの取得) | [U-14](ui/tools.md#u-14-mvksync-の端末の表示) | [T-01](testing/unit-sync.md#t-01-引数とフォルダーの誤りでは通信も書き込みもせずに中止する)、[T-04](testing/unit-sync.md#t-04-公開済みのリリースだけを認める)、[T-05](testing/unit-sync.md#t-05-決めた接続先だけに指定したタグのまま要求する)、[T-06](testing/unit-sync.md#t-06-github_token-は-github-api-にだけ送りどこにも表示しない)、[T-09](testing/unit-sync.md#t-09-ソースアーカイブを内容を変えずに展開する) |
| [F-04](requirements/sync.md#f-04-ライブラリの生成と更新) | ライブラリの生成と更新 | [D-09](design/sync.md#d-09-同期の処理の順序と作業用フォルダー)、[D-11](design/sync.md#d-11-表示設定への対応の確認)、[D-12](design/sync.md#d-12-取り込みの一覧とファイルの生成)、[D-13](design/sync.md#d-13-go-のパッケージのバージョン)、[D-14](design/sync.md#d-14-生成結果の確認)、[D-18](design/library.md#d-18-生成ライブラリの構成) | [U-14](ui/tools.md#u-14-mvksync-の端末の表示) | [T-11](testing/unit-sync.md#t-11-対応していない設定名をすべて集めて中止する)、[T-12](testing/unit-sync.md#t-12-statejs-のキーをコメントや入れ子と取り違えない)、[T-13](testing/unit-sync.md#t-13-使える値と既定値を同期元から読み取る)、[T-14](testing/unit-sync.md#t-14-設定の構造を読めない場合は不足ではなく生成の失敗とする)、[T-15](testing/unit-sync.md#t-15-一覧の4つの種類どおりにファイルを作る)、[T-16](testing/unit-sync.md#t-16-一覧と合わない同期元では失敗する)、[T-17](testing/unit-sync.md#t-17-一覧の版の範囲をsemver-の順序で判断する)、[T-18](testing/unit-sync.md#t-18-同期元の-import-パスを1つも残さない)、[T-19](testing/unit-sync.md#t-19-同期元と同じバージョンのパッケージだけを残す)、[T-21](testing/unit-sync.md#t-21-入れ替える前に生成結果の問題をすべての条件で見つける)、[T-24](testing/unit-sync.md#t-24-manifestjson-が生成したファイルと過不足なく一致する)、[T-26](testing/unit-sync.md#t-26-成功すると4つの対象を更新し一時ファイルを残さない)、[T-28](testing/unit-sync.md#t-28-どの段階で失敗しても既存の内容を変えずに片付ける)、[T-40](testing/unit-sync.md#t-40-生成ライブラリが手で編集されていない)、[T-97](testing/unit-about.md#t-97-記載した-go-のパッケージが実際の依存関係と一致する) |
| [F-05](requirements/notification.md#f-05-描画エラーの逐次通知) | 描画エラーの逐次通知 | [D-23](design/library.md#d-23-開始行番号)、[D-24](design/library.md#d-24-画像の読み込みの判定)、[D-27](design/frontend.md#d-27-javascript-の-api)、[D-29](design/frontend.md#d-29-本文の組み込みと後処理)、[D-30](design/frontend.md#d-30-図と数式の描画)、[D-31](design/frontend.md#d-31-図の中の外部の画像)、[D-32](design/frontend.md#d-32-エラーの検出と通知) | [U-05](ui/content.md#u-05-front-matter)、[U-10](ui/content.md#u-10-図と数式のエラー)、[U-11](ui/content.md#u-11-読めない画像と許可のない画像)、[U-12](ui/content.md#u-12-図の中の読み込まなかった画像) | [T-52](testing/unit-library.md#t-52-文字コードと改行の違いをそろえる)、[T-55](testing/unit-library.md#t-55-本文に書かれた内部用の目印を信用しない)、[T-58](testing/unit-library.md#t-58-エラーになりうる箇所に本文の行番号を付ける)、[T-59](testing/unit-library.md#t-59-front-matter-のある本文でも渡された本文の行で数える)、[T-63](testing/unit-library.md#t-63-読み込まない画像を枠に置き換え理由に合うコードを付ける)、[T-64](testing/unit-library.md#t-64-複数の理由に当たる画像は決めた順序で判定する)、[T-71](testing/unit-library.md#t-71-picture-は読み込めない候補だけを除く) |
| [F-06](requirements/sync.md#f-06-同期元のリリースタグの記録と確認) | 同期元のリリースタグの記録と確認 | [D-17](design/sync.md#d-17-同期元のタグの記録と生成の再現性)、[D-37](design/about.md#d-37-about-api) | [U-14](ui/tools.md#u-14-mvksync-の端末の表示)、[U-16](ui/tools.md#u-16-確認用アプリの-about) | [T-24](testing/unit-sync.md#t-24-manifestjson-が生成したファイルと過不足なく一致する)、[T-27](testing/unit-sync.md#t-27-正式版とプレリリースのどちらも指定した版だけから生成する)、[T-39](testing/unit-sync.md#t-39-成功したときに続けて行うことを表示する)、[T-41](testing/unit-sync.md#t-41-readmemd-に生成元のタグが書かれている)、[T-82](testing/unit-about.md#t-82-描画する前でも6項目を取得できる) |
| [F-07](requirements/notification.md#f-07-文書全体の描画完了通知) | 文書全体の描画完了通知 | [D-27](design/frontend.md#d-27-javascript-の-api)、[D-30](design/frontend.md#d-30-図と数式の描画)、[D-33](design/frontend.md#d-33-完了の判定と通知) | [U-10](ui/content.md#u-10-図と数式のエラー)、[U-13](ui/content.md#u-13-描画中と描画し直すときの表示) | 単体テストの対象外 |
| [F-08](requirements/sync.md#f-08-同期対象と開始条件) | 同期対象と開始条件 | [D-07](design/development.md#d-07-整形静的解析github-actions)、[D-08](design/sync.md#d-08-mvksync-のコマンド)、[D-09](design/sync.md#d-09-同期の処理の順序と作業用フォルダー)、[D-10](design/sync.md#d-10-リリースの確認とソースの取得) | [U-14](ui/tools.md#u-14-mvksync-の端末の表示) | [T-01](testing/unit-sync.md#t-01-引数とフォルダーの誤りでは通信も書き込みもせずに中止する)、[T-04](testing/unit-sync.md#t-04-公開済みのリリースだけを認める)、[T-17](testing/unit-sync.md#t-17-一覧の版の範囲をsemver-の順序で判断する)、[T-27](testing/unit-sync.md#t-27-正式版とプレリリースのどちらも指定した版だけから生成する) |
| [F-09](requirements/sync.md#f-09-同期結果の反映と一時ファイルの削除) | 同期結果の反映と一時ファイルの削除 | [D-09](design/sync.md#d-09-同期の処理の順序と作業用フォルダー)、[D-15](design/sync.md#d-15-生成物の入れ替えと復旧)、[D-16](design/sync.md#d-16-失敗の案内と中断)、[D-17](design/sync.md#d-17-同期元のタグの記録と生成の再現性) | [U-14](ui/tools.md#u-14-mvksync-の端末の表示) | [T-26](testing/unit-sync.md#t-26-成功すると4つの対象を更新し一時ファイルを残さない)、[T-27](testing/unit-sync.md#t-27-正式版とプレリリースのどちらも指定した版だけから生成する)、[T-28](testing/unit-sync.md#t-28-どの段階で失敗しても既存の内容を変えずに片付ける)、[T-29](testing/unit-sync.md#t-29-中断すると失敗として片付ける)、[T-30](testing/unit-sync.md#t-30-端末からの中断の合図を受け取る)、[T-31](testing/unit-sync.md#t-31-入れ替えのどこで止まっても元の内容に戻せる)、[T-32](testing/unit-sync.md#t-32-前回の強制終了から復旧した後に今回の失敗を扱う)、[T-33](testing/unit-sync.md#t-33-元に戻せない場合は元の内容を消さない)、[T-34](testing/unit-sync.md#t-34-残った一時ファイルは次の結果に影響しない)、[T-35](testing/unit-sync.md#t-35-同時に2つの同期を実行しない)、[T-36](testing/unit-sync.md#t-36-一時ファイルを削除できないときは場所を知らせる) |
| [F-10](requirements/sync.md#f-10-同期失敗時の案内と再実行) | 同期失敗時の案内と再実行 | [D-08](design/sync.md#d-08-mvksync-のコマンド)、[D-09](design/sync.md#d-09-同期の処理の順序と作業用フォルダー)、[D-10](design/sync.md#d-10-リリースの確認とソースの取得)、[D-11](design/sync.md#d-11-表示設定への対応の確認)、[D-13](design/sync.md#d-13-go-のパッケージのバージョン)、[D-14](design/sync.md#d-14-生成結果の確認)、[D-15](design/sync.md#d-15-生成物の入れ替えと復旧)、[D-16](design/sync.md#d-16-失敗の案内と中断)、[D-38](design/about.md#d-38-ライセンスの走査) | [U-14](ui/tools.md#u-14-mvksync-の端末の表示) | [T-01](testing/unit-sync.md#t-01-引数とフォルダーの誤りでは通信も書き込みもせずに中止する)、[T-02](testing/unit-sync.md#t-02-結果に応じた終了コードと出力先を使う)、[T-04](testing/unit-sync.md#t-04-公開済みのリリースだけを認める)、[T-07](testing/unit-sync.md#t-07-応答のない通信を決めた時間で打ち切る)、[T-08](testing/unit-sync.md#t-08-失敗しても自動では再試行しない)、[T-10](testing/unit-sync.md#t-10-壊れたアーカイブと危険なアーカイブを拒む)、[T-11](testing/unit-sync.md#t-11-対応していない設定名をすべて集めて中止する)、[T-14](testing/unit-sync.md#t-14-設定の構造を読めない場合は不足ではなく生成の失敗とする)、[T-16](testing/unit-sync.md#t-16-一覧と合わない同期元では失敗する)、[T-20](testing/unit-sync.md#t-20-条件に合わない依存関係では失敗する)、[T-28](testing/unit-sync.md#t-28-どの段階で失敗しても既存の内容を変えずに片付ける)、[T-29](testing/unit-sync.md#t-29-中断すると失敗として片付ける)、[T-33](testing/unit-sync.md#t-33-元に戻せない場合は元の内容を消さない)、[T-35](testing/unit-sync.md#t-35-同時に2つの同期を実行しない)、[T-36](testing/unit-sync.md#t-36-一時ファイルを削除できないときは場所を知らせる)、[T-37](testing/unit-sync.md#t-37-失敗の原因ごとに決めた4つの内容を表示する)、[T-38](testing/unit-sync.md#t-38-予想しない失敗も同じ形で案内する)、[T-94](testing/unit-about.md#t-94-問題をすべて集めてから同期を失敗にする) |
| [F-11](requirements/rendering.md#f-11-利用アプリへの提供形式) | 利用アプリへの提供形式 | [D-12](design/sync.md#d-12-取り込みの一覧とファイルの生成)、[D-14](design/sync.md#d-14-生成結果の確認)、[D-18](design/library.md#d-18-生成ライブラリの構成)、[D-19](design/library.md#d-19-go-の-api)、[D-26](design/library.md#d-26-同梱ファイルの配信と-csp)、[D-27](design/frontend.md#d-27-javascript-の-api) | [U-03](ui/content.md#u-03-フォント) | [T-15](testing/unit-sync.md#t-15-一覧の4つの種類どおりにファイルを作る)、[T-21](testing/unit-sync.md#t-21-入れ替える前に生成結果の問題をすべての条件で見つける)、[T-50](testing/unit-library.md#t-50-結果に依頼の識別子とjson-に変換できる値を入れる)、[T-53](testing/unit-library.md#t-53-本文の-html-にcss-と-javascript-を埋め込まない)、[T-78](testing/unit-library.md#t-78-ライブラリの-url-だけを処理しほかは利用アプリに渡す)、[T-79](testing/unit-library.md#t-79-同梱のファイルをすべて正しい種類で配信する)、[T-81](testing/unit-library.md#t-81-同梱のファイルに不足がなく独立したフォントは-katex-だけである) |
| [F-12](requirements/rendering.md#f-12-github-view-と個別設定の優先順位) | GitHub view と個別設定の優先順位 | [D-20](design/library.md#d-20-表示設定の検証と既定値)、[D-29](design/frontend.md#d-29-本文の組み込みと後処理)、[D-30](design/frontend.md#d-30-図と数式の描画) | [U-04](ui/content.md#u-04-github-view)、[U-05](ui/content.md#u-05-front-matter)、[U-07](ui/content.md#u-07-数式) | [T-43](testing/unit-library.md#t-43-使える値をすべて受け取りほかの項目を変えない) |
| [F-13](requirements/notification.md#f-13-通知の順序と描画依頼の打ち切り) | 通知の順序と描画依頼の打ち切り | [D-19](design/library.md#d-19-go-の-api)、[D-27](design/frontend.md#d-27-javascript-の-api)、[D-28](design/frontend.md#d-28-iframe-の作成と再利用)、[D-32](design/frontend.md#d-32-エラーの検出と通知)、[D-33](design/frontend.md#d-33-完了の判定と通知)、[D-34](design/frontend.md#d-34-描画依頼の打ち切り) | [U-13](ui/content.md#u-13-描画中と描画し直すときの表示) | [T-50](testing/unit-library.md#t-50-結果に依頼の識別子とjson-に変換できる値を入れる) |
| [F-14](requirements/rendering.md#f-14-ローカル画像の表示) | ローカル画像の表示 | [D-19](design/library.md#d-19-go-の-api)、[D-24](design/library.md#d-24-画像の読み込みの判定)、[D-25](design/library.md#d-25-ローカル画像の配信)、[D-29](design/frontend.md#d-29-本文の組み込みと後処理)、[D-31](design/frontend.md#d-31-図の中の外部の画像)、[D-32](design/frontend.md#d-32-エラーの検出と通知) | [U-11](ui/content.md#u-11-読めない画像と許可のない画像) | [T-47](testing/unit-library.md#t-47-設定と許可を次の依頼やほかの-kit-に引き継がない)、[T-49](testing/unit-library.md#t-49-基準フォルダーの誤りを種類に応じて扱う)、[T-62](testing/unit-library.md#t-62-基準フォルダーの中の画像をどの書き方でも読み込む)、[T-63](testing/unit-library.md#t-63-読み込まない画像を枠に置き換え理由に合うコードを付ける)、[T-64](testing/unit-library.md#t-64-複数の理由に当たる画像は決めた順序で判定する)、[T-65](testing/unit-library.md#t-65-許可があるときだけ基準フォルダーの外の画像を読み込む)、[T-66](testing/unit-library.md#t-66-共有フォルダーのパスは許可があっても読み込まない)、[T-67](testing/unit-library.md#t-67-windows-の絶対パスの書き方をローカルの画像として扱う)、[T-68](testing/unit-library.md#t-68-たどり続けるリンクと共有フォルダーへのリンクで止まる)、[T-69](testing/unit-library.md#t-69-基準フォルダーが共有フォルダーの場合だけその中の画像を読み込むwindows)、[T-70](testing/unit-library.md#t-70-画像ではないファイルの内容を渡さない)、[T-71](testing/unit-library.md#t-71-picture-は読み込めない候補だけを除く)、[T-72](testing/unit-library.md#t-72-除いた画像の-url-と内部の目印を-html-に残さない)、[T-74](testing/unit-library.md#t-74-署名の合わない画像の要求を拒む)、[T-75](testing/unit-library.md#t-75-配信のときに場所をもう一度調べる)、[T-76](testing/unit-library.md#t-76-画像を書き換えるとurl-が変わる)、[T-77](testing/unit-library.md#t-77-画像の応答に形式に合うヘッダーを付ける) |
| [F-15](requirements/rendering.md#f-15-リンクを押したときの動作) | リンクを押したときの動作 | [D-22](design/library.md#d-22-html-への変換)、[D-27](design/frontend.md#d-27-javascript-の-api)、[D-29](design/frontend.md#d-29-本文の組み込みと後処理)、[D-35](design/frontend.md#d-35-リンク) | [U-09](ui/content.md#u-09-スクロールリンクフォーカス) | [T-55](testing/unit-library.md#t-55-本文に書かれた内部用の目印を信用しない)、[T-61](testing/unit-library.md#t-61-本文に書かれたとおりのリンク先を残す) |
| [F-16](requirements/rendering.md#f-16-外部の画像の読み込み許可) | 外部の画像の読み込み許可 | [D-19](design/library.md#d-19-go-の-api)、[D-24](design/library.md#d-24-画像の読み込みの判定)、[D-26](design/library.md#d-26-同梱ファイルの配信と-csp)、[D-28](design/frontend.md#d-28-iframe-の作成と再利用)、[D-31](design/frontend.md#d-31-図の中の外部の画像)、[D-32](design/frontend.md#d-32-エラーの検出と通知) | [U-11](ui/content.md#u-11-読めない画像と許可のない画像)、[U-12](ui/content.md#u-12-図の中の読み込まなかった画像) | [T-47](testing/unit-library.md#t-47-設定と許可を次の依頼やほかの-kit-に引き継がない)、[T-63](testing/unit-library.md#t-63-読み込まない画像を枠に置き換え理由に合うコードを付ける)、[T-71](testing/unit-library.md#t-71-picture-は読み込めない候補だけを除く)、[T-72](testing/unit-library.md#t-72-除いた画像の-url-と内部の目印を-html-に残さない)、[T-73](testing/unit-library.md#t-73-許可があるときだけ外部の画像の-url-を残す)、[T-80](testing/unit-library.md#t-80-iframe-の中身に許可に合う-csp-を付ける) |
| [F-17](requirements/about.md#f-17-about-api) | About API | [D-06](design/development.md#d-06-自動テストのツールと構成)、[D-37](design/about.md#d-37-about-api) | [U-16](ui/tools.md#u-16-確認用アプリの-about) | [T-82](testing/unit-about.md#t-82-描画する前でも6項目を取得できる)、[T-83](testing/unit-about.md#t-83-実行ファイルだけを置いた環境でabout-api-と描画を使える) |
| [F-18](requirements/about.md#f-18-third-party-ライセンスファイルの作成) | Third-party ライセンスファイルの作成 | [D-07](design/development.md#d-07-整形静的解析github-actions)、[D-13](design/sync.md#d-13-go-のパッケージのバージョン)、[D-18](design/library.md#d-18-生成ライブラリの構成)、[D-38](design/about.md#d-38-ライセンスの走査)、[D-39](design/about.md#d-39-third-party-licensestxt-の形式) | [U-14](ui/tools.md#u-14-mvksync-の端末の表示) | [T-39](testing/unit-sync.md#t-39-成功したときに続けて行うことを表示する)、[T-84](testing/unit-about.md#t-84-文書からライセンスの種類を決める)、[T-85](testing/unit-about.md#t-85-複数のライセンスを適用のしかたに合わせて判断する)、[T-86](testing/unit-about.md#t-86-種類の判定に使う文書と載せるだけの文書を分ける)、[T-87](testing/unit-about.md#t-87-著作権表示の有無を条文の説明と区別して調べる)、[T-88](testing/unit-about.md#t-88-補足の情報は確かめた版にだけ使う)、[T-89](testing/unit-about.md#t-89-生成ライブラリのビルドに使うパッケージだけを対象にする)、[T-90](testing/unit-about.md#t-90-同梱の部品の記載漏れを見つける)、[T-91](testing/unit-about.md#t-91-third_party_notices-を部品の節ごとに読む)、[T-92](testing/unit-about.md#t-92-同期元のプログラムに書かれた部品を実行せずに読む)、[T-93](testing/unit-about.md#t-93-katex-フォントの著作権表示をフォントから読む)、[T-94](testing/unit-about.md#t-94-問題をすべて集めてから同期を失敗にする)、[T-95](testing/unit-about.md#t-95-決めた形式と順序でライセンスファイルを作る)、[T-96](testing/unit-about.md#t-96-同じ文書は1回だけ載せ場所を示す)、[T-97](testing/unit-about.md#t-97-記載した-go-のパッケージが実際の依存関係と一致する)、[T-98](testing/unit-about.md#t-98-記載した部品が同梱のファイルと一致する) |
| [NF-01](requirements/non-functional.md#nf-01-描画結果の一致) | 描画結果の一致 | [D-06](design/development.md#d-06-自動テストのツールと構成)、[D-12](design/sync.md#d-12-取り込みの一覧とファイルの生成)、[D-13](design/sync.md#d-13-go-のパッケージのバージョン)、[D-29](design/frontend.md#d-29-本文の組み込みと後処理)、[D-30](design/frontend.md#d-30-図と数式の描画) | [U-01](ui/content.md#u-01-表示領域と本文の配置)、[U-02](ui/content.md#u-02-テーマと配色)、[U-03](ui/content.md#u-03-フォント)、[U-04](ui/content.md#u-04-github-view)、[U-05](ui/content.md#u-05-front-matter)、[U-06](ui/content.md#u-06-図)、[U-07](ui/content.md#u-07-数式)、[U-08](ui/content.md#u-08-表示しない操作部品と残す操作)、[U-09](ui/content.md#u-09-スクロールリンクフォーカス)、[U-10](ui/content.md#u-10-図と数式のエラー)、[U-11](ui/content.md#u-11-読めない画像と許可のない画像) | [T-19](testing/unit-sync.md#t-19-同期元と同じバージョンのパッケージだけを残す)、[T-60](testing/unit-library.md#t-60-行番号を足しても同期元が取り除く画像を残さない) |
| [NF-02](requirements/non-functional.md#nf-02-対応-os) | 対応 OS | [D-06](design/development.md#d-06-自動テストのツールと構成)、[D-07](design/development.md#d-07-整形静的解析github-actions)、[D-14](design/sync.md#d-14-生成結果の確認)、[D-21](design/library.md#d-21-os-のテーマの判定) | [U-03](ui/content.md#u-03-フォント) | [T-21](testing/unit-sync.md#t-21-入れ替える前に生成結果の問題をすべての条件で見つける)、[T-44](testing/unit-library.md#t-44-テーマを省略すると描画依頼のたびに-os-の設定を調べるmacoslinux)、[T-45](testing/unit-library.md#t-45-テーマを省略するとwindows-の設定に従う) |
| [NF-03](requirements/non-functional.md#nf-03-対応フレームワーク) | 対応フレームワーク | [D-02](design/development.md#d-02-ディレクトリ構成とモジュール)、[D-06](design/development.md#d-06-自動テストのツールと構成)、[D-13](design/sync.md#d-13-go-のパッケージのバージョン)、[D-18](design/library.md#d-18-生成ライブラリの構成)、[D-19](design/library.md#d-19-go-の-api)、[D-27](design/frontend.md#d-27-javascript-の-api) | [U-15](ui/tools.md#u-15-確認用アプリの画面) | [T-20](testing/unit-sync.md#t-20-条件に合わない依存関係では失敗する)、[T-40](testing/unit-sync.md#t-40-生成ライブラリが手で編集されていない)、[T-78](testing/unit-library.md#t-78-ライブラリの-url-だけを処理しほかは利用アプリに渡す)、[T-97](testing/unit-about.md#t-97-記載した-go-のパッケージが実際の依存関係と一致する) |
| [NF-04](requirements/non-functional.md#nf-04-安全性と外部通信) | 安全性と外部通信 | [D-06](design/development.md#d-06-自動テストのツールと構成)、[D-22](design/library.md#d-22-html-への変換)、[D-24](design/library.md#d-24-画像の読み込みの判定)、[D-25](design/library.md#d-25-ローカル画像の配信)、[D-26](design/library.md#d-26-同梱ファイルの配信と-csp)、[D-28](design/frontend.md#d-28-iframe-の作成と再利用)、[D-31](design/frontend.md#d-31-図の中の外部の画像)、[D-35](design/frontend.md#d-35-リンク) | [U-11](ui/content.md#u-11-読めない画像と許可のない画像)、[U-12](ui/content.md#u-12-図の中の読み込まなかった画像) | [T-54](testing/unit-library.md#t-54-危険な内容を取り除く)、[T-55](testing/unit-library.md#t-55-本文に書かれた内部用の目印を信用しない)、[T-57](testing/unit-library.md#t-57-plantuml-の取り込みの指定を拒む)、[T-66](testing/unit-library.md#t-66-共有フォルダーのパスは許可があっても読み込まない)、[T-68](testing/unit-library.md#t-68-たどり続けるリンクと共有フォルダーへのリンクで止まる)、[T-70](testing/unit-library.md#t-70-画像ではないファイルの内容を渡さない)、[T-72](testing/unit-library.md#t-72-除いた画像の-url-と内部の目印を-html-に残さない)、[T-74](testing/unit-library.md#t-74-署名の合わない画像の要求を拒む)、[T-75](testing/unit-library.md#t-75-配信のときに場所をもう一度調べる)、[T-77](testing/unit-library.md#t-77-画像の応答に形式に合うヘッダーを付ける)、[T-80](testing/unit-library.md#t-80-iframe-の中身に許可に合う-csp-を付ける) |
| [NF-05](requirements/non-functional.md#nf-05-利用アプリの画面への影響) | 利用アプリの画面への影響 | [D-27](design/frontend.md#d-27-javascript-の-api)、[D-28](design/frontend.md#d-28-iframe-の作成と再利用)、[D-36](design/frontend.md#d-36-キー操作の伝達) | [U-01](ui/content.md#u-01-表示領域と本文の配置)、[U-02](ui/content.md#u-02-テーマと配色) | 単体テストの対象外 |
| [NF-06](requirements/non-functional.md#nf-06-生成の再現性) | 生成の再現性 | [D-02](design/development.md#d-02-ディレクトリ構成とモジュール)、[D-09](design/sync.md#d-09-同期の処理の順序と作業用フォルダー)、[D-13](design/sync.md#d-13-go-のパッケージのバージョン)、[D-14](design/sync.md#d-14-生成結果の確認)、[D-17](design/sync.md#d-17-同期元のタグの記録と生成の再現性)、[D-39](design/about.md#d-39-third-party-licensestxt-の形式) | — | [T-19](testing/unit-sync.md#t-19-同期元と同じバージョンのパッケージだけを残す)、[T-21](testing/unit-sync.md#t-21-入れ替える前に生成結果の問題をすべての条件で見つける)、[T-23](testing/unit-sync.md#t-23-開発者の環境の設定に影響されない)、[T-24](testing/unit-sync.md#t-24-manifestjson-が生成したファイルと過不足なく一致する)、[T-25](testing/unit-sync.md#t-25-同じタグからはいつどこで実行しても同じ内容を作る)、[T-95](testing/unit-about.md#t-95-決めた形式と順序でライセンスファイルを作る) |
| [NF-07](requirements/non-functional.md#nf-07-ライセンス) | ライセンス | [D-18](design/library.md#d-18-生成ライブラリの構成)、[D-38](design/about.md#d-38-ライセンスの走査)、[D-39](design/about.md#d-39-third-party-licensestxt-の形式) | [U-16](ui/tools.md#u-16-確認用アプリの-about) | [T-84](testing/unit-about.md#t-84-文書からライセンスの種類を決める)、[T-87](testing/unit-about.md#t-87-著作権表示の有無を条文の説明と区別して調べる)、[T-90](testing/unit-about.md#t-90-同梱の部品の記載漏れを見つける)、[T-93](testing/unit-about.md#t-93-katex-フォントの著作権表示をフォントから読む)、[T-98](testing/unit-about.md#t-98-記載した部品が同梱のファイルと一致する)、[T-99](testing/unit-about.md#t-99-フォントのライセンス文書がそろっている) |
| [NF-08](requirements/non-functional.md#nf-08-描画時間) | 描画時間 | [D-06](design/development.md#d-06-自動テストのツールと構成)、[D-28](design/frontend.md#d-28-iframe-の作成と再利用)、[D-30](design/frontend.md#d-30-図と数式の描画)、[D-34](design/frontend.md#d-34-描画依頼の打ち切り) | — | 単体テストの対象外 |
| [NF-09](requirements/non-functional.md#nf-09-go-のバージョンと取り込み方法) | Go のバージョンと取り込み方法 | [D-01](design/development.md#d-01-技術スタック)、[D-02](design/development.md#d-02-ディレクトリ構成とモジュール)、[D-06](design/development.md#d-06-自動テストのツールと構成)、[D-13](design/sync.md#d-13-go-のパッケージのバージョン)、[D-14](design/sync.md#d-14-生成結果の確認)、[D-18](design/library.md#d-18-生成ライブラリの構成) | — | [T-19](testing/unit-sync.md#t-19-同期元と同じバージョンのパッケージだけを残す)、[T-20](testing/unit-sync.md#t-20-条件に合わない依存関係では失敗する)、[T-21](testing/unit-sync.md#t-21-入れ替える前に生成結果の問題をすべての条件で見つける)、[T-97](testing/unit-about.md#t-97-記載した-go-のパッケージが実際の依存関係と一致する) |
| [NF-10](requirements/non-functional.md#nf-10-markview-本体からの独立) | MarkView 本体からの独立 | [D-18](design/library.md#d-18-生成ライブラリの構成)、[D-26](design/library.md#d-26-同梱ファイルの配信と-csp) | — | [T-18](testing/unit-sync.md#t-18-同期元の-import-パスを1つも残さない)、[T-40](testing/unit-sync.md#t-40-生成ライブラリが手で編集されていない)、[T-79](testing/unit-library.md#t-79-同梱のファイルをすべて正しい種類で配信する)、[T-83](testing/unit-about.md#t-83-実行ファイルだけを置いた環境でabout-api-と描画を使える) |

## 実装仕様から要求

| ID | 内容 | 要求、または根拠 |
| --- | --- | --- |
| [D-01](design/development.md#d-01-技術スタック) | 技術スタック | NF-09 |
| [D-02](design/development.md#d-02-ディレクトリ構成とモジュール) | ディレクトリ構成とモジュール | NF-03、NF-06、NF-09 |
| [D-03](design/development.md#d-03-ビルドと作業用のコマンド) | ビルドと作業用のコマンド | ユーザの依頼、Q-64 |
| [D-04](design/development.md#d-04-バージョンの生成と埋め込み) | バージョンの生成と埋め込み | ユーザの依頼、Q-66、Q-76 |
| [D-05](design/development.md#d-05-アプリのアイコン) | アプリのアイコン | ユーザの依頼、Q-65 |
| [D-06](design/development.md#d-06-自動テストのツールと構成) | 自動テストのツールと構成 | F-17、NF-01、NF-02、NF-03、NF-04、NF-08、NF-09 |
| [D-07](design/development.md#d-07-整形静的解析github-actions) | 整形、静的解析、GitHub Actions | F-08、F-18、NF-02 |
| [D-08](design/sync.md#d-08-mvksync-のコマンド) | `mvksync` のコマンド | F-03、F-08、F-10 |
| [D-09](design/sync.md#d-09-同期の処理の順序と作業用フォルダー) | 同期の処理の順序と作業用フォルダー | F-03、F-04、F-08、F-09、F-10、NF-06 |
| [D-10](design/sync.md#d-10-リリースの確認とソースの取得) | リリースの確認とソースの取得 | F-03、F-08、F-10 |
| [D-11](design/sync.md#d-11-表示設定への対応の確認) | 表示設定への対応の確認 | F-01、F-04、F-10 |
| [D-12](design/sync.md#d-12-取り込みの一覧とファイルの生成) | 取り込みの一覧とファイルの生成 | F-04、F-11、NF-01 |
| [D-13](design/sync.md#d-13-go-のパッケージのバージョン) | Go のパッケージのバージョン | F-04、F-10、F-18、NF-01、NF-03、NF-06、NF-09 |
| [D-14](design/sync.md#d-14-生成結果の確認) | 生成結果の確認 | F-04、F-10、F-11、NF-02、NF-06、NF-09 |
| [D-15](design/sync.md#d-15-生成物の入れ替えと復旧) | 生成物の入れ替えと復旧 | F-09、F-10 |
| [D-16](design/sync.md#d-16-失敗の案内と中断) | 失敗の案内と中断 | F-09、F-10 |
| [D-17](design/sync.md#d-17-同期元のタグの記録と生成の再現性) | 同期元のタグの記録と生成の再現性 | F-06、F-09、NF-06 |
| [D-18](design/library.md#d-18-生成ライブラリの構成) | 生成ライブラリの構成 | F-04、F-11、F-18、NF-03、NF-07、NF-09、NF-10 |
| [D-19](design/library.md#d-19-go-の-api) | Go の API | F-01、F-02、F-11、F-13、F-14、F-16、NF-03 |
| [D-20](design/library.md#d-20-表示設定の検証と既定値) | 表示設定の検証と既定値 | F-01、F-12 |
| [D-21](design/library.md#d-21-os-のテーマの判定) | OS のテーマの判定 | F-01、NF-02 |
| [D-22](design/library.md#d-22-html-への変換) | HTML への変換 | F-02、F-15、NF-04 |
| [D-23](design/library.md#d-23-開始行番号) | 開始行番号 | F-05 |
| [D-24](design/library.md#d-24-画像の読み込みの判定) | 画像の読み込みの判定 | F-05、F-14、F-16、NF-04 |
| [D-25](design/library.md#d-25-ローカル画像の配信) | ローカル画像の配信 | F-14、NF-04 |
| [D-26](design/library.md#d-26-同梱ファイルの配信と-csp) | 同梱ファイルの配信と CSP | F-11、F-16、NF-04、NF-10 |
| [D-27](design/frontend.md#d-27-javascript-の-api) | JavaScript の API | F-02、F-05、F-07、F-11、F-13、F-15、NF-03、NF-05 |
| [D-28](design/frontend.md#d-28-iframe-の作成と再利用) | iframe の作成と再利用 | F-02、F-13、F-16、NF-04、NF-05、NF-08 |
| [D-29](design/frontend.md#d-29-本文の組み込みと後処理) | 本文の組み込みと後処理 | F-02、F-05、F-12、F-14、F-15、NF-01 |
| [D-30](design/frontend.md#d-30-図と数式の描画) | 図と数式の描画 | F-02、F-05、F-07、F-12、NF-01、NF-08 |
| [D-31](design/frontend.md#d-31-図の中の外部の画像) | 図の中の外部の画像 | F-05、F-14、F-16、NF-04 |
| [D-32](design/frontend.md#d-32-エラーの検出と通知) | エラーの検出と通知 | F-02、F-05、F-13、F-14、F-16 |
| [D-33](design/frontend.md#d-33-完了の判定と通知) | 完了の判定と通知 | F-07、F-13 |
| [D-34](design/frontend.md#d-34-描画依頼の打ち切り) | 描画依頼の打ち切り | F-13、NF-08 |
| [D-35](design/frontend.md#d-35-リンク) | リンク | F-15、NF-04 |
| [D-36](design/frontend.md#d-36-キー操作の伝達) | キー操作の伝達 | NF-05 |
| [D-37](design/about.md#d-37-about-api) | About API | F-06、F-17 |
| [D-38](design/about.md#d-38-ライセンスの走査) | ライセンスの走査 | F-10、F-18、NF-07 |
| [D-39](design/about.md#d-39-third-party-licensestxt-の形式) | `THIRD-PARTY-LICENSES.txt` の形式 | F-18、NF-06、NF-07 |

## 表示仕様から要求

| ID | 内容 | 要求、または根拠 |
| --- | --- | --- |
| [U-01](ui/content.md#u-01-表示領域と本文の配置) | 表示領域と本文の配置 | F-02、NF-01、NF-05 |
| [U-02](ui/content.md#u-02-テーマと配色) | テーマと配色 | F-01、NF-01、NF-05 |
| [U-03](ui/content.md#u-03-フォント) | フォント | F-02、F-11、NF-01、NF-02 |
| [U-04](ui/content.md#u-04-github-view) | GitHub view | F-01、F-12、NF-01 |
| [U-05](ui/content.md#u-05-front-matter) | Front Matter | F-01、F-05、F-12、NF-01 |
| [U-06](ui/content.md#u-06-図) | 図 | F-01、F-02、NF-01 |
| [U-07](ui/content.md#u-07-数式) | 数式 | F-02、F-12、NF-01 |
| [U-08](ui/content.md#u-08-表示しない操作部品と残す操作) | 表示しない操作部品と、残す操作 | F-02、NF-01 |
| [U-09](ui/content.md#u-09-スクロールリンクフォーカス) | スクロール、リンク、フォーカス | F-02、F-15、NF-01 |
| [U-10](ui/content.md#u-10-図と数式のエラー) | 図と数式のエラー | F-02、F-05、F-07、NF-01 |
| [U-11](ui/content.md#u-11-読めない画像と許可のない画像) | 読めない画像と許可のない画像 | F-05、F-14、F-16、NF-01、NF-04 |
| [U-12](ui/content.md#u-12-図の中の読み込まなかった画像) | 図の中の、読み込まなかった画像 | F-05、F-16、NF-04 |
| [U-13](ui/content.md#u-13-描画中と描画し直すときの表示) | 描画中と、描画し直すときの表示 | F-02、F-07、F-13 |
| [U-14](ui/tools.md#u-14-mvksync-の端末の表示) | `mvksync` の端末の表示 | F-03、F-04、F-06、F-08、F-09、F-10、F-18 |
| [U-15](ui/tools.md#u-15-確認用アプリの画面) | 確認用アプリの画面 | NF-03 |
| [U-16](ui/tools.md#u-16-確認用アプリの-about) | 確認用アプリの About | F-06、F-17、NF-07 |

## テスト仕様から要求

| ID | 内容 | 要求、または根拠 | 実装仕様、表示仕様 |
| --- | --- | --- | --- |
| [T-01](testing/unit-sync.md#t-01-引数とフォルダーの誤りでは通信も書き込みもせずに中止する) | 引数とフォルダーの誤りでは、通信も書き込みもせずに中止する | F-03、F-08、F-10 | D-08、D-09、U-14 |
| [T-02](testing/unit-sync.md#t-02-結果に応じた終了コードと出力先を使う) | 結果に応じた終了コードと出力先を使う | F-10 | D-08、U-14 |
| [T-03](testing/unit-sync.md#t-03--version-ではバージョンの1行だけを表示する) | `-version` では、バージョンの1行だけを表示する | Q-66、Q-76 | D-04、D-08、U-14 |
| [T-04](testing/unit-sync.md#t-04-公開済みのリリースだけを認める) | 公開済みのリリースだけを認める | F-03、F-08、F-10 | D-10 |
| [T-05](testing/unit-sync.md#t-05-決めた接続先だけに指定したタグのまま要求する) | 決めた接続先だけに、指定したタグのまま要求する | F-03 | D-10 |
| [T-06](testing/unit-sync.md#t-06-github_token-は-github-api-にだけ送りどこにも表示しない) | `GITHUB_TOKEN` は GitHub API にだけ送り、どこにも表示しない | F-03 | D-10 |
| [T-07](testing/unit-sync.md#t-07-応答のない通信を決めた時間で打ち切る) | 応答のない通信を、決めた時間で打ち切る | F-10 | D-10 |
| [T-08](testing/unit-sync.md#t-08-失敗しても自動では再試行しない) | 失敗しても、自動では再試行しない | F-10 | D-10、D-16 |
| [T-09](testing/unit-sync.md#t-09-ソースアーカイブを内容を変えずに展開する) | ソースアーカイブを、内容を変えずに展開する | F-03 | D-10 |
| [T-10](testing/unit-sync.md#t-10-壊れたアーカイブと危険なアーカイブを拒む) | 壊れたアーカイブと、危険なアーカイブを拒む | F-10 | D-10 |
| [T-11](testing/unit-sync.md#t-11-対応していない設定名をすべて集めて中止する) | 対応していない設定名を、すべて集めて中止する | F-01、F-04、F-10 | D-11 |
| [T-12](testing/unit-sync.md#t-12-statejs-のキーをコメントや入れ子と取り違えない) | `state.js` のキーを、コメントや入れ子と取り違えない | F-04 | D-11 |
| [T-13](testing/unit-sync.md#t-13-使える値と既定値を同期元から読み取る) | 使える値と既定値を、同期元から読み取る | F-01、F-04 | D-11、D-20 |
| [T-14](testing/unit-sync.md#t-14-設定の構造を読めない場合は不足ではなく生成の失敗とする) | 設定の構造を読めない場合は、不足ではなく生成の失敗とする | F-04、F-10 | D-11 |
| [T-15](testing/unit-sync.md#t-15-一覧の4つの種類どおりにファイルを作る) | 一覧の4つの種類どおりにファイルを作る | F-04、F-11 | D-12、D-17 |
| [T-16](testing/unit-sync.md#t-16-一覧と合わない同期元では失敗する) | 一覧と合わない同期元では失敗する | F-04、F-10 | D-12、D-14 |
| [T-17](testing/unit-sync.md#t-17-一覧の版の範囲をsemver-の順序で判断する) | 一覧の版の範囲を、SemVer の順序で判断する | F-04、F-08 | D-12 |
| [T-18](testing/unit-sync.md#t-18-同期元の-import-パスを1つも残さない) | 同期元の import パスを1つも残さない | F-04、NF-10 | D-12 |
| [T-19](testing/unit-sync.md#t-19-同期元と同じバージョンのパッケージだけを残す) | 同期元と同じバージョンのパッケージだけを残す | F-04、NF-01、NF-06、NF-09 | D-13 |
| [T-20](testing/unit-sync.md#t-20-条件に合わない依存関係では失敗する) | 条件に合わない依存関係では失敗する | F-10、NF-03、NF-09 | D-13 |
| [T-21](testing/unit-sync.md#t-21-入れ替える前に生成結果の問題をすべての条件で見つける) | 入れ替える前に、生成結果の問題をすべての条件で見つける | F-04、F-11、NF-02、NF-06、NF-09 | D-14、D-18 |
| [T-22](testing/unit-sync.md#t-22-取得したソースのプログラムを実行しない) | 取得したソースのプログラムを実行しない | 実装仕様 D-09 の決まり | D-09、D-38 |
| [T-23](testing/unit-sync.md#t-23-開発者の環境の設定に影響されない) | 開発者の環境の設定に影響されない | NF-06 | D-09 |
| [T-24](testing/unit-sync.md#t-24-manifestjson-が生成したファイルと過不足なく一致する) | `manifest.json` が、生成したファイルと過不足なく一致する | F-04、F-06、NF-06 | D-17 |
| [T-25](testing/unit-sync.md#t-25-同じタグからはいつどこで実行しても同じ内容を作る) | 同じタグからは、いつ、どこで実行しても同じ内容を作る | NF-06 | D-17、D-39 |
| [T-26](testing/unit-sync.md#t-26-成功すると4つの対象を更新し一時ファイルを残さない) | 成功すると4つの対象を更新し、一時ファイルを残さない | F-04、F-09 | D-09、D-15 |
| [T-27](testing/unit-sync.md#t-27-正式版とプレリリースのどちらも指定した版だけから生成する) | 正式版とプレリリースのどちらも、指定した版だけから生成する | F-06、F-08、F-09 | D-10、D-17 |
| [T-28](testing/unit-sync.md#t-28-どの段階で失敗しても既存の内容を変えずに片付ける) | どの段階で失敗しても、既存の内容を変えずに片付ける | F-04、F-09、F-10 | D-09、D-15、D-16 |
| [T-29](testing/unit-sync.md#t-29-中断すると失敗として片付ける) | 中断すると、失敗として片付ける | F-09、F-10 | D-15、D-16、U-14 |
| [T-30](testing/unit-sync.md#t-30-端末からの中断の合図を受け取る) | 端末からの中断の合図を受け取る | F-09 | D-16 |
| [T-31](testing/unit-sync.md#t-31-入れ替えのどこで止まっても元の内容に戻せる) | 入れ替えのどこで止まっても、元の内容に戻せる | F-09 | D-15 |
| [T-32](testing/unit-sync.md#t-32-前回の強制終了から復旧した後に今回の失敗を扱う) | 前回の強制終了から復旧した後に、今回の失敗を扱う | F-09 | D-09、D-15、U-14 |
| [T-33](testing/unit-sync.md#t-33-元に戻せない場合は元の内容を消さない) | 元に戻せない場合は、元の内容を消さない | F-09、F-10 | D-15、D-16、U-14 |
| [T-34](testing/unit-sync.md#t-34-残った一時ファイルは次の結果に影響しない) | 残った一時ファイルは、次の結果に影響しない | F-09 | D-09 |
| [T-35](testing/unit-sync.md#t-35-同時に2つの同期を実行しない) | 同時に2つの同期を実行しない | F-09、F-10 | D-09、U-14 |
| [T-36](testing/unit-sync.md#t-36-一時ファイルを削除できないときは場所を知らせる) | 一時ファイルを削除できないときは、場所を知らせる | F-09、F-10 | D-15、D-16、U-14 |
| [T-37](testing/unit-sync.md#t-37-失敗の原因ごとに決めた4つの内容を表示する) | 失敗の原因ごとに、決めた4つの内容を表示する | F-10 | D-16、U-14 |
| [T-38](testing/unit-sync.md#t-38-予想しない失敗も同じ形で案内する) | 予想しない失敗も、同じ形で案内する | F-10 | D-16 |
| [T-39](testing/unit-sync.md#t-39-成功したときに続けて行うことを表示する) | 成功したときに、続けて行うことを表示する | F-06、F-18 | D-17、U-14 |
| [T-40](testing/unit-sync.md#t-40-生成ライブラリが手で編集されていない) | 生成ライブラリが、手で編集されていない | F-04、NF-03、NF-10 | D-12、D-17、D-18 |
| [T-41](testing/unit-sync.md#t-41-readmemd-に生成元のタグが書かれている) | `README.md` に、生成元のタグが書かれている | F-06 | D-17 |
| [T-42](testing/unit-library.md#t-42-省略した項目と不正な値の項目だけを既定値にする) | 省略した項目と不正な値の項目だけを、既定値にする | F-01 | D-20 |
| [T-43](testing/unit-library.md#t-43-使える値をすべて受け取りほかの項目を変えない) | 使える値をすべて受け取り、ほかの項目を変えない | F-01、F-12 | D-20 |
| [T-44](testing/unit-library.md#t-44-テーマを省略すると描画依頼のたびに-os-の設定を調べるmacoslinux) | テーマを省略すると、描画依頼のたびに OS の設定を調べる（macOS、Linux） | F-01、NF-02 | D-21 |
| [T-45](testing/unit-library.md#t-45-テーマを省略するとwindows-の設定に従う) | テーマを省略すると、Windows の設定に従う | F-01、NF-02 | D-21 |
| [T-46](testing/unit-library.md#t-46-os-の設定を調べるコマンドが終わらなくても描画を続けるmacoslinux) | OS の設定を調べるコマンドが終わらなくても、描画を続ける（macOS、Linux） | F-01 | D-21 |
| [T-47](testing/unit-library.md#t-47-設定と許可を次の依頼やほかの-kit-に引き継がない) | 設定と許可を、次の依頼やほかの `Kit` に引き継がない | F-01、F-14、F-16 | D-19 |
| [T-48](testing/unit-library.md#t-48-同時に呼んでも結果が混ざらない) | 同時に呼んでも、結果が混ざらない | F-01、F-02 | D-19 |
| [T-49](testing/unit-library.md#t-49-基準フォルダーの誤りを種類に応じて扱う) | 基準フォルダーの誤りを、種類に応じて扱う | F-02、F-14 | D-19 |
| [T-50](testing/unit-library.md#t-50-結果に依頼の識別子とjson-に変換できる値を入れる) | 結果に、依頼の識別子と、JSON に変換できる値を入れる | F-11、F-13 | D-19 |
| [T-51](testing/unit-library.md#t-51-gfm-の記法を同期元と同じ構造に変換する) | GFM の記法を、同期元と同じ構造に変換する | F-02 | D-22 |
| [T-52](testing/unit-library.md#t-52-文字コードと改行の違いをそろえる) | 文字コードと改行の違いをそろえる | F-02、F-05 | D-22、D-23 |
| [T-53](testing/unit-library.md#t-53-本文の-html-にcss-と-javascript-を埋め込まない) | 本文の HTML に、CSS と JavaScript を埋め込まない | F-11 | D-19、D-22 |
| [T-54](testing/unit-library.md#t-54-危険な内容を取り除く) | 危険な内容を取り除く | NF-04 | D-22 |
| [T-55](testing/unit-library.md#t-55-本文に書かれた内部用の目印を信用しない) | 本文に書かれた、内部用の目印を信用しない | F-05、F-15、NF-04 | D-22、D-23、D-24、D-35 |
| [T-56](testing/unit-library.md#t-56-本文に含まれる図と数式の種類だけを画面に伝える) | 本文に含まれる図と数式の種類だけを、画面に伝える | F-02 | D-19、D-22 |
| [T-57](testing/unit-library.md#t-57-plantuml-の取り込みの指定を拒む) | PlantUML の取り込みの指定を拒む | NF-04 | D-22 |
| [T-58](testing/unit-library.md#t-58-エラーになりうる箇所に本文の行番号を付ける) | エラーになりうる箇所に、本文の行番号を付ける | F-05 | D-23 |
| [T-59](testing/unit-library.md#t-59-front-matter-のある本文でも渡された本文の行で数える) | Front Matter のある本文でも、渡された本文の行で数える | F-05 | D-23 |
| [T-60](testing/unit-library.md#t-60-行番号を足しても同期元が取り除く画像を残さない) | 行番号を足しても、同期元が取り除く画像を残さない | F-02、NF-01 | D-23 |
| [T-61](testing/unit-library.md#t-61-本文に書かれたとおりのリンク先を残す) | 本文に書かれたとおりのリンク先を残す | F-15 | D-22、D-35 |
| [T-62](testing/unit-library.md#t-62-基準フォルダーの中の画像をどの書き方でも読み込む) | 基準フォルダーの中の画像を、どの書き方でも読み込む | F-14 | D-24、D-25 |
| [T-63](testing/unit-library.md#t-63-読み込まない画像を枠に置き換え理由に合うコードを付ける) | 読み込まない画像を枠に置き換え、理由に合うコードを付ける | F-05、F-14、F-16 | D-24、D-32、U-11 |
| [T-64](testing/unit-library.md#t-64-複数の理由に当たる画像は決めた順序で判定する) | 複数の理由に当たる画像は、決めた順序で判定する | F-05、F-14 | D-24 |
| [T-65](testing/unit-library.md#t-65-許可があるときだけ基準フォルダーの外の画像を読み込む) | 許可があるときだけ、基準フォルダーの外の画像を読み込む | F-14 | D-24 |
| [T-66](testing/unit-library.md#t-66-共有フォルダーのパスは許可があっても読み込まない) | 共有フォルダーのパスは、許可があっても読み込まない | F-14、NF-04 | D-24 |
| [T-67](testing/unit-library.md#t-67-windows-の絶対パスの書き方をローカルの画像として扱う) | Windows の絶対パスの書き方を、ローカルの画像として扱う | F-14 | D-24 |
| [T-68](testing/unit-library.md#t-68-たどり続けるリンクと共有フォルダーへのリンクで止まる) | たどり続けるリンクと、共有フォルダーへのリンクで止まる | F-14、NF-04 | D-24 |
| [T-69](testing/unit-library.md#t-69-基準フォルダーが共有フォルダーの場合だけその中の画像を読み込むwindows) | 基準フォルダーが共有フォルダーの場合だけ、その中の画像を読み込む（Windows） | F-14 | D-24 |
| [T-70](testing/unit-library.md#t-70-画像ではないファイルの内容を渡さない) | 画像ではないファイルの内容を渡さない | F-14、NF-04 | D-24、D-25 |
| [T-71](testing/unit-library.md#t-71-picture-は読み込めない候補だけを除く) | `<picture>` は、読み込めない候補だけを除く | F-05、F-14、F-16 | D-24、U-11 |
| [T-72](testing/unit-library.md#t-72-除いた画像の-url-と内部の目印を-html-に残さない) | 除いた画像の URL と、内部の目印を HTML に残さない | F-14、F-16、NF-04 | D-22、D-24 |
| [T-73](testing/unit-library.md#t-73-許可があるときだけ外部の画像の-url-を残す) | 許可があるときだけ、外部の画像の URL を残す | F-16 | D-19、D-24、D-26 |
| [T-74](testing/unit-library.md#t-74-署名の合わない画像の要求を拒む) | 署名の合わない画像の要求を拒む | F-14、NF-04 | D-25 |
| [T-75](testing/unit-library.md#t-75-配信のときに場所をもう一度調べる) | 配信のときに、場所をもう一度調べる | F-14、NF-04 | D-25 |
| [T-76](testing/unit-library.md#t-76-画像を書き換えるとurl-が変わる) | 画像を書き換えると、URL が変わる | F-14 | D-25 |
| [T-77](testing/unit-library.md#t-77-画像の応答に形式に合うヘッダーを付ける) | 画像の応答に、形式に合うヘッダーを付ける | F-14、NF-04 | D-25 |
| [T-78](testing/unit-library.md#t-78-ライブラリの-url-だけを処理しほかは利用アプリに渡す) | ライブラリの URL だけを処理し、ほかは利用アプリに渡す | F-11、NF-03 | D-19、D-26 |
| [T-79](testing/unit-library.md#t-79-同梱のファイルをすべて正しい種類で配信する) | 同梱のファイルを、すべて正しい種類で配信する | F-11、NF-10 | D-26 |
| [T-80](testing/unit-library.md#t-80-iframe-の中身に許可に合う-csp-を付ける) | iframe の中身に、許可に合う CSP を付ける | F-16、NF-04 | D-26 |
| [T-81](testing/unit-library.md#t-81-同梱のファイルに不足がなく独立したフォントは-katex-だけである) | 同梱のファイルに不足がなく、独立したフォントは KaTeX だけである | F-11 | D-14、D-18、D-19 |
| [T-82](testing/unit-about.md#t-82-描画する前でも6項目を取得できる) | 描画する前でも、6項目を取得できる | F-06、F-17 | D-17、D-37 |
| [T-83](testing/unit-about.md#t-83-実行ファイルだけを置いた環境でabout-api-と描画を使える) | 実行ファイルだけを置いた環境で、About API と描画を使える | F-17、NF-10 | D-18、D-37 |
| [T-84](testing/unit-about.md#t-84-文書からライセンスの種類を決める) | 文書からライセンスの種類を決める | F-18、NF-07 | D-38 |
| [T-85](testing/unit-about.md#t-85-複数のライセンスを適用のしかたに合わせて判断する) | 複数のライセンスを、適用のしかたに合わせて判断する | F-18 | D-38 |
| [T-86](testing/unit-about.md#t-86-種類の判定に使う文書と載せるだけの文書を分ける) | 種類の判定に使う文書と、載せるだけの文書を分ける | F-18 | D-38 |
| [T-87](testing/unit-about.md#t-87-著作権表示の有無を条文の説明と区別して調べる) | 著作権表示の有無を、条文の説明と区別して調べる | F-18、NF-07 | D-38 |
| [T-88](testing/unit-about.md#t-88-補足の情報は確かめた版にだけ使う) | 補足の情報は、確かめた版にだけ使う | F-18 | D-38 |
| [T-89](testing/unit-about.md#t-89-生成ライブラリのビルドに使うパッケージだけを対象にする) | 生成ライブラリのビルドに使うパッケージだけを対象にする | F-18 | D-13、D-38 |
| [T-90](testing/unit-about.md#t-90-同梱の部品の記載漏れを見つける) | 同梱の部品の記載漏れを見つける | F-18、NF-07 | D-38 |
| [T-91](testing/unit-about.md#t-91-third_party_notices-を部品の節ごとに読む) | `THIRD_PARTY_NOTICES` を、部品の節ごとに読む | F-18 | D-38 |
| [T-92](testing/unit-about.md#t-92-同期元のプログラムに書かれた部品を実行せずに読む) | 同期元のプログラムに書かれた部品を、実行せずに読む | F-18 | D-38 |
| [T-93](testing/unit-about.md#t-93-katex-フォントの著作権表示をフォントから読む) | KaTeX フォントの著作権表示を、フォントから読む | F-18、NF-07 | D-38 |
| [T-94](testing/unit-about.md#t-94-問題をすべて集めてから同期を失敗にする) | 問題をすべて集めてから、同期を失敗にする | F-10、F-18 | D-16、D-38 |
| [T-95](testing/unit-about.md#t-95-決めた形式と順序でライセンスファイルを作る) | 決めた形式と順序で、ライセンスファイルを作る | F-18、NF-06 | D-39 |
| [T-96](testing/unit-about.md#t-96-同じ文書は1回だけ載せ場所を示す) | 同じ文書は1回だけ載せ、場所を示す | F-18 | D-39 |
| [T-97](testing/unit-about.md#t-97-記載した-go-のパッケージが実際の依存関係と一致する) | 記載した Go のパッケージが、実際の依存関係と一致する | F-04、F-18、NF-03、NF-09 | D-07、D-13、D-38 |
| [T-98](testing/unit-about.md#t-98-記載した部品が同梱のファイルと一致する) | 記載した部品が、同梱のファイルと一致する | F-18、NF-07 | D-38、D-39 |
| [T-99](testing/unit-about.md#t-99-フォントのライセンス文書がそろっている) | フォントのライセンス文書がそろっている | NF-07 | D-38、D-39 |
| [T-100](testing/unit-about.md#t-100-git-の状態から埋め込むバージョンを決める) | Git の状態から、埋め込むバージョンを決める | Q-66、Q-76 | D-04 |
| [T-101](testing/unit-about.md#t-101-windows-のプロパティの版を数字だけにする) | Windows のプロパティの版を、数字だけにする | Q-66 | D-04 |
