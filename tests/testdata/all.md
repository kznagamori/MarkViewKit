# すべての記法

```mermaid
flowchart TD
  A[開始] --> B{確認}
  B -->|はい| C[終了]
  B -->|いいえ| A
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

```wavedrom
{ signal: [
  { name: "clk", wave: "p....." },
  { name: "data", wave: "x.345x", data: ["a", "b", "c"] },
  { name: "req", wave: "0.1..0" }
] }
```

行内の数式 $a^2 + b^2 = c^2$ です。

$$
\lim_{x \to 0} \frac{\sin x}{x} = 1
$$

最後の段落です。
