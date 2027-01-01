// Package template は、生成ライブラリに入れる MarkViewKit のファイルのひな形を持つ（D-02）。
package template

import "embed"

// Files は、ひな形のファイル。パスは、このフォルダーからの相対パス。
//
//go:embed *.tmpl assets internal
var Files embed.FS
