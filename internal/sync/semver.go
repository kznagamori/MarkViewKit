package sync

import (
	"cmp"
	"fmt"
	"regexp"
	"strings"
)

// tagPattern は、先頭に v を付けた SemVer 2.0.0 の形。ビルドの情報は、順序に影響しないので読み飛ばす。
var tagPattern = regexp.MustCompile(`^v(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)` +
	`(?:-((?:0|[1-9]\d*|\d*[A-Za-z-][0-9A-Za-z-]*)(?:\.(?:0|[1-9]\d*|\d*[A-Za-z-][0-9A-Za-z-]*))*))?` +
	`(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$`)

// semver は、読み取った版。数は、桁あふれしないように文字列のまま持つ。
type semver struct {
	numbers [3]string
	pre     []string // プレリリースの識別子。正式版では空
}

func parseSemver(tag string) (semver, error) {
	m := tagPattern.FindStringSubmatch(tag)
	if m == nil {
		return semver{}, fmt.Errorf("タグ %q を SemVer として読めません", tag)
	}
	v := semver{numbers: [3]string{m[1], m[2], m[3]}}
	if m[4] != "" {
		v.pre = strings.Split(m[4], ".")
	}
	return v, nil
}

// compare は、SemVer の順序で、v が w より前なら負、後なら正を返す。
func (v semver) compare(w semver) int {
	for i := range v.numbers {
		if c := compareDigits(v.numbers[i], w.numbers[i]); c != 0 {
			return c
		}
	}
	switch {
	case len(v.pre) == 0 || len(w.pre) == 0: // 正式版は、プレリリースより後
		return cmp.Compare(len(w.pre), len(v.pre))
	}
	for i := range min(len(v.pre), len(w.pre)) {
		a, b := v.pre[i], w.pre[i]
		aNumber, bNumber := isDigits(a), isDigits(b)
		c := strings.Compare(a, b)
		switch {
		case aNumber && bNumber:
			c = compareDigits(a, b)
		case aNumber: // 数は、文字を含むものより前
			c = -1
		case bNumber:
			c = 1
		}
		if c != 0 {
			return c
		}
	}
	return cmp.Compare(len(v.pre), len(w.pre))
}

func isDigits(s string) bool { return strings.Trim(s, "0123456789") == "" }

// compareDigits は、先頭に余分な 0 のない数を比べる。
func compareDigits(a, b string) int {
	return cmp.Or(cmp.Compare(len(a), len(b)), strings.Compare(a, b))
}
