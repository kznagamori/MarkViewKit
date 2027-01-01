---
paths:
  - "Taskfile.yml"
  - "scripts/**"
  - ".gitignore"
---

# 作業用のコマンドと補助のプログラムのルール

仕様: `docs/specs/design/development.md`（D-01、D-03、D-07）

- `scripts/` の補助のプログラムは、Go の標準ライブラリだけで作り、`go run scripts/…` で呼ぶ。
- `Taskfile.yml` のタスクの中身は、`go` と `gofmt` のコマンドだけとし、Task がなくても同じコマンドを直接実行できるようにする。
- 外部のツールは `go run <パス>@<版>` の形で呼び、ルートの `go.mod` に加えない。
- `staticcheck` と `govulncheck` の版は、`Taskfile.yml` の変数に1か所だけ書く。Wails v2 の CLI の版は、確認用アプリの `go.mod` から `go list -m` で読む。
- `gofmt -l` は整形が必要でも終了コードが 0 なので、合否は `gofmt -d` の終了コードで判定する。
- `markview/internal/upstream/` に加える `mvk_*.go` は、元のひな形を `gofmt` で確かめる。
- ビルドの前に補助のプログラムが写すか作るファイル（アイコン、Wails v2 の `info.json`、検証用の文書）は、`.gitignore` に加える。除かないと、タグのあるコミットでも `-dirty` の版になる（D-02、D-04）。
