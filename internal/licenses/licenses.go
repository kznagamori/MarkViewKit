// Package licenses は、生成ライブラリに含まれる第三者のソフトウェアを調べ、
// THIRD-PARTY-LICENSES.txt を作る（D-38、D-39）。
//
// 今は、テストをビルドするための定義だけを持つ。処理は実装していない。
package licenses

import (
	"errors"
	"io/fs"
)

// errNotImplemented は、処理を実装していないことを示す。
var errNotImplemented = errors.New("licenses: not implemented")

// Group は、THIRD-PARTY-LICENSES.txt の中での並びの組。この順に並べる。
type Group int

// 並びの組。
const (
	GroupUpstream Group = iota // go_MarkView
	GroupModule                // Go のパッケージ
	GroupBundled               // 同梱のファイル
)

// Role は、文書の役割。ファイルには、この順に並べる。
type Role int

// 文書の役割。
const (
	RoleLicense Role = iota // 種類の判定に使う文書（LICENSE*、LICENCE*、COPYING*、ATTRIB*）
	RoleNotice              // NOTICE*
	RolePatents             // PATENTS*
	RoleAdded               // MarkViewKit が補った文書
)

// Document は、1つのライセンス文書。
type Document struct {
	Name string // ファイル名。補った文書では「Apache-2.0 (added by MarkViewKit)」の形
	Role Role
	Text []byte // 原文
}

// Software は、1つの第三者のソフトウェア。
type Software struct {
	Group     Group
	Name      string
	Version   string // 分からない部品では空
	BundledIn string // 含んでいるソフトウェアの名称。なければ空
	License   string // ライセンスの種類の式
	Documents []Document
}

// Problem は、ライセンスを確認できない、または許容していない理由（D-38）。
type Problem struct {
	Name       string
	Version    string // 版。分からない部品では「bundled in …」の形
	License    string // 許容していない場合の種類。特定できない場合は空
	Disallowed bool   // 許容していないライセンスである
	Reason     string
}

// Supplement は、自動で決められない情報の補足（D-38）。
type Supplement struct {
	Name             string
	Version          string // 確かめた版。版の分からない部品では空
	ContainerVersion string // 版の分からない部品で、含んでいるソフトウェアの確かめた版
	License          string // 空なら補わない
	Copyright        string // 空なら補わない
	Documents        []Document
	CheckedAt        string // 確認した場所
}

// Section は、THIRD_PARTY_NOTICES の1つの節。
type Section struct {
	Name string
	Text []byte // 見出しの行から、次の見出しの行の直前まで
}

// Entry は、同期元の scripts/genlicenses/main.go に、名称を直接書いた部品。
type Entry struct {
	Name    string
	Version string
	Text    []byte // texts/ の文書
}

// Detect は、文書からライセンスの種類を決める。特定できなければ ok は false。
func Detect(text []byte) (expr string, ok bool) { return "", false }

// Evaluate は、種類の式を判断し、記載する式と、許容するかを返す。
func Evaluate(expr string) (recorded string, allowed bool) { return "", false }

// HasCopyright は、文書に著作権表示があるかを返す。
func HasCopyright(text []byte) bool { return false }

// SelectDocuments は、モジュールのルートから、載せる文書を順に選ぶ。文書がなければ空を返す。
func SelectDocuments(root fs.FS) ([]Document, error) { return nil, errNotImplemented }

// Resolve は、文書と補足から s の種類を決め、足りない全文を補う。
// containerVersion は、版の分からない部品を含んでいるソフトウェアの版。問題があれば problem を返す。
func Resolve(s Software, containerVersion string, supplements []Supplement) (resolved Software, problem *Problem) {
	return Software{}, &Problem{Name: s.Name, Version: s.Version, Reason: errNotImplemented.Error()}
}

// ParseNotices は、THIRD_PARTY_NOTICES を節に分ける。
func ParseNotices(text []byte) ([]Section, error) { return nil, errNotImplemented }

// ReadEntries は、同期元のソースから、名称を直接書いた部品を構文解析で読む。
func ReadEntries(upstream fs.FS) ([]Entry, error) { return nil, errNotImplemented }

// FontNotices は、フォント（.ttf）の名前の表から、著作権表示を読む。
func FontNotices(fonts fs.FS, names []string) ([]string, error) { return nil, errNotImplemented }

// ScanBundled は、同梱のファイル（同期元の frontend/vendor/）の部品を調べる。
// 記載の漏れは err、ライセンスの問題は problems で返す。
func ScanBundled(vendor fs.FS, supplements []Supplement) (list []Software, problems []Problem, err error) {
	return nil, nil, errNotImplemented
}

// Format は、THIRD-PARTY-LICENSES.txt の内容を作る（D-39）。
func Format(list []Software) ([]byte, error) { return nil, errNotImplemented }
