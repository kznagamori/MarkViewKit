package licenses

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// allowedLicenses は、許容するライセンスの種類。複数の種類を並べるときの順でもある（D-38、D-39）。
var allowedLicenses = []string{"MIT", "BSD-2-Clause", "BSD-3-Clause", "Apache-2.0", "ISC", "OFL-1.1", "EPL-2.0"}

// ---- 種類の判定 ----

var (
	spdxLine = regexp.MustCompile(`(?im)SPDX-License-Identifier:[ \t]*([^\r\n]+)`)
	spdxEnd  = regexp.MustCompile(`\s*(\*/|-->).*$`)

	// commentMark は、行頭のコメントと引用の記号。
	commentMark = regexp.MustCompile(`^\s*(?:(?:/\*+|\*+/|\*+|//+|#+|;+|>+|<!--|--+>?)(?:\s+|$))?`)
	quoteMarks  = strings.NewReplacer(`"`, "", "'", "", "`", "", "“", "", "”", "", "‘", "", "’", "", "«", "", "»", "")
)

// traits は、種類ごとの特徴となる文。整えた後の文書に、すべてがあれば、その種類とする。
var traits = []struct {
	name     string
	patterns []*regexp.Regexp
}{
	{"MIT", phrases(
		`permission is hereby granted, free of charge, to any person obtaining a copy of this software and associated documentation files`,
		`the above copyright notice and this permission notice shall be included in all copies or substantial portions of the software`,
		`the software is provided as is, without warranty of any kind`)},
	{"Apache-2.0", phrases(`licensed under the apache license, version 2\.0`)},
	{"Apache-2.0", apacheFullText},
	{"ISC", phrases(
		`permission to use, copy, modify,? (?:and/or|and) distribute this software for any purpose with or without fee is hereby granted, provided that the above copyright notice and this permission notice appear in all copies`,
		`the software is provided as is and .{1,120}? disclaims? all warranties`)},
	{"OFL-1.1", phrases(
		`sil open font license version 1\.1`,
		`permission is hereby granted, free of charge, to any person obtaining a copy of the font software`,
		`the font software is provided as is, without warranty of any kind`)},
	{"EPL-2.0", phrases(
		`eclipse public license - v 2\.0`,
		`the accompanying program is provided under the terms of this eclipse public license`)},
	{"MPL-2.0", phrases(`mozilla public license,? (?:version |v\. ?)2\.0`)},
	{"GPL-3.0", phrases(`gnu general public license version 3, 29 june 2007`)},
	{"GPL-2.0", phrases(`gnu general public license version 2, june 1991`)},
	{"LGPL-3.0", phrases(`gnu lesser general public license version 3, 29 june 2007`)},
	{"LGPL-2.1", phrases(`gnu lesser general public license version 2\.1, february 1999`)},
	{"AGPL-3.0", phrases(`gnu affero general public license version 3, 19 november 2007`)},
}

// apacheFullText は、Apache-2.0 の全文の特徴。短い告知文は当てはまらない。
var apacheFullText = phrases(
	`apache license version 2\.0, january 2004`,
	`terms and conditions for use, reproduction, and distribution`,
	`9\. accepting warranty or additional liability`)

var (
	bsdGrant      = regexp.MustCompile(`redistribution and use in source and binary forms, with or without modification, are permitted provided that the following conditions are met`)
	bsdSource     = regexp.MustCompile(`redistributions of source code must retain the above copyright notice`)
	bsdBinary     = regexp.MustCompile(`redistributions in binary form must reproduce the above copyright notice`)
	bsdDisclaimer = regexp.MustCompile(`this software is provided by .{1,300}? as is and any express or implied warranties`)
	// 第3条の名前の部分は、どの名前でも認める。
	bsdThird  = regexp.MustCompile(`neither the names? of .{1,300}? may be used to endorse or promote products derived from|the names? of .{1,300}? may not be used to endorse or promote products derived from`)
	bsdAdvert = regexp.MustCompile(`all advertising materials mentioning features or use of this software must display`)

	// gnuNotice は、全文のない、GNU のライセンスの告知文。
	gnuNotice = regexp.MustCompile(`(?:under the terms of|licensed under|subject to) the (?:terms of the )?gnu (lesser |library |affero )?general public license`)
)

func phrases(list ...string) []*regexp.Regexp {
	compiled := make([]*regexp.Regexp, len(list))
	for i, p := range list {
		compiled[i] = regexp.MustCompile(p)
	}
	return compiled
}

// Detect は、文書からライセンスの種類を決める。特定できなければ ok は false。
func Detect(text []byte) (expr string, ok bool) {
	var found []string
	for _, m := range spdxLine.FindAllSubmatch(text, -1) {
		if e := strings.TrimSpace(spdxEnd.ReplaceAllString(string(m[1]), "")); e != "" && !slices.Contains(found, e) {
			found = append(found, e)
		}
	}
	switch {
	case len(found) == 1:
		return found[0], true
	case len(found) > 1:
		return "(" + strings.Join(found, ") AND (") + ")", true
	}

	plain := plainText(text)
	add := func(name string) {
		if !slices.Contains(found, name) {
			found = append(found, name)
		}
	}
	for _, t := range traits {
		if matchesAll(plain, t.patterns) {
			add(t.name)
		}
	}
	if matchesAll(plain, []*regexp.Regexp{bsdGrant, bsdSource, bsdBinary, bsdDisclaimer}) {
		third := len(bsdThird.FindAllString(plain, -1))
		switch {
		case bsdAdvert.MatchString(plain):
			add("BSD-4-Clause")
		case third > 0:
			add("BSD-3-Clause")
		}
		// 第3条のない BSD の条文も並んでいる場合は、両方を数える。
		if third < len(bsdGrant.FindAllString(plain, -1)) {
			add("BSD-2-Clause")
		}
	}
	// EPL-2.0 が副次的なライセンスとして挙げる名前は、告知文とみなさない。
	isGNU := func(name string) bool { return strings.Contains(name, "GPL-") }
	if !slices.Contains(found, "EPL-2.0") && !slices.ContainsFunc(found, isGNU) {
		for _, m := range gnuNotice.FindAllStringSubmatch(plain, -1) {
			add(map[string]string{"": "GPL", "lesser ": "LGPL", "library ": "LGPL", "affero ": "AGPL"}[m[1]])
		}
	}
	if len(found) == 0 {
		return "", false
	}
	return strings.Join(sortLicenses(found), " AND "), true
}

// isApacheFullText は、文書に Apache-2.0 の全文があるかを返す。
func isApacheFullText(text []byte) bool { return matchesAll(plainText(text), apacheFullText) }

func matchesAll(text string, patterns []*regexp.Regexp) bool {
	for _, p := range patterns {
		if !p.MatchString(text) {
			return false
		}
	}
	return true
}

// plainText は、行頭のコメントの記号、空白、大文字と小文字、引用符の違いをそろえ、著作権表示の行を除く。
func plainText(text []byte) string {
	var b strings.Builder
	for line := range strings.Lines(string(text)) {
		line = commentMark.ReplaceAllString(line, "")
		if isCopyrightLine(line) {
			continue
		}
		for _, word := range strings.Fields(quoteMarks.Replace(strings.ToLower(line))) {
			if b.Len() > 0 {
				b.WriteByte(' ')
			}
			b.WriteString(word)
		}
	}
	return b.String()
}

// sortLicenses は、許容する種類を一覧の順に、ほかを名前の順に並べる。
func sortLicenses(names []string) []string {
	rank := func(name string) int {
		if i := slices.Index(allowedLicenses, name); i >= 0 {
			return i
		}
		return len(allowedLicenses)
	}
	slices.SortFunc(names, func(a, b string) int {
		if d := rank(a) - rank(b); d != 0 {
			return d
		}
		return strings.Compare(a, b)
	})
	return names
}

// ---- 種類の式 ----

var exprToken = regexp.MustCompile(`[()]|[^\s()]+`)

// Evaluate は、種類の式を判断し、記載する式と、許容するかを返す。
// 許容しない式と、読めない式は、元の式をそのまま返す。
func Evaluate(expr string) (recorded string, allowed bool) {
	names, ok := evaluate(expr)
	if !ok {
		return expr, false
	}
	return strings.Join(names, " AND "), true
}

// evaluate は、記載する種類を、式の中の順に返す。
func evaluate(expr string) ([]string, bool) {
	p := exprParser{tokens: exprToken.FindAllString(expr, -1)}
	names, allowed := p.or()
	return names, allowed && !p.failed && len(p.tokens) == 0
}

// exprParser は、SPDX の式を読む。AND は OR より強く結び付く。
type exprParser struct {
	tokens []string
	failed bool
}

// take は、次の語が word（大文字と小文字を区別しない）なら読み進める。
func (p *exprParser) take(word string) bool {
	if len(p.tokens) == 0 || !strings.EqualFold(p.tokens[0], word) {
		return false
	}
	p.tokens = p.tokens[1:]
	return true
}

// or は、許容するもののうち、最初に現れるものを選ぶ。
func (p *exprParser) or() ([]string, bool) {
	names, allowed := p.and()
	for p.take("OR") {
		if n, ok := p.and(); ok && !allowed {
			names, allowed = n, true
		}
	}
	return names, allowed
}

// and は、すべてを許容する場合だけ許容する。
func (p *exprParser) and() ([]string, bool) {
	names, allowed := p.term()
	for p.take("AND") {
		more, ok := p.term()
		allowed = allowed && ok
		for _, n := range more {
			if !slices.Contains(names, n) {
				names = append(names, n)
			}
		}
	}
	return names, allowed
}

func (p *exprParser) term() ([]string, bool) {
	if p.take("(") {
		names, allowed := p.or()
		if !p.take(")") {
			p.failed = true
		}
		return names, allowed
	}
	if len(p.tokens) == 0 || p.tokens[0] == ")" {
		p.failed = true
		return nil, false
	}
	name := p.tokens[0]
	p.tokens = p.tokens[1:]
	if p.take("WITH") { // 例外の付いた種類は、一覧にないので許容しない
		if len(p.tokens) == 0 {
			p.failed = true
			return nil, false
		}
		p.tokens = p.tokens[1:]
		return nil, false
	}
	return []string{name}, slices.Contains(allowedLicenses, name)
}

// ---- 著作権表示 ----

var (
	// copyrightForm は、記入用のひな形の目印。
	copyrightForm = regexp.MustCompile(`(?i)[\[<{]\s*(?:yyyy|year|dates?|name|full ?name|(?:additional )?copyright|owner|holder|author)`)
	// copyrightWord は、Copyright の語と、その後の (c)、コロン、by。後ろに権利者の名前が続く。
	copyrightWord = regexp.MustCompile(`(?i)\bcopyright\b((?:\s*(?:\(c\)|©|:|by\b))*)\s*`)
	// copyrightSign は、(c) か © だけの表示。
	copyrightSign = regexp.MustCompile(`(?i)(\(c\)|©)\s*`)
	// copyrightYears は、年と、その区切り。
	copyrightYears = regexp.MustCompile(`^(?:[12]\d{3}(?:\s*[-–—,/]\s*(?:\d{2,4}|present|now)\b)*\+?[\s,.:;]*)+`)
)

// notHolder は、Copyright の次にあっても、権利者の名前ではない語。
var notHolder = map[string]bool{
	"act": true, "and": true, "assignment": true, "holder": true, "holders": true, "interest": true, "interests": true,
	"law": true, "laws": true, "license": true, "licenses": true, "notice": true, "notices": true, "or": true,
	"owner": true, "owners": true, "ownership": true, "protection": true, "right": true, "rights": true,
	"statement": true, "statements": true, "status": true, "information": true,
}

// nameWord は、権利者の名前の中に現れる、小文字で始まる語。
var nameWord = map[string]bool{
	"and": true, "the": true, "of": true, "other": true, "others": true, "contributors": true, "contributor": true,
	"authors": true, "author": true, "by": true, "de": true, "van": true, "von": true, "et": true, "al": true, "al.": true,
}

// HasCopyright は、文書に著作権表示があるかを返す。
func HasCopyright(text []byte) bool {
	for line := range strings.Lines(string(text)) {
		if isCopyrightLine(commentMark.ReplaceAllString(line, "")) {
			return true
		}
	}
	return false
}

// isCopyrightLine は、行に、権利者の名前を含む著作権表示があるかを返す。
func isCopyrightLine(line string) bool {
	line = strings.TrimSpace(line)
	if copyrightForm.MatchString(line) {
		return false
	}
	for _, m := range copyrightWord.FindAllStringSubmatchIndex(line, -1) {
		marked := m[2] != m[3]
		// 目印も年もない小文字の copyright は、文の中の語とみなす。
		if isHolder(line[m[1]:], marked, line[m[0]] == 'C') {
			return true
		}
	}
	for _, m := range copyrightSign.FindAllStringSubmatchIndex(line, -1) {
		rest := line[m[1]:]
		if line[m[2]] != '(' {
			if isHolder(rest, true, true) {
				return true
			}
			continue
		}
		// (c) は箇条書きの記号でもあるので、年か、名前だけが続く場合に限る。
		if name := copyrightYears.ReplaceAllString(rest, ""); name != rest {
			if hasLetter(name) {
				return true
			}
		} else if isName(rest) {
			return true
		}
	}
	return false
}

// isHolder は、rest が権利者の名前（前に年があってもよい）で始まるかを返す。
func isHolder(rest string, marked, capital bool) bool {
	name := copyrightYears.ReplaceAllString(rest, "")
	if name != rest {
		return hasLetter(name)
	}
	if !marked && !capital {
		return false
	}
	words := strings.Fields(name)
	if len(words) == 0 || notHolder[strings.ToLower(strings.Trim(words[0], ".,:;()\"'"))] {
		return false
	}
	return hasLetter(words[0]) && (marked || startsName(words[0]))
}

// isName は、text の全体が名前の形（大文字で始まる語と、決まった小文字の語）かを返す。
func isName(text string) bool {
	words := strings.Fields(text)
	if len(words) == 0 || !startsName(words[0]) {
		return false
	}
	for _, w := range words {
		if !startsName(w) && !nameWord[strings.ToLower(strings.Trim(w, ","))] {
			return false
		}
	}
	return true
}

// startsName は、語が、大文字、数字、かっこなどの記号で始まるかを返す。
func startsName(word string) bool {
	r, _ := utf8.DecodeRuneInString(word)
	return !unicode.IsLower(r)
}

func hasLetter(s string) bool { return strings.ContainsFunc(s, unicode.IsLetter) }
