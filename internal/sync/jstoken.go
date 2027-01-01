package sync

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// jsKind は、JavaScript の字句の種類。
type jsKind int

const (
	jsWord     jsKind = iota // 識別子、予約語、数
	jsString                 // 引用符で囲んだ文字列
	jsTemplate               // テンプレート文字列。${ } の中も含めて1つの字句とする
	jsRegexp                 // 正規表現。フラグも含む
	jsPunct                  // 記号
)

// jsToken は、JavaScript の字句。
type jsToken struct {
	kind jsKind
	text string // 元の文字
	pos  int    // 先頭からのバイト数
}

// is は、記号か語が text と一致するかを返す。文字列などの中身とは比べない。
func (t jsToken) is(text string) bool {
	return (t.kind == jsPunct || t.kind == jsWord) && t.text == text
}

// stringValue は、文字列の中身を返す。エスケープを含むものは読まず、false を返す。
func (t jsToken) stringValue() (string, bool) {
	if t.kind != jsString || strings.Contains(t.text, `\`) {
		return "", false
	}
	return t.text[1 : len(t.text)-1], true
}

// jsPuncts は、2文字以上の記号。長いものから順に調べる。
var jsPuncts = []string{
	">>>=",
	"...", "===", "!==", "**=", "<<=", ">>=", ">>>", "&&=", "||=", "??=",
	"=>", "==", "!=", "<=", ">=", "&&", "||", "??", "?.", "++", "--", "**", "<<", ">>",
	"+=", "-=", "*=", "/=", "%=", "&=", "|=", "^=",
}

// jsBeforeRegexp は、直後の / が正規表現の始まりになる予約語。
var jsBeforeRegexp = []string{
	"await", "case", "default", "delete", "do", "else", "extends", "in", "instanceof",
	"new", "of", "return", "throw", "typeof", "void", "yield",
}

// scanJS は、JavaScript を字句に分ける。コメントは除く。
// 構文の全体は調べず、字句が閉じていない場合だけをエラーにする。
func scanJS(src string) ([]jsToken, error) {
	s := &jsScanner{src: src}
	return s.scan(false)
}

// jsLine は、pos の行番号を返す。
func jsLine(src string, pos int) int { return strings.Count(src[:pos], "\n") + 1 }

// jsScanner は、読んでいる位置を持つ。
type jsScanner struct {
	src string
	pos int
}

// unclosed は、start から始まるものが閉じていないエラーを作る。
func (s *jsScanner) unclosed(what string, start int) error {
	return fmt.Errorf("%d行目の%sが閉じていません", jsLine(s.src, start), what)
}

// scan は、終わりまでの字句を返す。
// nested なら、テンプレート文字列の ${ の直後から、対応する } の直後までを読む。
func (s *jsScanner) scan(nested bool) ([]jsToken, error) {
	var tokens []jsToken
	begin, depth := s.pos, 0
	for {
		if err := s.skipSpace(); err != nil {
			return nil, err
		}
		if s.pos == len(s.src) {
			if nested {
				return nil, s.unclosed("テンプレート文字列の ${", begin)
			}
			return tokens, nil
		}
		start := s.pos
		kind, err := s.next(tokens)
		if err != nil {
			return nil, err
		}
		t := jsToken{kind, s.src[start:s.pos], start}
		if t.is("{") {
			depth++
		} else if t.is("}") {
			if nested && depth == 0 {
				return tokens, nil
			}
			depth--
		}
		tokens = append(tokens, t)
	}
}

// next は、字句を1つ読み進めて、その種類を返す。before は、それより前の字句。
func (s *jsScanner) next(before []jsToken) (jsKind, error) {
	c := s.src[s.pos]
	switch {
	case c == '"' || c == '\'':
		return jsString, s.skipString(c)
	case c == '`':
		return jsTemplate, s.skipTemplate()
	case c == '/' && regexpAllowed(before):
		return jsRegexp, s.skipRegexp()
	case isDigitAt(s.src, s.pos) || c == '.' && isDigitAt(s.src, s.pos+1):
		s.skipNumber()
		return jsWord, nil
	case s.wordRune() > 0:
		s.skipWord()
		return jsWord, nil
	}
	s.pos += punctLen(s.src[s.pos:])
	return jsPunct, nil
}

// punctLen は、rest の先頭にある記号の長さを返す。
func punctLen(rest string) int {
	for _, p := range jsPuncts {
		// a?.5:b の ?. は、1つの記号ではない。
		if strings.HasPrefix(rest, p) && !(p == "?." && isDigitAt(rest, len(p))) {
			return len(p)
		}
	}
	return 1
}

// regexpAllowed は、before に続く / が、割り算ではなく正規表現の始まりかを、直前の字句で判断する。
func regexpAllowed(before []jsToken) bool {
	if len(before) == 0 {
		return true
	}
	last := before[len(before)-1]
	switch last.kind {
	case jsPunct:
		return !slices.Contains([]string{")", "]", "}", "++", "--"}, last.text)
	case jsWord:
		if len(before) > 1 {
			// a.return のような、予約語と同じ名前のプロパティ。
			if p := before[len(before)-2]; p.is(".") || p.is("?.") {
				return false
			}
		}
		return slices.Contains(jsBeforeRegexp, last.text)
	}
	return false
}

// skipSpace は、空白とコメントを読み飛ばす。
func (s *jsScanner) skipSpace() error {
	for s.pos < len(s.src) {
		rest := s.src[s.pos:]
		if strings.HasPrefix(rest, "//") {
			end := strings.IndexAny(rest, "\r\n\u2028\u2029")
			if end < 0 {
				end = len(rest)
			}
			s.pos += end
			continue
		}
		if strings.HasPrefix(rest, "/*") {
			end := strings.Index(rest[2:], "*/")
			if end < 0 {
				return s.unclosed("コメント", s.pos)
			}
			s.pos += 2 + end + 2
			continue
		}
		r, size := utf8.DecodeRuneInString(rest)
		if !isJSSpace(r) {
			break
		}
		s.pos += size
	}
	return nil
}

// skipString は、quote で囲んだ文字列を読み飛ばす。
func (s *jsScanner) skipString(quote byte) error {
	start := s.pos
	for s.pos++; s.pos < len(s.src); s.pos++ {
		switch s.src[s.pos] {
		case quote:
			s.pos++
			return nil
		case '\\':
			s.pos++
			// 行の継続の CRLF は、2文字で1つの改行とする。
			if strings.HasPrefix(s.src[s.pos:], "\r\n") {
				s.pos++
			}
		case '\r', '\n':
			return s.unclosed("文字列", start)
		}
	}
	return s.unclosed("文字列", start)
}

// skipTemplate は、テンプレート文字列を、${ } の中も含めて読み飛ばす。
func (s *jsScanner) skipTemplate() error {
	start := s.pos
	s.pos++
	for s.pos < len(s.src) {
		switch {
		case s.src[s.pos] == '`':
			s.pos++
			return nil
		case s.src[s.pos] == '\\':
			s.pos = min(s.pos+2, len(s.src))
		case strings.HasPrefix(s.src[s.pos:], "${"):
			s.pos += 2
			if _, err := s.scan(true); err != nil {
				return err
			}
		default:
			s.pos++
		}
	}
	return s.unclosed("テンプレート文字列", start)
}

// skipRegexp は、正規表現を、フラグも含めて読み飛ばす。[ ] の中の / では終わらない。
func (s *jsScanner) skipRegexp() error {
	start := s.pos
	class := false
	for s.pos++; s.pos < len(s.src); s.pos++ {
		switch s.src[s.pos] {
		case '[':
			class = true
		case ']':
			class = false
		case '/':
			if !class {
				s.pos++
				s.skipWord()
				return nil
			}
		case '\\':
			s.pos++
			if s.pos < len(s.src) && (s.src[s.pos] == '\r' || s.src[s.pos] == '\n') {
				return s.unclosed("正規表現", start)
			}
		case '\r', '\n':
			return s.unclosed("正規表現", start)
		}
	}
	return s.unclosed("正規表現", start)
}

// skipNumber は、数を読み飛ばす。小数点は1つだけ、符号は指数の直後だけを、数の一部とする。
func (s *jsScanner) skipNumber() {
	rest := s.src[s.pos:]
	prefixed := len(rest) > 1 && rest[0] == '0' && strings.ContainsRune("xXoObB", rune(rest[1]))
	point := prefixed
	for s.pos < len(s.src) {
		c := s.src[s.pos]
		switch {
		case c == '.' && !point:
			point = true
			s.pos++
		case (c == 'e' || c == 'E') && !prefixed:
			point = true
			s.pos++
			if s.pos < len(s.src) && (s.src[s.pos] == '+' || s.src[s.pos] == '-') {
				s.pos++
			}
		default:
			size := s.wordRune()
			if size == 0 {
				return
			}
			s.pos += size
		}
	}
}

// skipWord は、識別子に使える文字を読み飛ばす。
func (s *jsScanner) skipWord() {
	for size := s.wordRune(); size > 0; size = s.wordRune() {
		s.pos += size
	}
}

// wordRune は、今の位置が識別子に使える文字なら、その長さを返す。なければ 0 を返す。
// 非公開の名前の # と、エスケープの \ も、識別子の文字とする。
func (s *jsScanner) wordRune() int {
	r, size := utf8.DecodeRuneInString(s.src[s.pos:])
	switch {
	case size == 0:
		return 0
	case r >= utf8.RuneSelf:
		if isJSSpace(r) {
			return 0
		}
		return size
	case 'a' <= r && r <= 'z', 'A' <= r && r <= 'Z', '0' <= r && r <= '9', strings.ContainsRune(`_$#\`, r):
		return size
	}
	return 0
}

// isDigitAt は、s の i バイト目が数字かを返す。
func isDigitAt(s string, i int) bool { return i < len(s) && '0' <= s[i] && s[i] <= '9' }

// isJSSpace は、JavaScript の空白か改行かを返す。
func isJSSpace(r rune) bool { return unicode.IsSpace(r) || r == '\ufeff' }
