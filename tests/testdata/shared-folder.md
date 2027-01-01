# 共有フォルダーの画像

![a](//192.0.2.1/share/a.png)

![b](\\\\192.0.2.1\\share\\b.png)

<img src="//192.0.2.1/share/c.png" alt="c">

<picture>
<source srcset="//192.0.2.1/share/d.png">
<img src="images/a.png" alt="d">
</picture>

```mermaid
flowchart LR
  A["<img src='//192.0.2.1/share/e.png' width='40' height='30'/> e"] --> B[終わり]
```

最後の段落です。
