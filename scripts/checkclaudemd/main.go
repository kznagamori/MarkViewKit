// CLAUDE.md と .claude/rules/ の肥大化を確認するスクリプト。
//
// 手動の実行（リポジトリのルートで実行する）:
//
//	go run scripts/checkclaudemd/main.go
//
// エラーがある場合は終了コード 1 で終了する。警告だけの場合は 0 で終了する。
//
// -hook を付けると Claude Code の PostToolUse フックとして動く。
// go run はプログラムの終了コード 2 を 1 に変えてしまうため、
// フックでは終了コードを使わず、JSON を標準出力に書いて Claude に伝える。
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	claudeWarnLines = 200 // CLAUDE.md の目標の行数（超えると警告）
	claudeMaxLines  = 400 // CLAUDE.md の上限の行数（超えるとエラー）
	ruleMaxLines    = 100 // ルールファイルの上限の行数（超えるとエラー）

	claudeFile = "CLAUDE.md"
	rulesDir   = ".claude/rules"
)

type result struct {
	errors   []string
	warnings []string
}

func (r *result) errorf(file, format string, args ...any) {
	r.errors = append(r.errors, file+": "+fmt.Sprintf(format, args...))
}

func (r *result) warnf(file, format string, args ...any) {
	r.warnings = append(r.warnings, file+": "+fmt.Sprintf(format, args...))
}

func main() {
	hook := flag.Bool("hook", false, "Claude Code の PostToolUse フックとして実行する")
	flag.Parse()

	if *hook {
		runHook(os.Stdin, os.Stdout)
		return
	}

	r := check(".")
	for _, w := range r.warnings {
		fmt.Fprintln(os.Stderr, "警告: "+w)
	}
	for _, e := range r.errors {
		fmt.Fprintln(os.Stderr, "エラー: "+e)
	}
	if len(r.errors) > 0 {
		os.Exit(1)
	}
}

// runHook は、編集されたファイルが確認の対象の場合だけ確認する。
// 問題がなければ何も出力しない。
func runHook(in io.Reader, out io.Writer) {
	var input struct {
		Cwd       string `json:"cwd"`
		ToolInput struct {
			FilePath string `json:"file_path"`
		} `json:"tool_input"`
	}
	if err := json.NewDecoder(in).Decode(&input); err != nil {
		writeJSON(out, map[string]any{
			"decision": "block",
			"reason":   "CLAUDE.md の確認スクリプトが、フックの入力を読めませんでした: " + err.Error(),
		})
		return
	}

	root := os.Getenv("CLAUDE_PROJECT_DIR")
	if root == "" {
		root = input.Cwd
	}
	if !isTarget(root, input.ToolInput.FilePath) {
		return
	}

	r := check(root)
	output := map[string]any{}
	if len(r.errors) > 0 {
		output["decision"] = "block"
		output["reason"] = "CLAUDE.md の確認でエラーがあります。修正してください（上限は増やさない）。\n" +
			strings.Join(r.errors, "\n")
	}
	if len(r.warnings) > 0 {
		output["hookSpecificOutput"] = map[string]any{
			"hookEventName":     "PostToolUse",
			"additionalContext": "CLAUDE.md の確認の警告:\n" + strings.Join(r.warnings, "\n"),
		}
	}
	if len(output) > 0 {
		writeJSON(out, output)
	}
}

func writeJSON(out io.Writer, v any) {
	if err := json.NewEncoder(out).Encode(v); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// isTarget は、path が CLAUDE.md か .claude/rules/ 以下のファイルかを返す。
func isTarget(root, path string) bool {
	if path == "" {
		return false
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(root, path)
	}
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	// Windows と macOS はファイル名の大文字と小文字を区別しないため、小文字にして比べる。
	rel = strings.ToLower(filepath.ToSlash(rel))
	return rel == strings.ToLower(claudeFile) || strings.HasPrefix(rel, rulesDir+"/")
}

func check(root string) result {
	var r result
	checkClaude(root, &r)
	checkRules(root, &r)
	return r
}

func checkClaude(root string, r *result) {
	lines, err := readLines(filepath.Join(root, claudeFile))
	if err != nil {
		r.errorf(claudeFile, "読み込めません: %v", err)
		return
	}
	switch n := len(lines); {
	case n > claudeMaxLines:
		r.errorf(claudeFile, "%d 行あります。上限の %d 行を超えています", n, claudeMaxLines)
	case n > claudeWarnLines:
		r.warnf(claudeFile, "%d 行あります。目標の %d 行を超えています（上限は %d 行）", n, claudeWarnLines, claudeMaxLines)
	}
	for _, i := range importLines(lines) {
		r.errorf(claudeFile, "%d 行目に @ によるファイルの取り込みがあります。パスはバッククォートで囲んでください", i)
	}
}

func checkRules(root string, r *result) {
	dir := filepath.Join(root, filepath.FromSlash(rulesDir))
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// Claude Code がルールとして読み込むのは .md ファイルだけ。
		if d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".md") {
			return nil
		}
		name := path
		if rel, err := filepath.Rel(root, path); err == nil {
			name = filepath.ToSlash(rel)
		}
		lines, err := readLines(path)
		if err != nil {
			r.errorf(name, "読み込めません: %v", err)
			return nil
		}
		if n := len(lines); n > ruleMaxLines {
			r.errorf(name, "%d 行あります。上限の %d 行を超えています", n, ruleMaxLines)
		}
		if !hasPaths(lines) {
			r.errorf(name, "先頭のフロントマターに、対象のファイルを指定する paths がありません")
		}
		return nil
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		r.errorf(rulesDir, "読み込めません: %v", err)
	}
}

// readLines は、ファイルを行に分けて返す。末尾の改行は行数に含めない。
func readLines(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	text := strings.TrimPrefix(string(data), "\ufeff")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.TrimSuffix(text, "\n")
	if text == "" {
		return nil, nil
	}
	return strings.Split(text, "\n"), nil
}

// importLines は、@ によるファイルの取り込みがある行の番号を返す。
// Claude Code と同じく、コードブロックとコードスパンの中は対象にしない。
func importLines(lines []string) []int {
	var found []int
	fence := "" // 開いているコードブロックの開始記号
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if fence != "" {
			// 開始と同じ記号が同じ数以上だけ並ぶ行で閉じる。
			if strings.HasPrefix(trimmed, fence) && strings.Trim(trimmed, fence[:1]) == "" {
				fence = ""
			}
			continue
		}
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			fence = trimmed[:len(trimmed)-len(strings.TrimLeft(trimmed, trimmed[:1]))]
			continue
		}
		if hasImport(removeCodeSpans(line)) {
			found = append(found, i+1)
		}
	}
	return found
}

// removeCodeSpans は、同じ数のバッククォートで囲まれた部分を空白に置き換える。
func removeCodeSpans(line string) string {
	var b strings.Builder
	for {
		start := strings.IndexByte(line, '`')
		if start < 0 {
			break
		}
		n := backticks(line[start:])
		b.WriteString(line[:start])
		rest := line[start+n:]
		end := -1
		for i := 0; i < len(rest); {
			if rest[i] != '`' {
				i++
				continue
			}
			m := backticks(rest[i:])
			if m == n {
				end = i
				break
			}
			i += m
		}
		if end < 0 {
			// 閉じていないバッククォートは、ただの文字として扱う。
			b.WriteString(line[start : start+n])
			line = rest
			continue
		}
		b.WriteByte(' ')
		line = rest[end+n:]
	}
	b.WriteString(line)
	return b.String()
}

func backticks(s string) int {
	return len(s) - len(strings.TrimLeft(s, "`"))
}

// hasImport は、「@パス」の形の記述があるかを返す。
// 直前が英数字などの場合（メールアドレスなど）は取り込みとみなさない。
func hasImport(line string) bool {
	prev := ' '
	for i, c := range line {
		if c == '@' && !isWordRune(prev) {
			next, size := utf8.DecodeRuneInString(line[i+1:])
			if size > 0 && !unicode.IsSpace(next) {
				return true
			}
		}
		prev = c
	}
	return false
}

func isWordRune(c rune) bool {
	return c < utf8.RuneSelf && (unicode.IsLetter(c) || unicode.IsDigit(c) || strings.ContainsRune("._-+", c))
}

// hasPaths は、先頭のフロントマターに、値のある paths があるかを返す。
func hasPaths(lines []string) bool {
	if len(lines) == 0 || strings.TrimRight(lines[0], " \t") != "---" {
		return false
	}
	found, inPaths := false, false
	for _, line := range lines[1:] {
		if strings.TrimRight(line, " \t") == "---" {
			return found
		}
		trimmed := strings.TrimSpace(line)
		if value, ok := strings.CutPrefix(line, "paths:"); ok {
			// 「paths: "a,b"」の形式は、この行で値がそろう。
			value = strings.TrimSpace(value)
			inPaths = value == "" || strings.HasPrefix(value, "#")
			if !inPaths && strings.Trim(value, `[]"' `) != "" {
				found = true
			}
			continue
		}
		if !inPaths || trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if item, ok := strings.CutPrefix(trimmed, "-"); ok {
			if strings.Trim(item, `"' `) != "" {
				found = true
			}
			continue
		}
		inPaths = false
	}
	// フロントマターが閉じていない。
	return false
}
