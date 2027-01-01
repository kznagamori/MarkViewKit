package licenses

import (
	"fmt"
	"io/fs"
	"os"
)

// Module は、生成ライブラリのビルドに使う Go のモジュール。
type Module struct {
	Path    string
	Version string
	Dir     string // 取得した内容のあるフォルダー
}

// Scan は、生成ライブラリに含まれる第三者のソフトウェアをすべて調べる（D-38）。
// source は同期元のルート、tag はそのタグ。記載の漏れは err、ライセンスの問題はすべて集めて problems で返す。
func Scan(source fs.FS, tag string, modules []Module, supplements []Supplement) (list []Software, problems []Problem, err error) {
	add := func(s Software) {
		resolved, problem := Resolve(s, "", supplements)
		if problem != nil {
			problems = append(problems, *problem)
			return
		}
		list = append(list, resolved)
	}

	text, err := fs.ReadFile(source, "LICENSE")
	if err != nil {
		return nil, nil, fmt.Errorf("go_MarkView のライセンス文書を読めません: %w", err)
	}
	add(Software{Group: GroupUpstream, Name: "go_MarkView", Version: tag, Documents: []Document{{Name: "LICENSE", Role: RoleLicense, Text: text}}})

	for _, m := range modules {
		docs, err := SelectDocuments(os.DirFS(m.Dir))
		if err != nil {
			return nil, nil, fmt.Errorf("%s %s のライセンス文書を読めません: %w", m.Path, m.Version, err)
		}
		add(Software{Group: GroupModule, Name: m.Path, Version: m.Version, Documents: docs})
	}

	vendor, err := fs.Sub(source, "frontend/vendor")
	if err != nil {
		return nil, nil, err
	}
	bundled, bundledProblems, err := ScanBundled(vendor, supplements)
	if err != nil {
		return nil, nil, err
	}
	list, problems = append(list, bundled...), append(problems, bundledProblems...)

	entries, err := ReadEntries(source)
	if err != nil {
		return nil, nil, err
	}
	for _, e := range entries {
		add(Software{Group: GroupBundled, Name: e.Name, Version: e.Version, Documents: []Document{{Name: "LICENSE", Role: RoleLicense, Text: e.Text}}})
	}
	return list, problems, nil
}
