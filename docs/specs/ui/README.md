# 表示仕様書

[全仕様書の索引](../README.md)

画面や端末に表示するものの見た目と、操作したときの動きを定める。実現方法は[実装仕様書](../design/README.md)、質問と決定は[質問と決定事項の記録](../decisions.md)を参照する。要求仕様書と内容が異なる場合は、要求仕様書を正とする。

## 構成

| 文書 | 内容 |
| --- | --- |
| [content.md](content.md) | 生成ライブラリが表示領域に描く本文 |
| [tools.md](tools.md) | `mvksync` の端末の表示と、確認用アプリの画面 |

## 表示の方針

- 本文の見た目は、同期元のリリースに合わせる。この仕様書に値を書いた箇所も、`v1.2.0` の値の説明であり、別のリリースから生成した場合はそのリリースに従う。
- MarkViewKit が独自に決めるのは、表示領域への置き方、読み込まなかった画像の表示、時間の上限のエラー、端末の表示、確認用アプリだけとする。
- 似た表示は同じ見た目にする。図のエラーは3種類とも同じ形、読めない画像と許可のない画像は同じ枠とする。
- エラーは色だけでは示さず、必ず文字を添える。

## 言語

| 表示するもの | 言語 |
| --- | --- |
| 本文の中のエラーの文 | 英語（同期元と同じ） |
| `mvksync` の端末の表示 | 日本語 |
| 確認用アプリの画面 | 日本語 |

## 表示仕様の一覧

| ID | 項目 | 文書 |
| --- | --- | --- |
| U-01 | 表示領域と本文の配置 | [content.md](content.md#u-01-表示領域と本文の配置) |
| U-02 | テーマと配色 | [content.md](content.md#u-02-テーマと配色) |
| U-03 | フォント | [content.md](content.md#u-03-フォント) |
| U-04 | GitHub view | [content.md](content.md#u-04-github-view) |
| U-05 | Front Matter | [content.md](content.md#u-05-front-matter) |
| U-06 | 図 | [content.md](content.md#u-06-図) |
| U-07 | 数式 | [content.md](content.md#u-07-数式) |
| U-08 | 表示しない操作部品と、残す操作 | [content.md](content.md#u-08-表示しない操作部品と残す操作) |
| U-09 | スクロール、リンク、フォーカス | [content.md](content.md#u-09-スクロールリンクフォーカス) |
| U-10 | 図と数式のエラー | [content.md](content.md#u-10-図と数式のエラー) |
| U-11 | 読めない画像と許可のない画像 | [content.md](content.md#u-11-読めない画像と許可のない画像) |
| U-12 | 図の中の、読み込まなかった画像 | [content.md](content.md#u-12-図の中の読み込まなかった画像) |
| U-13 | 描画中と、描画し直すときの表示 | [content.md](content.md#u-13-描画中と描画し直すときの表示) |
| U-14 | `mvksync` の端末の表示 | [tools.md](tools.md#u-14-mvksync-の端末の表示) |
| U-15 | 確認用アプリの画面 | [tools.md](tools.md#u-15-確認用アプリの画面) |
| U-16 | 確認用アプリの About | [tools.md](tools.md#u-16-確認用アプリの-about) |
