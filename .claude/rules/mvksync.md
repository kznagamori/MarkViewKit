---
paths:
  - "cmd/**"
  - "internal/sync/**"
  - "internal/licenses/**"
---

# 生成システム `mvksync` のルール

仕様: `docs/specs/design/sync.md`、`docs/specs/design/about.md`（ライセンス）、`docs/specs/ui/tools.md`（端末の表示）

- Go の標準ライブラリだけで作る。
- 取得したソースのプログラムは、ビルドや確認を含めて、スクリプトを実行しない。同期元の生成スクリプトも実行せず、必要な情報は構文解析などで読む（D-09、D-14、D-38）。
- 生成物に、日時、実行した環境、`mvksync` のバージョン、絶対パスを書かない。ファイルの一覧、JSON のキー、ライセンスの順序は固定する（D-17）。
- 生成物に `vendor` という名前のフォルダーを作らない。ビルドは成功しても、`go get` した利用アプリに中のファイルが届かない（D-18）。
