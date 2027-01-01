// Package markview は、GitHub Flavored Markdown を描画する生成ライブラリ。
//
// このファイルは、テストをビルドするための定義だけを持つ。処理は実装していない。
// 最初の同期で、フォルダーの全体が生成物に入れ替わる（D-15）。
package markview

import (
	"embed"
	"errors"
	"io/fs"
	"net/http"
)

// errNotImplemented は、処理を実装していないことを示す。
var errNotImplemented = errors.New("markview: not implemented")

// Kit は、描画と配信に必要なものをまとめた部品（D-19）。
type Kit struct{}

// Request は、描画依頼の内容（D-19）。
type Request struct {
	Source              string   // 本文（Markdown）
	Settings            Settings // 表示設定（D-20）
	BaseDir             string   // 基準フォルダー。空なら指定なし
	AllowOutsideImages  bool     // 基準フォルダーの外の画像を許可する（F-14）
	AllowExternalImages bool     // 外部の画像を許可する（F-16）
}

// Result は、変換の結果。JavaScript の show に渡す（D-19）。
type Result struct {
	ID   string `json:"id"`   // 描画依頼の識別子
	HTML string `json:"html"` // 本文の HTML
	View View   `json:"view"` // show が使う情報
}

// View は、show が使う情報。利用アプリ向けには内容を保証しない（D-19）。
type View struct {
	Settings            AppliedSettings `json:"settings"`            // 適用した設定
	RefKey              string          `json:"refKey"`              // 図と目印の鍵
	NeedsMermaid        bool            `json:"needsMermaid"`        // Mermaid の図がある
	NeedsPlantUML       bool            `json:"needsPlantUML"`       // PlantUML の図がある
	NeedsWaveDrom       bool            `json:"needsWaveDrom"`       // WaveDrom の図がある
	NeedsMath           bool            `json:"needsMath"`           // 数式がある
	AllowExternalImages bool            `json:"allowExternalImages"` // 外部の画像の許可
	Errors              []RenderError   `json:"errors"`              // 変換時に分かったエラー
	FrameURL            string          `json:"frameURL"`            // frame.html の URL
	Platform            string          `json:"platform"`            // OS の種類
}

// AppliedSettings は、省略と不正な値を既定値に直した後の表示設定（D-20）。
type AppliedSettings struct {
	Theme         string `json:"theme"`
	GitHubView    bool   `json:"gitHubView"`
	MermaidStyle  string `json:"mermaidStyle"`
	MermaidColor  string `json:"mermaidColor"` // 指定なしは空文字
	PlantUMLStyle string `json:"plantumlStyle"`
	PlantUMLColor string `json:"plantumlColor"` // 指定なしは空文字
	WaveDromStyle string `json:"wavedromStyle"`
	FrontMatter   string `json:"frontMatter"`
}

// RenderError は、変換時に分かった描画エラー（D-24、D-32）。
type RenderError struct {
	Kind    string `json:"kind"`
	Line    int    `json:"line"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// New は、Kit を作る。
func New() *Kit { return &Kit{} }

// Middleware は、/__markview/ 以下の要求に応え、ほかの要求を next に渡す（D-26）。
func (k *Kit) Middleware(next http.Handler) http.Handler { return next }

// Render は、本文を変換し、show に渡す結果を返す（D-22）。
func (k *Kit) Render(req Request) (*Result, error) { return nil, errNotImplemented }

// Assets は、同梱の CSS と JavaScript を返す。
func Assets() fs.FS { return embed.FS{} }

// StyleSheets は、iframe が読み込む CSS の、Assets の中のパスを読み込む順に返す。
func StyleSheets() []string { return nil }

// Scripts は、markview.js と frame.js の、Assets の中のパスを返す。
func Scripts() []string { return nil }
