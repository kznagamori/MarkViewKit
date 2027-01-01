//go:build !windows

package markviewtest

import (
	"testing"
	"time"

	"github.com/kznagamori/MarkViewKit/markview"
)

// libThemeCase は、コマンドの出力と、期待するテーマの組。
type libThemeCase struct {
	name   string
	output map[string]string
	want   string
}

// T-44: テーマを省略すると、描画依頼のたびに OS の設定を調べること、指定があれば調べないことを確かめる。
func TestT44_ThemeFollowsOSPerRequest(t *testing.T) {
	theme := func(t *testing.T, kit *markview.Kit, setting string) string {
		t.Helper()
		return libViewOf(libRenderRaw(t, kit, markview.Request{Source: "本文", Settings: markview.Settings{Theme: setting}})).Theme
	}
	if len(libThemeCases) == 0 {
		t.Fatal("表の例がない")
	}
	for _, c := range libThemeCases {
		t.Run(c.name, func(t *testing.T) {
			cmd := libNewCommand(t, libThemeBody)
			cmd.set(t, c.output)
			if got := theme(t, markview.New(), ""); got != c.want {
				t.Errorf("テーマ = %q, want %q", got, c.want)
			}
			if cmd.calls(t) == 0 {
				t.Errorf("%s が呼ばれていない", libThemeCommand)
			}
		})
	}
	t.Run("コマンドがない", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())
		if got := theme(t, markview.New(), ""); got != "light" {
			t.Errorf("テーマ = %q, want light", got)
		}
	})
	t.Run("同じ Kit で設定が変わる", func(t *testing.T) {
		cmd := libNewCommand(t, libThemeBody)
		kit := markview.New()
		cmd.set(t, libLightOutput)
		if got := theme(t, kit, ""); got != "light" {
			t.Fatalf("変える前のテーマ = %q, want light", got)
		}
		cmd.set(t, libDarkOutput)
		if got := theme(t, kit, ""); got != "dark" {
			t.Errorf("変えた後のテーマ = %q, want dark", got)
		}
	})
	t.Run("指定があれば調べない", func(t *testing.T) {
		cmd := libNewCommand(t, libThemeBody)
		cmd.set(t, libDarkOutput)
		kit := markview.New()
		if got := theme(t, kit, "light"); got != "light" {
			t.Errorf("テーマ = %q, want light", got)
		}
		if n := cmd.calls(t); n != 0 {
			t.Errorf("light を指定したのに、コマンドが %d 回呼ばれた", n)
		}
		// 対照: 省略すれば、同じ記録に残る。
		if got := theme(t, kit, ""); got != "dark" || cmd.calls(t) == 0 {
			t.Errorf("対照: テーマ = %q, 呼び出し = %d 回, want dark と1回以上", got, cmd.calls(t))
		}
	})
}

// T-46: OS の設定を調べるコマンドが終わらなくても、10秒以内に light で描画を続けることを確かめる。
func TestT46_HangingThemeCommandIsCutOff(t *testing.T) {
	// exec で置き換えるので、別のプロセスは増えない。
	cmd := libNewCommand(t, "exec /bin/sleep 60\n")
	res := libRenderWithin(t, markview.New(), markview.Request{Source: "本文"}, 10*time.Second)
	if got := libViewOf(res).Theme; got != "light" {
		t.Errorf("テーマ = %q, want light", got)
	}
	if cmd.calls(t) == 0 {
		t.Errorf("%s が呼ばれていない", libThemeCommand)
	}
}
