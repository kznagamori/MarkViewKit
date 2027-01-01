# 実装仕様書: 生成ライブラリ（JavaScript）

[実装仕様書の目次](README.md)

## D-27 JavaScript の API

```js
import { show } from "/__markview/markview.js";

const shown = await show(area, result, {
  onError:    (e) => {},   // 描画エラー（1件ずつ）
  onComplete: (e) => {},   // 描画完了（1回）
  onLink:     (e) => {},   // リンクが押された
  onMissingAnchor: (e) => {},   // ページ内リンクの移動先がない
  keepScroll: false,       // true なら、スクロールの位置を保つ
});
```

| 引数 | 内容 |
| --- | --- |
| `area` | 表示領域の要素。中身は `show` が管理する。画面に表示した状態（`display: none` ではない状態）で渡す。表示していないと、図の文字の大きさを測れず、図が壊れるためである。このことは、使用方法ドキュメントに書く |
| `result` | Go の `Render` が返した `Result`（D-19） |
| 3番目 | 通知を受け取る関数と、表示の指定。どれも省略できる |

- 戻り値は Promise とする。本文を組み込んだら `true`、組み込む前に次の `show` に置き換えられたら `false` になる。`area` が画面にない場合と、iframe を用意できない場合は失敗（reject）する。準備の途中で `area` が画面から取り除かれた場合は `false` になる。描画の完了は、戻り値ではなく `onComplete` で受け取る。

| 関数 | 渡す値 |
| --- | --- |
| `onError` | `{ id, kind, line, code, message }`（D-32） |
| `onComplete` | `{ id }` |
| `onLink` | `{ id, href }`。`href` は本文に書かれたリンク先（D-35） |
| `onMissingAnchor` | `{ id, href }`。`href` は `#` を含む、本文に書かれたリンク先 |

- `id` は `Result` の `ID` と同じ値とする。
- `Render` を続けて呼ぶと、結果が返る順は、呼んだ順と違うことがある。`show` は、渡された順に表示するため、古い結果を後から渡すと、古い本文が表示される。利用アプリは、最後に依頼した結果だけを `show` に渡す。このことは、使用方法ドキュメントに書く（Q-106）。
- `Middleware` が登録されていなければ、`markview.js` の読み込み自体が失敗する。
- 利用アプリの関数の中で例外が起きても、コンソールに記録して、描画と残りの通知を続ける。
- Wails v3 と v2 で書き方を変えない。Wails の JavaScript は使わない。
- 本文の HTML は `show` に渡し、CSS と JavaScript は iframe が別々のファイルとして読み込む。F-11 の受け入れ条件 2 は、この形で満たす。`Assets` などで取得したファイルを、`show` を使わずに利用アプリの画面に直接組み込む使い方は、画面を隔離できず NF-05 を満たせないため、対象にしない。

**根拠**: Q-13、Q-60、Q-67、Q-68、Q-72、Q-82、Q-106

## D-28 iframe の作成と再利用

- `show` は、`area` の中に iframe を1つ置く。大きさは `area` の幅と高さいっぱいとし、枠線を付けない。スクロールは iframe の中で行う。
- `sandbox` 属性は `allow-same-origin allow-scripts` とする。新しいウィンドウ、フォームの送信、親の画面の移動、`alert` などのダイアログを止めるためである。CSP（D-26）と併せて使う。
- `frame.html` は、同期元の画面と同じ ID とクラスの要素と、アイコンの定義だけを持つ。要素は、`#app`、`#content`（クラス `content`。`#viewer-frame` を囲み、ないと `#viewer` が本文の高さまで伸びてスクロールしない）、`#viewer-frame`、`#viewer`（フォーカスを移せるように `tabindex="-1"` を付ける）、`#markdown-frame`、`#markdown` と、`readpos.js` が参照する空の `#commentpane`（隠しておく）とする。`<html>` の `lang` は、同期元と同じ `en` とする。`#app` の属性には、適用する設定を書く（D-29 の 2）。
- `frame.css` は、同期元の CSS のうち、画面の部品を前提にした次の点だけを上書きする。
  - `#app` の行の高さ: ツールバーとステータスの行をなくし、`#viewer` を全体に広げる
  - コードブロックと図のエラーの右の余白: ボタンのための空きをなくし、左と同じにする
  - 表の見出しの右の余白: 並べ替えボタンのための空きをなくし、ボタンのない見出しと同じにする（Q-117）
  - GitHub view のコードブロックと Front Matter の原文: 左に詰めて並べる。リストの中では、印との間隔の調整（`column-gap` と `::before` の `margin-right`）もなくす。同期元はコピーボタンを右端に置く並べ方にしているため、ボタンがないと、リストの中のコードが右端に寄る
- iframe の用意ができたら、最初の組み込みの前に、同期元が起動時に行う `initFoldTriangle`、`initItemMarker`、`initLinkRing` を1回ずつ呼ぶ。折りたたみの三角、リストの印、図の中のリンクのフォーカスの枠を、WebKitGTK でも正しく表示するためである。
- 用意ができたかどうかは、`load` イベントの時点で、`frame.js` が置く印があるかで判断する。ファイルがない場合も `load` は発生するためである。
- 同期元の CSS は iframe の中だけで読み込む。利用アプリの画面には、CSS もグローバル変数も加えない（NF-05）。

| 場合 | 動作 |
| --- | --- |
| 初めての `show` | iframe を作る |
| 2回目以降で、外部の画像の許可が、表示中の iframe と同じ | 同じ iframe の本文を差し替える。読み込み済みの図の部品を使えるため、速い |
| 2回目以降で、外部の画像の許可が、表示中の iframe と違う | 新しい iframe を用意して入れ替える（下の手順）。CSP は読み込みの後に変えられないためである |
| 表示中の iframe と違う `area` を渡した | 新しい `area` に iframe を作り、本文の組み込みと同じタスクで、前の `area` の iframe を取り除く。1つの画面の文書は1つとするためである（Q-16） |
| iframe が画面から取り除かれていた、または中身が読み直されていた | 新しく作る。`area` を画面から外して戻すと、iframe の要素は残っていても、中身は読み直されて空になる。`contentWindow` が本文を組み込んだときと同じで、用意の印がある場合だけ再利用する |

新しく作った iframe は、どの場合も、本文を組み込むまで `visibility: hidden` で隠し、組み込みと同じタスクで表示する。書式のない画面や、空の画面を見せないためである（U-13）。

iframe の入れ替えは次のとおりとする。

1. 新しい iframe を、初めから `area` の中に、古い iframe と同じ位置と大きさで重ねて置く。後から別の場所に移すと、中身が読み直されるためである。
2. 用意ができるまで、`visibility: hidden` で隠す。`display: none` では、図の文字の大きさを測れず、図が壊れるためである。
3. 本文の組み込み、スクロールの位置の引き継ぎ、表示への切り替え、古い iframe の取り除きを、1つのタスクの中で行う。古い iframe の中にフォーカスがあった場合は、表示に切り替えた後に、新しい iframe の `#viewer` へフォーカスを移す。隠れている間は、フォーカスを移せないためである。

- iframe の用意を待つ間に次の `show` が呼ばれたら、最後の依頼だけを組み込む。組み込む先は、外部の画像の許可と `area` が、最後の依頼と一致する iframe だけとする（Q-112）。
  - 表示中の iframe が一致すれば、それに組み込み、用意していた iframe は取り除く。
  - 用意している iframe が一致すれば、その用意を待って組み込む。
  - どちらも一致しなければ、用意していた iframe を取り除き、新しく用意する。
- iframe を用意できなかった場合は、その iframe を取り除き、前の本文の表示と通知を続ける。
- `show` と iframe の中の処理は、同じオリジンなので関数を直接呼び合う。`postMessage` は使わない。

**根拠**: Q-16、Q-26、Q-59、Q-112、Q-117

## D-29 本文の組み込みと後処理

`frame.js` は、次の処理を1つのタスクの中で続けて行う。途中の状態を画面に見せないためである。順序は、同期元の `viewer.js` の `renderDocument` に合わせる。

1. 前の依頼を打ち切る（D-34）。続けて、毎回 `releaseHold` を呼び、保とうとしていた位置（なければ今のスクロールの位置）を控える。本文を入れ替えた後では、位置が分からなくなるためである。
2. `#app` の属性と `state` に、今回の設定を書く（下の表）。`state.doc` には、`View` の `RefKey` と、文書の種類 `markdown` を入れる。どちらかがないと、図が描かれないか、GitHub view の表示が変わる。読み込み済みの部品の記録（`state.lazy`）は消さない。
3. 本文の HTML を `#markdown` に入れ、`is-markdown` を付ける。
4. Front Matter の表示を切り替える（`applyFrontMatter`）。
5. GitHub view の場合の、リンクと数式の範囲をそろえる（`applyGitHubLinks`、`applyGitHubMath`）。
6. `<picture>` の明暗の条件を、指定されたテーマに合わせる（`applyPictureTheme`）。
7. 生 HTML のコードブロック、Alerts のアイコン、見出しのリンク、リストと余白の印を整える（`wrapRawCode`、`decorateAlerts`、`decorateHeadings`、`wrapListPre`、`markTails`、`markItemHeads`）。
8. 画像に番号を付け、番号と開始行番号の対応を控える（D-32）。
9. 画像の読み込みの失敗を受け取れるようにし（`markBrokenImages`）、読み込めた画像を、同期元と同じ要素で包む（`frameImage`、`classifyImage`）。
10. 図と数式の描画を始める（D-30）。
11. スクロールの位置を決める（`readpos.js` の `holdUntil`、`applyScroll`）。`keepScroll` が `true` なら 1 で控えた位置、そうでなければ先頭とする。新しい iframe に組み込む場合は、前の iframe が再利用できる状態で残っていれば（許可か `area` だけが違う場合）、その位置を引き継ぐ。残っていなければ先頭とする。

| 設定（D-20） | `state` のキー | `#app` の属性 |
| --- | --- | --- |
| `Theme` | `theme` | `data-theme`（`light`、`dark`） |
| `GitHubView` | `gitHubView`（真偽値） | `data-view`（オンなら `github`、オフなら属性を付けない） |
| `MermaidStyle`、`MermaidColor` | `mermaidTheme`、`mermaidColor`（`none` は空文字） | — |
| `PlantUMLStyle`、`PlantUMLColor` | `plantumlTheme`、`plantumlColor`（`none` は空文字） | — |
| `WaveDromStyle` | `wavedromTheme` | — |
| `FrontMatter` | `frontMatter` | — |
| OS の種類 | — | `data-platform`（`windows`、`linux`、`darwin`） |

変換時に分かったエラーの通知（D-32）は、このタスクが終わってから始める。

1 から 11 の全体を、同期元の `withoutTransitions` で囲み、終わりに表示を確定させる。OS の「動きを減らす」設定があると、同期元の CSS がすべての要素に短い `transition-duration` を当て、テーマや GitHub view を変えたときに、前の色が1フレーム残るためである（U-13）。

- コピー、拡大、並べ替えなどの操作部品を付ける処理は呼ばない（Q-12）。
- 画像を包む処理は、操作部品ではなく、左右に寄せた画像の余白と、大きさの指定のない SVG の表示に必要である。この処理は差し替えた `media.js` に置き、ボタンは付けない。大きさを決められない画像（閉じた折りたたみの中など）は、開いたときと、幅が変わったときに判定し直す。`<picture>` の画像が選び直されて読み込まれたときも同じとする。
- 位置を保つ場合と、ページ内リンクで移動した場合は、図と数式を描き終え、画像を読み終えるまで、利用者がスクロールしない限り、同じ位置に合わせ直す。同期元の `readpos.js` の処理を使う。
- 組み込みの前に、iframe の中にフォーカスがあった場合だけ、組み込みの後に `#viewer` へフォーカスを移す。矢印キーでのスクロールを続けられるようにするためである。iframe の外にフォーカスがある場合は動かさない。

**根拠**: Q-12、Q-72、Q-92、Q-112

## D-30 図と数式の描画

- 図は同期元の `drawDiagrams`（Mermaid の有無は `View` の値を渡す）、数式は `drawMath` で描く。数式の有無は、`View` の値か、`applyGitHubMath`（D-29 の 5）の戻り値のどちらかが真であれば「ある」とする。`View` の値には、GitHub view で表示される Front Matter の中の数式が入らないためである。Mermaid、PlantUML、WaveDrom、数式は並行して進め、同じ種類の図は1枚ずつ順に描く。
- 描画部品は、本文に必要なものだけを、最初に必要になったときに読み込む。
- 図の見た目、GitHub view での原文の表示、明暗の違いは、`state` の値を使う同期元の処理に任せる。
- 本文に元からある要素を、図として扱わない。`Render` が付けた鍵と合う図だけを描く（D-22）。

| 記法 | 時間の上限 | 実現方法 |
| --- | --- | --- |
| PlantUML | 処理系に1回描かせるごとに10秒 | 同期元の処理をそのまま使う。1枚の図で、準備用の捨てる図と本番の2回、エラー図が返った場合などはさらに2回描かせるため、処理系が応答しないと1枚で10秒を超える（Q-83） |
| Mermaid | 1枚につき10秒 | `mermaidlimit.js` が Mermaid の `parse`、`initialize`、`render` を包む。1枚の図の `parse` か `render` の早いほうを始めてから10秒で失敗にする。同期元が1枚の図を2回に分けて描く場合（GitHub の見た目の一部の図）は、合わせて10秒とする。`themeVariables.useGradient` を `false` にした `initialize` の後の `render` を、前の `render` の続きとみなす |
| WaveDrom、数式 | なし | 数式は、待ち時間のない処理で描く。WaveDrom が待つのは、`data:` の画像にした図の読み込みだけで、応答しないサーバーを待つことがない |

- `mermaidlimit.js` は、`lazy.js` が Mermaid を読み込むときにだけ読み込む。時間切れと読み込みの失敗の記録と、打ち切りの合図（D-34）は、差し替えた `state.js` に置き、`frame.js` と共有する。`frame.js` が `mermaidlimit.js` を直接読み込むと、図のない文書でも Mermaid を読み込むことになるためである。
- Mermaid が時間の上限に達したら、次の図に進む。遅れて届いた結果は使わない。読み込み中の画像は取り消さない。取り消さなくても、次の図をすぐに描ける。
- 図の計算で画面の処理が止まっている間は、上限を確かめられない（F-07）。

**根拠**: Q-36、Q-61、Q-83

## D-31 図の中の外部の画像

許可がない場合（`AllowExternalImages` が `false`）の処理を定める。

1. 読み込みは CSP が止める。Mermaid は画像の失敗を受け取り、図の描画を続ける。
2. 図を描き終えたら、SVG の中から外部の URL を持つ画像を探す。対象は、`<img>` の `src` と `srcset`、`<image>` の `href` と `xlink:href`、`style` 属性、`<style>` の中の `url()` とする。先頭の `http:` などを省いた `//` の URL も、残っていれば対象にする。
3. 見つけた画像は、場所の大きさを残して空白にし、URL を取り除く（U-12）。
4. URL ごとに1件ずつ、`kind` を `image`、`line` を図の開始フェンスの行、`code` を `external-not-allowed` として通知する。同じ図の中の同じ URL は1件にまとめる。

- 図が構文エラーで描けなかった場合は、図のエラーだけを通知する。
- Mermaid が自分で取り除いた URL は、SVG に残らないため、通知しない。`//` で始まる URL、`srcset`、`themeCSS` の中の URL、クラス図の `style` と状態遷移図の `classDef` の中の URL が当たる。許可があっても表示されず、接続も発生しないので、許可がないことを知らせる通知の対象にならない。
- 図に書かれたローカルの画像は、同期元と同じく表示せず、通知もしない（F-14）。

2027-01-01 の試作では、ラベルの `<img>` と、ノードの `img` 指定の画像が SVG に残ることを確かめた。フローチャートの `style F fill:url(…)` は Mermaid の構文エラーになり、クラス図の同じ指定は、エラーにならずに URL だけが取り除かれた。

**根拠**: Q-34、Q-40、Q-58、Q-69、Q-80

## D-32 エラーの検出と通知

```js
{ id: "0123456789abcdef", kind: "mermaid", line: 5, code: "render-failed", message: "Error at line 2, column 8: …" }
```

- `kind` は `mermaid`、`plantuml`、`wavedrom`、`math`、`frontmatter`、`image` のどれかとする。
- `line` は、本文の行番号とする（D-23）。
- `message` は英語とする。画面に表示する文がある場合は同じ文にし、ない場合は下の「`message` の決め方」に従う。
- `code` は次のとおりとする。

| `code` | 意味 | 対象 |
| --- | --- | --- |
| `render-failed` | 構文エラー、未対応の書き方、大きさの上限超過などで描けない | 図、数式 |
| `load-failed` | 描画部品を読み込めない | 図、数式 |
| `timeout` | 時間の上限を過ぎた | Mermaid、PlantUML |
| `front-matter-unreadable` | Front Matter を読めない | Front Matter |
| `image-unreadable` | 画像を読めない | 画像 |
| `shared-folder` | 共有フォルダーの画像なので読み込まなかった | 画像 |
| `outside-not-allowed` | 基準フォルダーの外の画像の許可がない | 画像 |
| `external-not-allowed` | 外部の画像の許可がない | 画像 |

### 検出の方法

| 箇所 | 検出の方法 |
| --- | --- |
| 図 | 同期元が図を1枚処理するたびに呼ぶ `onDiagramSettled` で、エラーの行（`.mermaid-error` など）があるかを調べる。この関数は、差し替えた `media.js` に置く。図の種類は、同期元の `isOwnRef` で見分ける。`code` は下の「図の `code` の決め方」に従う |
| PlantUML のエラー図 | 同期元の `isErrorDiagram` で見分ける |
| 数式 | 描く前（D-29 の 5 の後）に、元の式と、独立した数式かどうかを控える。描いた後に、KaTeX のエラーの要素（`.katex-error`）か、KaTeX が書いたエラーの色の指定（`style` か `mathcolor` の `var(--danger-fg)`）があるかを調べる。KaTeX は、未定義の命令などを例外にせず、色を指定して描くためである。GitHub view ではこの色が画面に現れないので（U-10）、計算した後の色では調べない |
| Front Matter | D-29 の 4 の処理の後に、エラーの行が表示されているかを調べる。`.front-matter-error` と、GitHub view で GitHub と同じ文を表示する `.front-matter-alias` の2種類がある（U-05） |
| 画像（変換時に分かったもの） | `Result` の `View` に入れた一覧を使う（D-24）。GitHub view がオフの間は隠れている TOML の Front Matter の中の画像は、通知しない |
| 画像（読み込みの失敗） | 同期元が代替テキストの枠に置き換えたときに呼ぶ `onImageBroken` で受け取る。元の画像の要素は残っていないため、同期元と同じ `data-media-index` の番号（D-29 の 8）から開始行番号を求める。`src` のない画像も、ここで受け取る。隠れている TOML の Front Matter の中の画像は、通知しない（D-24 と同じ） |
| 図の中の外部の画像 | D-31 |

### 図の `code` の決め方

同期元は、違う原因に同じ文を表示する場合がある。上から順に判定する。

| 条件 | `code` |
| --- | --- |
| PlantUML で、`!include` などの取り込みの指定のため、変換時に拒んだ図（`data-puml-error="include"`）である。描画部品を読み込む前に処理されるので、最初に判定する | `render-failed` |
| `state.lazy` で、その種類の部品が読み込まれていない | `load-failed` |
| PlantUML で、`!theme` を使っていて、テーマの定義を読み込めていない | `load-failed` |
| Mermaid で、`mermaidlimit.js` が、分割ファイルの読み込みの失敗を記録した。同期元が使う `parse` は失敗を隠すので、`render` の例外で記録する | `load-failed` |
| Mermaid で、`mermaidlimit.js` が時間切れを記録した。または、PlantUML で、文が `PlantUML rendering did not complete.` である | `timeout` |
| そのほか | `render-failed` |

数式は、`drawMath` が失敗し、`state.lazy` で KaTeX が読み込まれていない場合を `load-failed`、そのほかを `render-failed` とする。KaTeX を読み込めた後に `drawMath` が失敗した場合は、控えた式のうち、描かれていないものを通知する。

### `message` の決め方

| 場合 | `message` |
| --- | --- |
| PlantUML のエラー図 | エラー図の中の行番号と、最後の行の文（例: `line 2: Syntax Error? (Assumed diagram type: sequence)`） |
| 数式で `.katex-error` がある | その要素の `title` から、先頭の `ParseError: ` を除いた文 |
| 数式で、エラーの色の指定だけがある | 控えた式を、同じ設定で `throwOnError` だけを有効にして解析し直したときの例外の文。例外にならなければ `Unsupported or disallowed command.` |
| 数式の部品を読み込めない | `The math renderer could not be loaded.` |
| 部品は読み込めたが、数式が描かれていない | `The math could not be rendered.` |
| Front Matter | 画面に表示したエラーの文 |
| `image-unreadable` | `The image could not be read.` |
| `shared-folder` | `Images on network shares are not loaded.` |
| `outside-not-allowed` | `Images outside the base folder are not allowed.` |
| `external-not-allowed` | `External images are not allowed.` |

変換時に分かった画像のエラーと、図の中の外部の画像では、上の文に続けて、書かれた URL を加える（例: `External images are not allowed. (https://example.com/a.png)`）。本文の外部の画像と、生 HTML に書かれた URL は、サニタイズの後の値とする（`HTTP://example.com/a.png` は `http://example.com/a.png` になる）。

### 通知の順序

- 通知は、エラーも完了も1つの列に入れ、本文の組み込みや図の描画の処理が終わった後の別のタスクで、1件ずつ送る。利用アプリの関数の中で次の `show` が呼ばれても、処理が入れ子にならないようにするためである。画面が隠れていると止まるため、`requestAnimationFrame` は使わない。
- エラーの表示を画面の要素に反映してから列に入れる。本文の上から順ではなく、検出した順に通知する。
- 図と数式の描画部品を読み込めない場合は、その部品を使う箇所ごとに1件ずつ通知する。
- 本文を組み込んでから3秒を過ぎて失敗した画像は、枠に置き換えるが、通知しない。図の描画が続いていて、完了の前であっても同じとする。
- GitHub view で原文を表示する図は、エラーとして扱わない。
- `<picture>` は、変換時と読み込み時の両方でエラーになっても1件とする。

**根拠**: Q-17、Q-18、Q-29、Q-54、Q-56、Q-57、Q-68、Q-94、Q-112

## D-33 完了の判定と通知

次のすべてが終わったら、`onComplete` を1回呼ぶ。

| 待つもの | 終わりとする時点 |
| --- | --- |
| 図 | `drawDiagrams` が終わり、D-31 の処理も済んだとき |
| 数式 | `drawMath` が終わり、数式のフォントが届いたとき。部品を読み込めない場合は、そのことを通知したとき |
| 画像 | 同期元の `imagesSettled` が終わったとき（組み込みから3秒が上限） |

- 1つが失敗しても、残りを待つ（`Promise.allSettled`）。
- 図、数式、画像がない場合も、同じ方法で通知する。完了は、D-32 の列の最後に入れる。
- 完了の後は、その依頼の `onError` を呼ばない。
- 数式のフォントが届かない場合に待ち続けないよう、フォントの待ち時間は3秒までとする。

**根拠**: Q-18、Q-36、Q-54、Q-92、Q-112

## D-34 描画依頼の打ち切り

- iframe の中で、依頼ごとに番号を1つ進める。通知の直前に番号を確かめ、今の依頼でなければ通知しない。
- 番号は、次の依頼の HTML を組み込むとき（D-29 の 1）に進める。`show` を呼んだだけでは打ち切らない。`Render` がエラーを返した場合は `show` が呼ばれないため、前の描画と通知が続く。
- 同期元の描画の世代（`startDrawing`）も同時に進め、残りの図を描かせない。描いている途中の Mermaid の図は、`mermaidlimit.js` がすぐに失敗にする。Mermaid は1枚ずつ順に描くため、終わるのを待つと、次の依頼の図が最大10秒遅れる。打ち切った後に、前の依頼の `parse` や `render` が始まった場合も、すぐに失敗にする。
- PlantUML は、同期元の処理をそのまま使う。同期元は、本番の図を描いている途中なら、本文の差し替えで図の場所がなくなったことに約0.1秒で気付き、待つのをやめる。準備用の捨てる図の途中なら、その終わりを待つ。処理系が応答しない場合は、この待ち（最大10秒）だけ、次の依頼の PlantUML の図が遅れる。
- iframe を取り除いても、中の処理の一部は続くことがある。このため `show` の側で、iframe が画面にあり、`contentWindow` が依頼のときと同じであることを確かめてから、利用アプリの関数を呼ぶ。表示領域を取り除いた後には通知が届かない。
- 取り除いた表示領域を画面に戻しても、本文は元に戻らない。表示領域を画面の中の別の場所に移した場合も同じである。利用アプリが `show` を呼び直す。このことは、使用方法ドキュメントに書く。

**根拠**: Q-19、Q-21、Q-43、Q-55

## D-35 リンク

`#markdown` で `click` と `auxclick` を受け取り、リンクであれば、常に既定の動作を止める。リンクかどうかと、下の表の判定には、同期元の `linkHref` で読んだ値（図の中の `xlink:href` も含む）を使う。

利用アプリに渡す `href` は、次のとおりとする。`linkHref` の値は、変換のときに日本語などが `%E4…` の形に変わっていて、本文に書かれたとおりではないためである。

| リンク（上から順に判定する） | 渡す値 |
| --- | --- |
| `www.example.com` やメールアドレスのように、そのまま書いてリンクになったもの。`linkHref` の値が `http://` か `mailto:` で始まり、`ownLinkTarget` の値がそれで始まらない（大文字と小文字を区別しない）ことで見分ける | `http://` や `mailto:` が補われた `linkHref` の値 |
| Markdown のリンク、生 HTML のリンク | 本文に書かれたとおりに残した値（`ownLinkTarget`） |
| 図の中のリンク | `linkHref` の値（書かれたとおりの値が残っている） |
| 目印のないリンク（見出しのリンクのアイコン、脚注） | `linkHref` の値 |

- 同期元が `ownLinkTarget` で読む目印（`data-link`）は、Markdown のリンクにだけ付く。生 HTML の `<a>` には、サニタイズの直前に、`renderer` に加えるファイル（`mvk_*.go`）で、同じ形（`<鍵>:<書かれた href の値>`）の目印を付ける。本文に書かれた `data-link` は、この値に置き換える。
- TOML の Front Matter を本文として表示する部分は、同期元が本文とは別に変換するため、Markdown のリンクにも目印が付かない。この変換（`frontmattergh.go` の `newBodyMarkdown`）にも、同じ形の目印を付ける処理を加える（D-12）。
- サニタイズで `href` が除かれた `<a>`（`javascript:` など）は、目印が残っていてもリンクとして扱わない。リンクかどうかは、`linkHref` の値だけで決めるためである。

リンクを押したときの動作は次のとおりとする。

| 条件（上から順に判定する） | 動作 |
| --- | --- |
| 左ボタン以外で押した | 何もしない |
| リンク先が空 | 何もしない |
| `#` だけ | 先頭を表示する |
| `#` で始まり、移動先がある | 折りたたみを開き、移動先を表示する |
| `#top`（大文字と小文字を区別しない）で、移動先がない | 先頭を表示する |
| `#` で始まり、移動先がない | 画面を動かさず、`onMissingAnchor` を呼ぶ |
| そのほか | `onLink` を呼ぶ |

- 移動先は、同期元の `findInDocument` で探し、`openAncestorDetails` で折りたたみを開き、`readpos.js` の `moveTo` で表示する。先頭を表示する場合は、先に `releaseHold` を呼ぶ。描画の途中で、元の位置に戻されないようにするためである。滑らかに動かす効果は付けない。
- Enter キーで開いた場合は、ブラウザが左ボタンと同じ `click` を発生させるため、同じ処理になる。
- 描画の途中でも、完了した後でも働く。リンクの通知は、打ち切りと関係なく、表示中の本文の `id` を付けて行う。
- 画像などのファイルを iframe にドロップしても、画面が移らないように既定の動作を止める。

**根拠**: Q-15、Q-38、Q-42、Q-81

## D-36 キー操作の伝達

- iframe の中で `keydown` と `keyup` を受け取ったら、同じ内容（`key`、`code`、`location`、`keyCode`、修飾キー、`repeat`、`isComposing`）のイベントを作り、`area` で発生させる。`bubbles` と `cancelable` を有効にする。イベントは親の要素にも伝わるため、利用アプリは `document` や `window` でも受け取れる。
- 利用アプリが `preventDefault()` を呼んだら、iframe の中でも既定の動作（スクロール、リンクを開くなど）を止める。
- 作ったイベントの `isTrusted` は `false` になる。このことは、使用方法ドキュメントに書く。
- キーの割り当ては、生成ライブラリでは決めない。

**根拠**: Q-59
