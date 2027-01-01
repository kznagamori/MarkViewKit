# GFM の見本

段落の文章です。**強調**、*斜体*、~~取り消し線~~、`コード` を含みます。
2行目です。

## 表

| 左寄せ | 中央 | 右寄せ |
| :--- | :---: | ---: |
| りんご | 赤 | 100 |
| みかん | 橙 | 2000 |

## リスト

- [x] 終わった作業
- [ ] 残っている作業

1. 一番目
   - 入れ子
     - さらに入れ子

     ```go
     fmt.Println("リストの中")
     ```
2. 二番目

## 引用と Alerts

> 引用の文章です。

> [!NOTE]
> 補足です。

> [!TIP]
> ヒントです。

> [!IMPORTANT]
> 重要です。

> [!WARNING]
> 警告です。

> [!CAUTION]
> 注意です。

## 脚注と絵文字

脚注のある文章です[^1]。絵文字は :smile: です。

[^1]: 脚注の内容です。

## コード

```go
package main

import "fmt"

// main は、あいさつを表示する。
func main() {
	fmt.Println("こんにちは", 1+2)
}
```

```
種類の指定がないコード
```

## HTML

<details>
<summary>折りたたみ</summary>

折りたたみの中身です。

</details>

<kbd>Ctrl</kbd> と <tt>等幅の文字</tt> です。

## そのまま書いた URL

https://example.com/auto と www.example.com と user@example.com です。

## 幅の広いもの

| 1列目の長い見出し | 2列目の長い見出し | 3列目の長い見出し | 4列目の長い見出し | 5列目の長い見出し | 6列目の長い見出し | 7列目の長い見出し | 8列目の長い見出し |
| --- | --- | --- | --- | --- | --- | --- | --- |
| aaaaaaaaaaaaaaaaaaaa | bbbbbbbbbbbbbbbbbbbb | cccccccccccccccccccc | dddddddddddddddddddd | eeeeeeeeeeeeeeeeeeee | ffffffffffffffffffff | gggggggggggggggggggg | hhhhhhhhhhhhhhhhhhhh |

```text
とても長い1行です aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
```

最後の段落です。
