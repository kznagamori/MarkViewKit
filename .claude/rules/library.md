---
paths:
  - "internal/template/**"
---

# 生成ライブラリに入れるファイルのルール

仕様: `docs/specs/design/library.md`、`docs/specs/design/frontend.md`、`docs/specs/ui/content.md`

- ファイル名の末尾は `.tmpl` とし、ルートのモジュールのビルドに含めない（D-02）。
- Wails のパッケージを import せず、Wails の JavaScript も使わない（D-18、D-27）。
- 同期元のファイルは、できるだけ内容を変えずに写す。書き換えと差し替えは、`internal/sync/` の取り込みの一覧で管理する（D-12）。
- 利用アプリの画面に、CSS やグローバル変数を加えない。本文の表示は iframe の中で行う（D-28）。
- テスト専用の処理や公開の名前を入れない（D-06）。
