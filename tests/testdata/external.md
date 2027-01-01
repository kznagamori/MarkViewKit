# 外部の画像の見本

前の段落です。

![記法]({{external}}/img/101x31/markdown.png)

![転送]({{external}}/redirect/102x32/redirect.png)

<img src="{{external}}/img/103x33/img.png" alt="img 要素">

<image src="{{external}}/img/104x34/image.png" alt="image 要素">

<picture>
<source srcset="{{external}}/img/105x35/source.png">
<img src="{{external}}/img/106x36/picture-img.png" alt="picture 要素">
</picture>

## Mermaid

```mermaid
flowchart TD
  A["<img src='{{external}}/img/107x37/label.png' width='40' height='30'/> ラベル"] --> B[画像のないノード]
  C["<img src='//example.net/img/108x38/slash.png' width='40' height='30'/> 除かれる"] --> B
```

```mermaid
flowchart TD
  D@{ img: "{{external}}/img/109x39/node.png", label: "画像ノード", pos: "b", w: 60, h: 60, constraint: "off" }
  D --> E[画像のないノード2]
```

```mermaid
classDiagram
  class Foo {
    +name
  }
  Foo <|-- Bar
  style Foo fill:url({{external}}/img/110x40/style.png)
```

最後の段落です。
