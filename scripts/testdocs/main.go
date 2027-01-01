// testdocs は、確認用アプリとブラウザのテストに埋め込む、検証用の文書を用意する（D-06）。
//
//	go run ./scripts/testdocs
//
// リポジトリのルートで実行し、次の順に行う。
//
//  1. NF-08 の標準文書、大規模文書、図表入り文書を、決まった規則で tests/testdata/generated/ に作る。
//  2. tests/testdata/ の文書と画像と、1 の文書を、tests/apps/shared/docs/ に写す。
//  3. tests/apps/shared/ を、2つの確認用アプリのフォルダーに写す。
//     埋め込み（go:embed）は、別のモジュールのファイルを取り込めないためである。
package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	if err := run("."); err != nil {
		fmt.Fprintln(os.Stderr, "検証用の文書を用意できない:", err)
		os.Exit(1)
	}
}

func run(root string) error {
	data := filepath.Join(root, "tests", "testdata")
	shared := filepath.Join(root, "tests", "apps", "shared")
	generated := filepath.Join(data, "generated")

	docs := map[string]string{"standard.md": standard(), "large.md": large(), "mixed.md": mixed()}
	if err := os.RemoveAll(generated); err != nil {
		return err
	}
	if err := os.MkdirAll(generated, 0o755); err != nil {
		return err
	}
	for name, text := range docs {
		if err := os.WriteFile(filepath.Join(generated, name), []byte(text), 0o644); err != nil {
			return err
		}
	}

	to := filepath.Join(shared, "docs")
	if err := os.RemoveAll(to); err != nil {
		return err
	}
	// 埋め込むのは、文書、画像、基準フォルダーの外に置く画像だけにする。
	for _, name := range []string{"images", "outside"} {
		if err := copyDir(filepath.Join(data, name), filepath.Join(to, name)); err != nil {
			return err
		}
	}
	for _, dir := range []string{data, generated} {
		list, err := filepath.Glob(filepath.Join(dir, "*.md"))
		if err != nil {
			return err
		}
		if len(list) == 0 {
			return fmt.Errorf("文書がない: %s", dir)
		}
		for _, name := range list {
			if err := copyFile(name, filepath.Join(to, filepath.Base(name))); err != nil {
				return err
			}
		}
	}

	for _, app := range []string{"wailsv3", "wailsv2"} {
		dir := filepath.Join(root, "tests", "apps", app, "shared")
		if err := os.RemoveAll(dir); err != nil {
			return err
		}
		if err := copyDir(shared, dir); err != nil {
			return err
		}
	}
	return nil
}

func copyDir(from, to string) error {
	return filepath.WalkDir(from, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		return copyFile(path, filepath.Join(to, rel))
	})
}

func copyFile(from, to string) error {
	data, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	return os.WriteFile(to, data, 0o644)
}

// 段落に使う文。長さは約 400 バイトになる。
const sentence = "この段落は、描画時間を測るための文章です。**強調**と `コード` と [リンク](https://example.com/page) を含み、" +
	"日本語と English の両方の文字が入ります。文書の長さをそろえるために、同じ形の文を、番号だけを変えて繰り返します。"

// sections は、count 個の節を作る。最初の見出しは文書の題名で、合計の見出しは count+1 個になる。
// 節ごとの段落の数は、全体が size バイトに近づくように決める。
func sections(title string, count, codes, images, size int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", title)
	for i := 1; i <= count; i++ {
		fmt.Fprintf(&b, "## 節 %d\n\n", i)
		if i <= codes {
			fmt.Fprintf(&b, "```go\n// 節 %d の例\nfunc example%d(a, b int) int {\n\tif a > b {\n\t\treturn a - b\n\t}\n\treturn a + b*%d\n}\n```\n\n", i, i, i)
		}
		if i <= images {
			fmt.Fprintf(&b, "![画像 %d](images/s%d.png)\n\n", i, (i-1)%5+1)
		}
		fmt.Fprintf(&b, "| 項目 | 値 |\n| --- | ---: |\n| 番号 | %d |\n| 二乗 | %d |\n\n", i, i*i)
		for n := 1; n == 1 || b.Len() < size*i/count; n++ {
			fmt.Fprintf(&b, "段落 %d-%d。%s\n\n", i, n, sentence)
		}
	}
	return b.String()
}

// standard は、標準文書（約 100 KB。見出し50個、コードブロック30個、画像5枚）を作る。
func standard() string { return sections("標準文書", 49, 30, 5, 100_000) }

// large は、大規模文書（約 1 MB）を作る。
func large() string { return sections("大規模文書", 499, 300, 50, 1_000_000) }

// mixed は、標準文書に、Mermaid 2個、数式10個、PlantUML 2個（1個はクラス図）を加えたものを作る。
func mixed() string {
	var b strings.Builder
	b.WriteString(sections("図表入り文書", 49, 30, 5, 100_000))
	b.WriteString("```mermaid\nflowchart TD\n  A[開始] --> B{確認}\n  B -->|はい| C[終了]\n  B -->|いいえ| A\n```\n\n")
	b.WriteString("```mermaid\nsequenceDiagram\n  participant A as 利用者\n  participant B as アプリ\n  A->>B: 依頼\n  B-->>A: 結果\n```\n\n")
	for i := 1; i <= 10; i++ {
		fmt.Fprintf(&b, "$$\n\\sum_{k=1}^{%d} k^2 = \\frac{%d}{6}\n$$\n\n", i, i*(i+1)*(2*i+1))
	}
	b.WriteString("```plantuml\n@startuml\nAlice -> Bob: こんにちは\nBob --> Alice: はい\n@enduml\n```\n\n")
	b.WriteString("```plantuml\n@startuml\nclass Animal {\n  +name: String\n}\nclass Dog\nAnimal <|-- Dog\n@enduml\n```\n")
	return b.String()
}
