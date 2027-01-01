package markviewtest

import (
	"testing"

	"github.com/kznagamori/MarkViewKit/markview"
)

// T-45: テーマを省略すると、Windows の設定（AppsUseLightTheme）に従うことを確かめる。設定は読むだけで、変えない。
func TestT45_ThemeFollowsWindowsSetting(t *testing.T) {
	want := libOSTheme(t)
	res := libRenderRaw(t, markview.New(), markview.Request{Source: "本文"})
	if got := libViewOf(res).Theme; got != want {
		t.Errorf("テーマ = %q, want %q（reg query で読んだ設定）", got, want)
	}
}
