---
title: 図の見本
author: 山田
tags:
  - 図
  - 見本
---

# 図の見本

## Mermaid

```mermaid
flowchart TD
  A[開始] --> B{確認}
  B -->|はい| C[終了]
  B -->|いいえ| A
```

```mermaid
sequenceDiagram
  participant A as 利用者
  participant B as アプリ
  A->>B: 依頼
  B-->>A: 結果
```

```mermaid
classDiagram
  class Animal {
    +String name
    +eat()
  }
  Animal <|-- Dog
```

## PlantUML

```plantuml
@startuml
Alice -> Bob: こんにちは
Bob --> Alice: はい
@enduml
```

```plantuml
@startuml
class Animal {
  +name: String
  +eat()
}
class Dog
Animal <|-- Dog
@enduml
```

## WaveDrom

```wavedrom
{ signal: [
  { name: "clk", wave: "p....." },
  { name: "data", wave: "x.345x", data: ["a", "b", "c"] },
  { name: "req", wave: "0.1..0" }
] }
```

最後の段落です。
