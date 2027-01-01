# MarkViewKit
![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux-0078D4)
![UI](https://img.shields.io/badge/UI-Wails%20v3%20%7C%20v2-CF3A2B)
![Language](https://img.shields.io/badge/language-Go-00ADD8)
![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)

MarkViewKit は、Wails アプリの画面に GitHub Flavored Markdown（GFM）の文書を表示するための Go ライブラリです。描画処理は [go_MarkView](https://github.com/kznagamori/go_MarkView) の指定したリリースから取り出して生成し、そのリリースと同じ描画結果になることを目指します。

> [!NOTE]
> 現在は開発中で、ライブラリはまだ利用できません。以下の機能と動作環境は予定です。

## 主な機能

いずれも準備中です。

- GFM を描画し、本文の HTML、CSS、JavaScript を分けて提供する
- テーマ、GitHub view、Diagram Style、Front Matter の表示設定を指定できる
- Mermaid、PlantUML、WaveDrom の図や数式を描画する
- 描画エラーを1件ずつ通知し、文書全体の描画完了を通知する
- go_MarkView のリリースタグを指定して、手動でライブラリを生成・更新する
- 生成元の go_MarkView のリリースタグを確認できる

## 開発状況

- アイデアの整理、要求仕様書、実装仕様書、表示仕様書: 完了
- テスト仕様書（単体テスト、システムテスト、E2E テスト）: 完了
- 実装、テスト: 実装中（ライブラリの生成ができた段階で、画面への表示はまだできない）
- MarkViewKit のリリース: 準備中
- 生成元の go_MarkView のバージョン: v1.2.0

## 動作環境

| 項目 | 内容 |
| --- | --- |
| OS | Windows、macOS、Linux（実機テストは Windows のみ。macOS と Linux は GitHub Actions の自動テストのみ） |
| フレームワーク | Wails v3、v2 |
| Go | 生成元の go_MarkView の `go.mod` が要求するバージョン以上 |

## インストール方法

準備中です。`go get` で取り込めるようにする予定です。

## 基本的な使い方

準備中です。

## ドキュメント

- [アイデア（機能と受け入れ条件）](docs/idea.md)
- [仕様書の索引](docs/specs/README.md)
- 使用方法ドキュメント: 準備中

## 開発方法

### ビルドとテスト

準備中です。

### ブランチの運用

[GitHub Flow](https://docs.github.com/ja/get-started/using-github/github-flow) で進めます。

1. `main` から作業ブランチ（`docs/`、`feature/`、`fix/`、`ci/` で始まる名前）を作成します。`main` には直接コミットしません。
2. 作業が完了するごとにコミットします。コミットメッセージは「種類: 日本語の説明」の形式です（種類: `feat`、`fix`、`docs`、`test`、`ci`、`chore`）。
3. プルリクエストを作成し、`main` にマージします。

リリースでは、ブランチを作成せず、`main` の評価したコミットに `vX.Y.Z`（プレリリースは `vX.Y.Z-rc.N`）のタグを付けます。詳しいルールは [CLAUDE.md](CLAUDE.md) を参照してください。

## ライセンス

[MIT License](LICENSE)
