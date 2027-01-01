// Package licenses は、生成ライブラリに含まれる第三者のソフトウェアを調べ、
// THIRD-PARTY-LICENSES.txt を作る（D-38、D-39）。
package licenses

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

// displayVersion は、ファイルの版の欄と、問題の案内に書く版を返す。
func (s Software) displayVersion() string {
	if s.Version == "" && s.BundledIn != "" {
		return "bundled in " + s.BundledIn
	}
	return s.Version
}
