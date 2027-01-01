package main

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// step は、テストの手順の表の1行を表す。
type step struct {
	Number   int
	Action   string
	Expected string
}

// testCase は、手動テストの1つの ID を表す。
type testCase struct {
	ID           string
	Title        string
	Requirements string
	Design       string
	Target       string
	Precondition string
	Notes        string // 手順の表の後に書かれた、後処理と注意
	ManualReason string
	Steps        []step
}

var (
	headingPattern = regexp.MustCompile(`^## (T-\d+) (.+)$`)
	bulletPattern  = regexp.MustCompile(`^- \*\*(.+?)\*\*:(.*)$`)
	linkPattern    = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	summaryPattern = regexp.MustCompile(`^\[(T-\d+)\]\(`)
)

// plain は、Markdown の装飾を除いた文字列を返す。
// コードスパンの中は、書かれたとおりに残し、外側だけからリンクと強調を除く。
func plain(s string) string {
	parts := strings.Split(strings.TrimSpace(s), "`")
	// バッククォートの数が奇数の場合は対応が取れないので、全体を地の文として扱う。
	if len(parts)%2 == 0 {
		parts = []string{strings.Join(parts, "`")}
	}
	for i := 0; i < len(parts); i += 2 {
		parts[i] = linkPattern.ReplaceAllString(parts[i], "$1")
		parts[i] = strings.ReplaceAll(parts[i], "**", "")
		parts[i] = strings.ReplaceAll(parts[i], "<br>", "\n")
	}
	return strings.Join(parts, "")
}

// cells は、表の1行をセルに分ける。`\|` は区切りにしない。
func cells(line string) []string {
	const escaped = "\x00"
	line = strings.ReplaceAll(strings.TrimSpace(line), `\|`, escaped)
	line = strings.TrimSuffix(strings.TrimPrefix(line, "|"), "|")
	result := strings.Split(line, "|")
	for i := range result {
		result[i] = strings.TrimSpace(strings.ReplaceAll(result[i], escaped, "|"))
	}
	return result
}

// parseSpec は、手動テストの仕様書（システムテストか E2E テスト）を読み取る。
// 読み落とした内容のあるファイルを作らないように、想定しない書き方はエラーにする。
func parseSpec(markdown string) ([]testCase, error) {
	var (
		tests   []testCase
		current *testCase
		// summary は、冒頭の一覧の ID と「手動で行う理由」。
		summary = map[string]string{}
		listed  []string
		inTable bool
		field   *string // 読んでいる箇条書き（要求、準備など）の値。箇条書きの外では nil
	)

	lines := strings.Split(strings.ReplaceAll(markdown, "\r\n", "\n"), "\n")
	for n, line := range lines {
		fail := func(format string, args ...any) error {
			return fmt.Errorf("%d行目: %s", n+1, fmt.Sprintf(format, args...))
		}

		if strings.HasPrefix(line, "## ") {
			current, inTable, field = nil, false, nil
			if m := headingPattern.FindStringSubmatch(line); m != nil {
				tests = append(tests, testCase{ID: m[1], Title: plain(m[2])})
				current = &tests[len(tests)-1]
			} else if strings.HasPrefix(line, "## T-") {
				return nil, fail("テストの見出しを読み取れません: %s", line)
			}
			continue
		}

		if current == nil {
			if strings.HasPrefix(line, "|") {
				c := cells(line)
				if m := summaryPattern.FindStringSubmatch(c[0]); m != nil {
					if len(c) != 4 {
						return nil, fail("一覧の列が4つではありません")
					}
					summary[m[1]] = plain(c[3])
					listed = append(listed, m[1])
				}
			}
			continue
		}

		switch {
		case strings.HasPrefix(line, "|"):
			field = nil
			c := cells(line)
			if len(c) != 3 {
				return nil, fail("%s の手順の表の列が3つではありません", current.ID)
			}
			if c[0] == "手順" {
				inTable = true
				continue
			}
			if !inTable {
				return nil, fail("%s の手順の表に見出しの行がありません", current.ID)
			}
			if strings.Trim(c[0], "-: ") == "" {
				continue
			}
			number, err := strconv.Atoi(c[0])
			if err != nil || number != len(current.Steps)+1 {
				return nil, fail("%s の手順の番号が順になっていません: %q", current.ID, c[0])
			}
			current.Steps = append(current.Steps, step{number, plain(c[1]), plain(c[2])})

		case bulletPattern.MatchString(line):
			m := bulletPattern.FindStringSubmatch(line)
			value := plain(m[2])
			switch m[1] {
			case "要求":
				field = &current.Requirements
			case "仕様":
				field = &current.Design
			case "対象":
				field = &current.Target
			case "準備":
				field = &current.Precondition
			default:
				return nil, fail("%s に、扱っていない項目「%s」があります", current.ID, m[1])
			}
			*field = value

		case strings.TrimSpace(line) == "":
			field = nil

		// 箇条書きの1段下の項目は、上の項目の値に行として加える。
		case field != nil && strings.HasPrefix(line, "  - "):
			if *field != "" {
				*field += "\n"
			}
			*field += "・" + plain(strings.TrimPrefix(line, "  - "))

		default:
			if field != nil {
				return nil, fail("%s の箇条書きの続きは読み取れません", current.ID)
			}
			if current.Notes != "" {
				current.Notes += "\n"
			}
			current.Notes += plain(line)
		}
	}

	if len(tests) == 0 {
		return nil, errors.New("テストが1件もありません")
	}
	if len(tests) != len(listed) {
		return nil, fmt.Errorf("一覧のテスト（%d件）と、本文のテスト（%d件）の数が違います", len(listed), len(tests))
	}
	for i := range tests {
		t := &tests[i]
		if t.ID != listed[i] {
			return nil, fmt.Errorf("一覧と本文で、テストの並びが違います: %s と %s", listed[i], t.ID)
		}
		t.ManualReason = summary[t.ID]
		if t.Requirements == "" || t.Target == "" || len(t.Steps) == 0 {
			return nil, fmt.Errorf("%s の要求、対象、手順のどれかがありません", t.ID)
		}
	}
	return tests, nil
}
