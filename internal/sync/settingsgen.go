package sync

import (
	"bytes"
	"fmt"
	"go/format"
	"regexp"
	"strings"
)

// settingItems は、Settings の項目（D-20）と、同期元のキーの対応。
var settingItems = []struct{ name, key, title string }{
	{"Theme", "theme", "テーマ"},
	{"GitHubView", "gitHubView", "GitHub view "},
	{"MermaidStyle", "mermaidTheme", "Mermaid の見た目"},
	{"MermaidColor", "mermaidColor", "Mermaid の色"},
	{"PlantUMLStyle", "plantumlTheme", "PlantUML の見た目"},
	{"PlantUMLColor", "plantumlColor", "PlantUML の色"},
	{"WaveDromStyle", "wavedromTheme", "WaveDrom の見た目"},
	{"FrontMatter", "frontMatter", "Front Matter "},
}

// constantValue は、定数の名前の後ろに付けられる値。
var constantValue = regexp.MustCompile(`^[a-z][A-Za-z0-9]*$`)

// publicValue は、同期元の値を、Settings で使う値にする。
func publicValue(key, value string) string {
	switch {
	case key == "gitHubView":
		return map[string]string{"true": "on", "false": "off"}[value]
	case value == "" && (key == "mermaidColor" || key == "plantumlColor"):
		return "none"
	}
	return value
}

// constantName は、値の定数の名前を返す（D-20）。
func constantName(item, value string) string {
	if value == "github" {
		return item + "GitHub"
	}
	return item + strings.ToUpper(value[:1]) + value[1:]
}

// settingsCode は、使える値と既定値を持つ settings_gen.go を作る。
func settingsCode(s *upstreamSettings) ([]byte, error) {
	var constants, defaults, lists bytes.Buffer
	for _, item := range settingItems {
		seen := map[string]bool{}
		var names []string
		fmt.Fprintf(&constants, "// %sに使える値。\nconst (\n", item.title)
		for _, v := range s.values[item.key] {
			if item.key == "theme" && v == "" { // OS の設定に従うことを示し、選べる値ではない
				continue
			}
			value := publicValue(item.key, v)
			if !constantValue.MatchString(value) {
				return nil, fmt.Errorf("%s の値 %q から、定数の名前を作れません", item.key, value)
			}
			name := constantName(item.name, value)
			if seen[name] {
				return nil, fmt.Errorf("%s の値 %q の定数の名前が、ほかの値と重なります", item.key, value)
			}
			seen[name] = true
			names = append(names, name)
			fmt.Fprintf(&constants, "%s = %q\n", name, value)
		}
		constants.WriteString(")\n\n")
		fmt.Fprintf(&lists, "%q: {%s},\n", item.name, strings.Join(names, ", "))

		value := publicValue(item.key, s.defaults[item.key])
		if value == "" { // テーマの空文字
			fmt.Fprintf(&defaults, "default%s = \"\" // OS の設定に従う\n", item.name)
		} else {
			fmt.Fprintf(&defaults, "default%s = %s\n", item.name, constantName(item.name, value))
		}
	}
	code := fmt.Sprintf("%s\n\npackage markview\n\n%s// 同期元の既定値。\nconst (\n%s)\n\n"+
		"// settingValues は、Settings の項目ごとの、使える値。\nvar settingValues = map[string][]string{\n%s}\n",
		generatedMark, &constants, &defaults, &lists)
	return format.Source([]byte(code))
}
