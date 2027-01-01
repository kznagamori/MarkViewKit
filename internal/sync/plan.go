package sync

import "io/fs"

// Kind は、生成したファイルの種類（D-12、D-17）。manifest.json にも、この値を書く。
type Kind string

// ファイルの種類。
const (
	KindCopied    Kind = "copied"    // 写した
	KindRewritten Kind = "rewritten" // 写して、書き換えた
	KindReplaced  Kind = "replaced"  // 差し替えた
	KindAdded     Kind = "added"     // 加えた
	KindGenerated Kind = "generated" // 作成した
)

// Plan は、取り込みの一覧（D-12）。
type Plan struct {
	Items []Item
}

// Item は、取り込みの一覧の1項目。
type Item struct {
	Kind     Kind
	Source   string // 同期元のパス（/ 区切り）。加える項目では空。最後が /* や /*.go なら直下の当てはまるファイル、/** なら下のすべて
	Target   string // markview/ からの相対パス。Source が * を含む場合はフォルダー
	Template string // 差し替える項目、加える項目、frame.html のひな形の、Templates の中のパス

	Rewrites []Rewrite // 書き換える箇所

	From   string // この版以上で使う（空なら制限なし）
	Before string // この版より前で使う（空なら制限なし）
}

// Rewrite は、書き換える箇所。見つかった数が Count と違えば失敗とする。
// import パスの置き換えは、どの Go のファイルにも行うので、ここには書かない。
type Rewrite struct {
	Old   string
	New   string
	Count int
}

// AppliesTo は、tag の版でこの項目を使うかを返す。SemVer として読めないタグはエラーとする。
func (it Item) AppliesTo(tag string) (bool, error) {
	version, err := parseSemver(tag)
	if err != nil {
		return false, err
	}
	for _, limit := range []struct {
		tag   string
		after bool // この版以上で使う
	}{{it.From, true}, {it.Before, false}} {
		if limit.tag == "" {
			continue
		}
		edge, err := parseSemver(limit.tag)
		if err != nil {
			return false, err
		}
		if (version.compare(edge) >= 0) != limit.after {
			return false, nil
		}
	}
	return true, nil
}

// DefaultPlan は、go_MarkView の取り込みの一覧を返す。
func DefaultPlan() Plan { return Plan{} }

// DefaultTemplates は、internal/template/ のひな形を返す。
func DefaultTemplates() fs.FS { return emptyFS{} }

// emptyFS は、ファイルのない fs.FS。
type emptyFS struct{}

func (emptyFS) Open(name string) (fs.File, error) {
	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
}

// Manifest は、markview/manifest.json の内容（D-17）。
type Manifest struct {
	Upstream string         `json:"upstream"` // 同期元のタグ
	Files    []ManifestFile `json:"files"`    // 名前の順
}

// ManifestFile は、生成したファイルの1つ。
type ManifestFile struct {
	Path   string `json:"path"`             // markview/ からの相対パス（/ 区切り）
	Kind   Kind   `json:"kind"`             //
	Source string `json:"source,omitempty"` // 同期元のパス
	SHA256 string `json:"sha256"`           // 小文字の16進数
}
