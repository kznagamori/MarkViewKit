package licenses

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"unicode/utf16"
)

// 名前の表で読む項目の番号。
const (
	nameCopyright = 0
	nameLicense   = 13
)

var blankLine = regexp.MustCompile(`\n[ \t]*\n`)

// FontNotices は、フォント（.ttf）の名前の表から、著作権表示を読む。
//
// ファイル名の順に読み、同じ文は最初に現れたものだけを残す。ID 13 からは、予約されたフォント名を含む段落だけを返す。
func FontNotices(fonts fs.FS, names []string) ([]string, error) {
	var notices []string
	add := func(text string) {
		if !slices.Contains(notices, text) {
			notices = append(notices, text)
		}
	}
	for _, file := range slices.Sorted(slices.Values(names)) {
		data, err := fs.ReadFile(fonts, file)
		if err != nil {
			return nil, err
		}
		table, err := readNames(data)
		if err != nil {
			return nil, fmt.Errorf("フォント %s の名前の表を読めません: %w", file, err)
		}
		for _, id := range []uint16{nameCopyright, nameLicense} {
			if table[id] == "" {
				return nil, fmt.Errorf("フォント %s に、著作権表示かライセンスの記載（ID %d）がありません", file, id)
			}
		}
		add(table[nameCopyright])
		for _, paragraph := range blankLine.Split(table[nameLicense], -1) {
			if strings.Contains(paragraph, "Reserved Font Name") {
				add(strings.TrimSpace(paragraph))
			}
		}
	}
	return notices, nil
}

var errTruncated = errors.New("ファイルが途中で切れています")

// slice は、data の範囲を返す。範囲の外なら ok は false。
func slice(data []byte, offset, length int) (part []byte, ok bool) {
	if offset < 0 || length < 0 || offset > len(data) || length > len(data)-offset {
		return nil, false
	}
	return data[offset : offset+length], true
}

// readNames は、名前の表の文字列を、ID ごとに返す。同じ ID では、Windows の英語、Windows、Unicode、Macintosh の順に選ぶ。
func readNames(font []byte) (map[uint16]string, error) {
	be := binary.BigEndian
	header, ok := slice(font, 0, 12)
	if !ok {
		return nil, errTruncated
	}
	var table []byte
	for i := range int(be.Uint16(header[4:])) {
		record, ok := slice(font, 12+16*i, 16)
		if !ok {
			return nil, errTruncated
		}
		if string(record[:4]) == "name" {
			if table, ok = slice(font, int(be.Uint32(record[8:])), int(be.Uint32(record[12:]))); !ok {
				return nil, errTruncated
			}
			break
		}
	}
	head, ok := slice(table, 0, 6)
	if !ok {
		return nil, errors.New("名前の表がありません")
	}
	names, ranks := map[uint16]string{}, map[uint16]int{}
	for i := range int(be.Uint16(head[2:])) {
		record, ok := slice(table, 6+12*i, 12)
		if !ok {
			return nil, errTruncated
		}
		platform, encoding, language, id := be.Uint16(record), be.Uint16(record[2:]), be.Uint16(record[4:]), be.Uint16(record[6:])
		rank := nameRank(platform, encoding, language)
		if rank == 0 || rank <= ranks[id] {
			continue
		}
		data, ok := slice(table, int(be.Uint16(head[4:]))+int(be.Uint16(record[10:])), int(be.Uint16(record[8:])))
		if !ok {
			return nil, errTruncated
		}
		text := ""
		if platform == 1 {
			text = decodeMacRoman(data)
		} else if text, ok = decodeUTF16(data); !ok {
			return nil, errors.New("文字の数が正しくありません")
		}
		text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
		names[id], ranks[id] = strings.TrimSpace(text), rank
	}
	return names, nil
}

// nameRank は、項目を選ぶ優先度を返す。読めない文字コードは 0 とする。
func nameRank(platform, encoding, language uint16) int {
	switch {
	case platform == 3 && (encoding == 1 || encoding == 10) && language == 0x0409:
		return 4
	case platform == 3 && (encoding == 1 || encoding == 10):
		return 3
	case platform == 0:
		return 2
	case platform == 1 && encoding == 0:
		return 1
	}
	return 0
}

func decodeUTF16(data []byte) (string, bool) {
	if len(data)%2 != 0 {
		return "", false
	}
	units := make([]uint16, len(data)/2)
	for i := range units {
		units[i] = binary.BigEndian.Uint16(data[2*i:])
	}
	return string(utf16.Decode(units)), true
}

// macRomanHigh は、Mac OS Roman の 0x80 から 0xFF までの文字。
var macRomanHigh = []rune("ÄÅÇÉÑÖÜáàâäãåçéèêëíìîïñóòôöõúùûü†°¢£§•¶ß®©™´¨≠ÆØ∞±≤≥¥µ∂∑∏π∫ªºΩæø" +
	"¿¡¬√ƒ≈∆«»…\u00a0ÀÃÕŒœ–—“”‘’÷◊ÿŸ⁄€‹›ﬁﬂ‡·‚„‰ÂÊÁËÈÍÎÏÌÓÔ\uf8ffÒÚÛÙıˆ˜¯˘˙˚¸˝˛ˇ")

func decodeMacRoman(data []byte) string {
	var b strings.Builder
	for _, c := range data {
		if c < 0x80 {
			b.WriteByte(c)
		} else {
			b.WriteRune(macRomanHigh[c-0x80])
		}
	}
	return b.String()
}
