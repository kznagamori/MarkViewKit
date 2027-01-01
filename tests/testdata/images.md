# 画像の見本

基準フォルダーの中の画像です。

![中の画像](./images/a.png)

<img src="images/c.png" alt="中の画像2">

## 外の画像

![外の画像1](../outside/b.png)

![外の画像2](<{{outside}}/d.png>)

## 外部の画像

![外部の画像1]({{external}}/img/80x40/images-1.png)

<img src="{{external}}/img/82x42/images-2.png" alt="外部の画像2">

## data: の画像

![埋め込みの画像](data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAwAAAAOCAIAAACU32q7AAAAE0lEQVR42mM4EaBBEDGMKhreigDtctIBsja8EwAAAABJRU5ErkJggg==)

## picture

<picture>
<source media="(prefers-color-scheme: dark)" srcset="images/dark.png">
<img src="images/light.png" alt="テーマで変わる画像">
</picture>

## 配置と大きさ

<img src="images/left.png" align="left" alt="左寄せ">

左に寄せた画像の横の文章です。

<br clear="both">

<img src="images/right.png" align="right" alt="右寄せ">

右に寄せた画像の横の文章です。

<br clear="both">

<img src="images/wide.png" width="150" alt="幅の指定">

![大きさの指定のない SVG](images/figure.svg)

## ない画像

![ない画像](images/none.png)

最後の段落です。
