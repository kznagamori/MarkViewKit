# ID 対応表

[全仕様書の索引](README.md)

要求仕様書の各項目を、どの実装仕様と表示仕様で実現するかを示す。仕様書の項目を追加、変更、削除したら、この表も更新する。ID の規則は[全仕様書の索引](README.md#id-の規則)に従う。

テスト仕様書（`T-01`〜）は未作成である。作成するときに、要求ごとの対応を加える。

## 要求から実装仕様と表示仕様

表示仕様の「—」は、画面や端末に表示するものがないことを示す。

| 要求 | 内容 | 実装仕様 | 表示仕様 | テスト仕様 |
| --- | --- | --- | --- | --- |
| [F-01](requirements/rendering.md#f-01-表示設定の受け取りと既定値の適用) | 表示設定の受け取りと既定値の適用 | [D-11](design/sync.md#d-11-表示設定への対応の確認)、[D-19](design/library.md#d-19-go-の-api)、[D-20](design/library.md#d-20-表示設定の検証と既定値)、[D-21](design/library.md#d-21-os-のテーマの判定) | [U-02](ui/content.md#u-02-テーマと配色)、[U-04](ui/content.md#u-04-github-view)、[U-05](ui/content.md#u-05-front-matter)、[U-06](ui/content.md#u-06-図) | 未作成 |
| [F-02](requirements/rendering.md#f-02-gfm-の描画) | GFM の描画 | [D-19](design/library.md#d-19-go-の-api)、[D-22](design/library.md#d-22-html-への変換)、[D-27](design/frontend.md#d-27-javascript-の-api)、[D-28](design/frontend.md#d-28-iframe-の作成と再利用)、[D-29](design/frontend.md#d-29-本文の組み込みと後処理)、[D-30](design/frontend.md#d-30-図と数式の描画)、[D-32](design/frontend.md#d-32-エラーの検出と通知) | [U-01](ui/content.md#u-01-表示領域と本文の配置)、[U-03](ui/content.md#u-03-フォント)、[U-06](ui/content.md#u-06-図)、[U-07](ui/content.md#u-07-数式)、[U-08](ui/content.md#u-08-表示しない操作部品と残す操作)、[U-09](ui/content.md#u-09-スクロールリンクフォーカス)、[U-10](ui/content.md#u-10-図と数式のエラー)、[U-13](ui/content.md#u-13-描画中と描画し直すときの表示) | 未作成 |
| [F-03](requirements/sync.md#f-03-リリースのソースコード取得) | リリースのソースコード取得 | [D-08](design/sync.md#d-08-mvksync-のコマンド)、[D-09](design/sync.md#d-09-同期の処理の順序と作業用フォルダー)、[D-10](design/sync.md#d-10-リリースの確認とソースの取得) | [U-14](ui/tools.md#u-14-mvksync-の端末の表示) | 未作成 |
| [F-04](requirements/sync.md#f-04-ライブラリの生成と更新) | ライブラリの生成と更新 | [D-09](design/sync.md#d-09-同期の処理の順序と作業用フォルダー)、[D-11](design/sync.md#d-11-表示設定への対応の確認)、[D-12](design/sync.md#d-12-取り込みの一覧とファイルの生成)、[D-13](design/sync.md#d-13-go-のパッケージのバージョン)、[D-14](design/sync.md#d-14-生成結果の確認)、[D-18](design/library.md#d-18-生成ライブラリの構成) | [U-14](ui/tools.md#u-14-mvksync-の端末の表示) | 未作成 |
| [F-05](requirements/notification.md#f-05-描画エラーの逐次通知) | 描画エラーの逐次通知 | [D-23](design/library.md#d-23-開始行番号)、[D-24](design/library.md#d-24-画像の読み込みの判定)、[D-27](design/frontend.md#d-27-javascript-の-api)、[D-29](design/frontend.md#d-29-本文の組み込みと後処理)、[D-30](design/frontend.md#d-30-図と数式の描画)、[D-31](design/frontend.md#d-31-図の中の外部の画像)、[D-32](design/frontend.md#d-32-エラーの検出と通知) | [U-05](ui/content.md#u-05-front-matter)、[U-10](ui/content.md#u-10-図と数式のエラー)、[U-11](ui/content.md#u-11-読めない画像と許可のない画像)、[U-12](ui/content.md#u-12-図の中の読み込まなかった画像) | 未作成 |
| [F-06](requirements/sync.md#f-06-同期元のリリースタグの記録と確認) | 同期元のリリースタグの記録と確認 | [D-17](design/sync.md#d-17-同期元のタグの記録と生成の再現性)、[D-37](design/about.md#d-37-about-api) | [U-14](ui/tools.md#u-14-mvksync-の端末の表示)、[U-16](ui/tools.md#u-16-確認用アプリの-about) | 未作成 |
| [F-07](requirements/notification.md#f-07-文書全体の描画完了通知) | 文書全体の描画完了通知 | [D-27](design/frontend.md#d-27-javascript-の-api)、[D-30](design/frontend.md#d-30-図と数式の描画)、[D-33](design/frontend.md#d-33-完了の判定と通知) | [U-10](ui/content.md#u-10-図と数式のエラー)、[U-13](ui/content.md#u-13-描画中と描画し直すときの表示) | 未作成 |
| [F-08](requirements/sync.md#f-08-同期対象と開始条件) | 同期対象と開始条件 | [D-07](design/development.md#d-07-整形静的解析github-actions)、[D-08](design/sync.md#d-08-mvksync-のコマンド)、[D-09](design/sync.md#d-09-同期の処理の順序と作業用フォルダー)、[D-10](design/sync.md#d-10-リリースの確認とソースの取得) | [U-14](ui/tools.md#u-14-mvksync-の端末の表示) | 未作成 |
| [F-09](requirements/sync.md#f-09-同期結果の反映と一時ファイルの削除) | 同期結果の反映と一時ファイルの削除 | [D-09](design/sync.md#d-09-同期の処理の順序と作業用フォルダー)、[D-15](design/sync.md#d-15-生成物の入れ替えと復旧)、[D-16](design/sync.md#d-16-失敗の案内と中断)、[D-17](design/sync.md#d-17-同期元のタグの記録と生成の再現性) | [U-14](ui/tools.md#u-14-mvksync-の端末の表示) | 未作成 |
| [F-10](requirements/sync.md#f-10-同期失敗時の案内と再実行) | 同期失敗時の案内と再実行 | [D-08](design/sync.md#d-08-mvksync-のコマンド)、[D-09](design/sync.md#d-09-同期の処理の順序と作業用フォルダー)、[D-10](design/sync.md#d-10-リリースの確認とソースの取得)、[D-11](design/sync.md#d-11-表示設定への対応の確認)、[D-13](design/sync.md#d-13-go-のパッケージのバージョン)、[D-14](design/sync.md#d-14-生成結果の確認)、[D-15](design/sync.md#d-15-生成物の入れ替えと復旧)、[D-16](design/sync.md#d-16-失敗の案内と中断)、[D-38](design/about.md#d-38-ライセンスの走査) | [U-14](ui/tools.md#u-14-mvksync-の端末の表示) | 未作成 |
| [F-11](requirements/rendering.md#f-11-利用アプリへの提供形式) | 利用アプリへの提供形式 | [D-12](design/sync.md#d-12-取り込みの一覧とファイルの生成)、[D-14](design/sync.md#d-14-生成結果の確認)、[D-18](design/library.md#d-18-生成ライブラリの構成)、[D-19](design/library.md#d-19-go-の-api)、[D-26](design/library.md#d-26-同梱ファイルの配信と-csp)、[D-27](design/frontend.md#d-27-javascript-の-api) | [U-03](ui/content.md#u-03-フォント) | 未作成 |
| [F-12](requirements/rendering.md#f-12-github-view-と個別設定の優先順位) | GitHub view と個別設定の優先順位 | [D-20](design/library.md#d-20-表示設定の検証と既定値)、[D-29](design/frontend.md#d-29-本文の組み込みと後処理)、[D-30](design/frontend.md#d-30-図と数式の描画) | [U-04](ui/content.md#u-04-github-view)、[U-05](ui/content.md#u-05-front-matter)、[U-07](ui/content.md#u-07-数式) | 未作成 |
| [F-13](requirements/notification.md#f-13-通知の順序と描画依頼の打ち切り) | 通知の順序と描画依頼の打ち切り | [D-19](design/library.md#d-19-go-の-api)、[D-27](design/frontend.md#d-27-javascript-の-api)、[D-28](design/frontend.md#d-28-iframe-の作成と再利用)、[D-32](design/frontend.md#d-32-エラーの検出と通知)、[D-33](design/frontend.md#d-33-完了の判定と通知)、[D-34](design/frontend.md#d-34-描画依頼の打ち切り) | [U-13](ui/content.md#u-13-描画中と描画し直すときの表示) | 未作成 |
| [F-14](requirements/rendering.md#f-14-ローカル画像の表示) | ローカル画像の表示 | [D-19](design/library.md#d-19-go-の-api)、[D-24](design/library.md#d-24-画像の読み込みの判定)、[D-25](design/library.md#d-25-ローカル画像の配信)、[D-29](design/frontend.md#d-29-本文の組み込みと後処理)、[D-31](design/frontend.md#d-31-図の中の外部の画像)、[D-32](design/frontend.md#d-32-エラーの検出と通知) | [U-11](ui/content.md#u-11-読めない画像と許可のない画像) | 未作成 |
| [F-15](requirements/rendering.md#f-15-リンクを押したときの動作) | リンクを押したときの動作 | [D-22](design/library.md#d-22-html-への変換)、[D-27](design/frontend.md#d-27-javascript-の-api)、[D-29](design/frontend.md#d-29-本文の組み込みと後処理)、[D-35](design/frontend.md#d-35-リンク) | [U-09](ui/content.md#u-09-スクロールリンクフォーカス) | 未作成 |
| [F-16](requirements/rendering.md#f-16-外部の画像の読み込み許可) | 外部の画像の読み込み許可 | [D-19](design/library.md#d-19-go-の-api)、[D-24](design/library.md#d-24-画像の読み込みの判定)、[D-26](design/library.md#d-26-同梱ファイルの配信と-csp)、[D-28](design/frontend.md#d-28-iframe-の作成と再利用)、[D-31](design/frontend.md#d-31-図の中の外部の画像)、[D-32](design/frontend.md#d-32-エラーの検出と通知) | [U-11](ui/content.md#u-11-読めない画像と許可のない画像)、[U-12](ui/content.md#u-12-図の中の読み込まなかった画像) | 未作成 |
| [F-17](requirements/about.md#f-17-about-api) | About API | [D-06](design/development.md#d-06-自動テストのツールと構成)、[D-37](design/about.md#d-37-about-api) | [U-16](ui/tools.md#u-16-確認用アプリの-about) | 未作成 |
| [F-18](requirements/about.md#f-18-third-party-ライセンスファイルの作成) | Third-party ライセンスファイルの作成 | [D-07](design/development.md#d-07-整形静的解析github-actions)、[D-13](design/sync.md#d-13-go-のパッケージのバージョン)、[D-18](design/library.md#d-18-生成ライブラリの構成)、[D-38](design/about.md#d-38-ライセンスの走査)、[D-39](design/about.md#d-39-third-party-licensestxt-の形式) | [U-14](ui/tools.md#u-14-mvksync-の端末の表示) | 未作成 |
| [NF-01](requirements/non-functional.md#nf-01-描画結果の一致) | 描画結果の一致 | [D-06](design/development.md#d-06-自動テストのツールと構成)、[D-12](design/sync.md#d-12-取り込みの一覧とファイルの生成)、[D-13](design/sync.md#d-13-go-のパッケージのバージョン)、[D-29](design/frontend.md#d-29-本文の組み込みと後処理)、[D-30](design/frontend.md#d-30-図と数式の描画) | [U-01](ui/content.md#u-01-表示領域と本文の配置)、[U-02](ui/content.md#u-02-テーマと配色)、[U-03](ui/content.md#u-03-フォント)、[U-04](ui/content.md#u-04-github-view)、[U-05](ui/content.md#u-05-front-matter)、[U-06](ui/content.md#u-06-図)、[U-07](ui/content.md#u-07-数式)、[U-08](ui/content.md#u-08-表示しない操作部品と残す操作)、[U-09](ui/content.md#u-09-スクロールリンクフォーカス)、[U-10](ui/content.md#u-10-図と数式のエラー)、[U-11](ui/content.md#u-11-読めない画像と許可のない画像) | 未作成 |
| [NF-02](requirements/non-functional.md#nf-02-対応-os) | 対応 OS | [D-06](design/development.md#d-06-自動テストのツールと構成)、[D-07](design/development.md#d-07-整形静的解析github-actions)、[D-14](design/sync.md#d-14-生成結果の確認)、[D-21](design/library.md#d-21-os-のテーマの判定) | [U-03](ui/content.md#u-03-フォント) | 未作成 |
| [NF-03](requirements/non-functional.md#nf-03-対応フレームワーク) | 対応フレームワーク | [D-02](design/development.md#d-02-ディレクトリ構成とモジュール)、[D-06](design/development.md#d-06-自動テストのツールと構成)、[D-13](design/sync.md#d-13-go-のパッケージのバージョン)、[D-18](design/library.md#d-18-生成ライブラリの構成)、[D-19](design/library.md#d-19-go-の-api)、[D-27](design/frontend.md#d-27-javascript-の-api) | [U-15](ui/tools.md#u-15-確認用アプリの画面) | 未作成 |
| [NF-04](requirements/non-functional.md#nf-04-安全性と外部通信) | 安全性と外部通信 | [D-06](design/development.md#d-06-自動テストのツールと構成)、[D-22](design/library.md#d-22-html-への変換)、[D-24](design/library.md#d-24-画像の読み込みの判定)、[D-25](design/library.md#d-25-ローカル画像の配信)、[D-26](design/library.md#d-26-同梱ファイルの配信と-csp)、[D-28](design/frontend.md#d-28-iframe-の作成と再利用)、[D-31](design/frontend.md#d-31-図の中の外部の画像)、[D-35](design/frontend.md#d-35-リンク) | [U-11](ui/content.md#u-11-読めない画像と許可のない画像)、[U-12](ui/content.md#u-12-図の中の読み込まなかった画像) | 未作成 |
| [NF-05](requirements/non-functional.md#nf-05-利用アプリの画面への影響) | 利用アプリの画面への影響 | [D-27](design/frontend.md#d-27-javascript-の-api)、[D-28](design/frontend.md#d-28-iframe-の作成と再利用)、[D-36](design/frontend.md#d-36-キー操作の伝達) | [U-01](ui/content.md#u-01-表示領域と本文の配置)、[U-02](ui/content.md#u-02-テーマと配色) | 未作成 |
| [NF-06](requirements/non-functional.md#nf-06-生成の再現性) | 生成の再現性 | [D-02](design/development.md#d-02-ディレクトリ構成とモジュール)、[D-09](design/sync.md#d-09-同期の処理の順序と作業用フォルダー)、[D-13](design/sync.md#d-13-go-のパッケージのバージョン)、[D-14](design/sync.md#d-14-生成結果の確認)、[D-17](design/sync.md#d-17-同期元のタグの記録と生成の再現性)、[D-39](design/about.md#d-39-third-party-licensestxt-の形式) | — | 未作成 |
| [NF-07](requirements/non-functional.md#nf-07-ライセンス) | ライセンス | [D-18](design/library.md#d-18-生成ライブラリの構成)、[D-38](design/about.md#d-38-ライセンスの走査)、[D-39](design/about.md#d-39-third-party-licensestxt-の形式) | [U-16](ui/tools.md#u-16-確認用アプリの-about) | 未作成 |
| [NF-08](requirements/non-functional.md#nf-08-描画時間) | 描画時間 | [D-06](design/development.md#d-06-自動テストのツールと構成)、[D-28](design/frontend.md#d-28-iframe-の作成と再利用)、[D-30](design/frontend.md#d-30-図と数式の描画)、[D-34](design/frontend.md#d-34-描画依頼の打ち切り) | — | 未作成 |
| [NF-09](requirements/non-functional.md#nf-09-go-のバージョンと取り込み方法) | Go のバージョンと取り込み方法 | [D-01](design/development.md#d-01-技術スタック)、[D-02](design/development.md#d-02-ディレクトリ構成とモジュール)、[D-06](design/development.md#d-06-自動テストのツールと構成)、[D-13](design/sync.md#d-13-go-のパッケージのバージョン)、[D-14](design/sync.md#d-14-生成結果の確認)、[D-18](design/library.md#d-18-生成ライブラリの構成) | — | 未作成 |
| [NF-10](requirements/non-functional.md#nf-10-markview-本体からの独立) | MarkView 本体からの独立 | [D-18](design/library.md#d-18-生成ライブラリの構成)、[D-26](design/library.md#d-26-同梱ファイルの配信と-csp) | — | 未作成 |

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
