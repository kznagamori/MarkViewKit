# 仕様書の索引

MarkViewKit のすべての仕様書の入口。質問への回答と、複数の機能に共通する方針は、[質問と決定事項の記録](decisions.md)にまとめている。

## 仕様書の関係

| 仕様書 | 定めること | ID |
| --- | --- | --- |
| [要求仕様書](requirements/README.md) | 何を実現するか | `F-01`〜（機能要求）、`NF-01`〜（非機能要求） |
| [実装仕様書](design/README.md) | どのように実現するか | `D-01`〜 |
| [表示仕様書](ui/README.md) | どのように見えて、どのように動くか | `U-01`〜 |
| [テスト仕様書](testing/README.md) | どのように確かめるか | `T-01`〜 |
| [質問と決定事項の記録](decisions.md) | なぜそう決めたか | `Q-01`〜 |
| [ID 対応表](traceability.md) | 要求と、ほかの仕様との対応 | — |

実装仕様書、表示仕様書、テスト仕様書が要求仕様書と食い違う場合は、要求仕様書を正とする。仕様書が[質問と決定事項の記録](decisions.md)の決定と食い違う場合は、仕様書の誤りとして直す。

## 要求仕様書

| 文書 | 内容 | ID |
| --- | --- | --- |
| [requirements/README.md](requirements/README.md) | 目的、用語、要求の一覧、初版の対象外 | — |
| [requirements/rendering.md](requirements/rendering.md) | 表示設定と描画 | F-01、F-02、F-11、F-12、F-14〜F-16 |
| [requirements/notification.md](requirements/notification.md) | 描画エラーと描画完了の通知 | F-05、F-07、F-13 |
| [requirements/sync.md](requirements/sync.md) | ライブラリの同期と生成 | F-03、F-04、F-06、F-08〜F-10 |
| [requirements/about.md](requirements/about.md) | About API と Third-party ライセンス | F-17、F-18 |
| [requirements/non-functional.md](requirements/non-functional.md) | 非機能要求 | NF-01〜NF-10 |

## 実装仕様書

| 文書 | 内容 | ID |
| --- | --- | --- |
| [design/README.md](design/README.md) | 全体の構造、設計の方針、確認済みのことと未確認のこと | — |
| [design/development.md](design/development.md) | 技術スタック、ディレクトリ構成、ビルド、バージョン、アイコン、テストのツール | D-01〜D-07 |
| [design/sync.md](design/sync.md) | 生成システム `mvksync` | D-08〜D-17 |
| [design/library.md](design/library.md) | 生成ライブラリの Go の部分 | D-18〜D-26 |
| [design/frontend.md](design/frontend.md) | 生成ライブラリの JavaScript の部分 | D-27〜D-36 |
| [design/about.md](design/about.md) | About API と Third-party ライセンス | D-37〜D-39 |

## 表示仕様書

| 文書 | 内容 | ID |
| --- | --- | --- |
| [ui/README.md](ui/README.md) | 表示の方針、言語 | — |
| [ui/content.md](ui/content.md) | 表示領域に描く本文 | U-01〜U-13 |
| [ui/tools.md](ui/tools.md) | `mvksync` の端末の表示、確認用アプリの画面 | U-14〜U-16 |

## テスト仕様書

単体テスト、システムテスト、E2E テストの3種類に分ける。それぞれの役割は[テスト仕様書の目次](testing/README.md#構成)で定める。

| 文書 | 内容 | ID |
| --- | --- | --- |
| [testing/README.md](testing/README.md) | 構成、ID の付け方、テストの一覧 | — |
| [testing/unit.md](testing/unit.md) | 単体テストの指針、禁止事項、共通の準備、確かめる範囲 | — |
| [testing/unit-sync.md](testing/unit-sync.md) | 単体テスト: 生成システム `mvksync` | T-01〜T-41 |
| [testing/unit-library.md](testing/unit-library.md) | 単体テスト: 生成ライブラリの Go の部分 | T-42〜T-81 |
| [testing/unit-about.md](testing/unit-about.md) | 単体テスト: About API、ライセンス、補助のプログラム | T-82〜T-101 |
| [testing/system.md](testing/system.md) | システムテストの指針、環境、共通の準備、受け入れ条件との対応 | — |
| [testing/system-rendering.md](testing/system-rendering.md) | システムテスト（自動）: 表示設定、描画、画像、同期元との比較 | T-102〜T-118 |
| [testing/system-interaction.md](testing/system-interaction.md) | システムテスト（自動）: 通知、リンク、利用アプリの画面への影響、表示領域の変更 | T-119〜T-142、T-160〜T-162 |
| [testing/system-platform.md](testing/system-platform.md) | システムテスト（自動）: 安全性、About API、取り込み、同期、描画時間 | T-143〜T-151 |
| [testing/system-manual.md](testing/system-manual.md) | システムテスト（手動） | T-152〜T-159 |
| [testing/e2e.md](testing/e2e.md) | E2E テストの指針、環境、共通の準備、要求との対応 | — |
| [testing/e2e-auto.md](testing/e2e-auto.md) | E2E テスト（自動）: 文書を読む人の流れ、同期から取り込みまでの流れ | T-163〜T-171 |
| [testing/e2e-manual.md](testing/e2e-manual.md) | E2E テスト（手動）: 本物の同期、新しいアプリへの組み込み、実際の操作での閲覧 | T-172〜T-174 |

## ID の規則

- 仕様の各項目に、上の表の形式の ID を付ける。新しい項目には、種類ごとに最後の番号の次を付ける。
- **一度使用した ID は、項目を削除した後も再利用しない。** 削除した ID は、下の「削除した ID」に、削除した日と理由を記録する。
- 項目の内容を変えても、目的が同じなら ID を変えない。別の目的になる場合は、元の ID を削除して新しい ID を付ける。
- 項目を追加、削除、変更したら、[ID 対応表](traceability.md)も更新する。

### 削除した ID

なし。
