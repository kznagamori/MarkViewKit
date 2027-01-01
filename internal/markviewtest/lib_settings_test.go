package markviewtest

import (
	"bytes"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/kznagamori/MarkViewKit/markview"
)

// libApplied は、View のうち、適用した設定だけを返す。
func libApplied(v libView) libView {
	return libView{
		Theme: v.Theme, GitHubView: v.GitHubView,
		MermaidStyle: v.MermaidStyle, MermaidColor: v.MermaidColor,
		PlantUMLStyle: v.PlantUMLStyle, PlantUMLColor: v.PlantUMLColor,
		WaveDromStyle: v.WaveDromStyle, FrontMatter: v.FrontMatter,
	}
}

// T-42: 省略した項目と不正な値の項目だけが既定値になり、ほかの有効な値が残ることを確かめる。
func TestT42_InvalidSettingFallsBack(t *testing.T) {
	osTheme := libOSTheme(t)
	defaults := libView{Theme: osTheme, MermaidStyle: "default", PlantUMLStyle: "default", WaveDromStyle: "default", FrontMatter: "hidden"}
	with := func(change func(*libView)) libView { v := defaults; change(&v); return v }
	kit := markview.New()
	for _, c := range []struct {
		name string
		in   markview.Settings
		want libView
	}{
		{"すべて省略", markview.Settings{}, defaults},
		{"テーマだけ", markview.Settings{Theme: "dark"}, with(func(v *libView) { v.Theme = "dark" })},
		{"テーマが不正で Front Matter は有効", markview.Settings{Theme: "blue", GitHubView: "off", FrontMatter: "source"},
			with(func(v *libView) { v.FrontMatter = "source" })},
		{"WaveDrom だけが不正", markview.Settings{MermaidStyle: "mono", WaveDromStyle: "classic"},
			with(func(v *libView) { v.MermaidStyle = "mono" })},
		{"PlantUML に Mermaid だけの値", markview.Settings{PlantUMLStyle: "github"}, defaults},
		{"大文字と空白の違い", markview.Settings{Theme: "Dark", FrontMatter: "TABLE", MermaidColor: " indigo", PlantUMLColor: " indigo"}, defaults},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := libApplied(libViewOf(libRenderRaw(t, kit, markview.Request{Source: "本文", Settings: c.in})))
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("適用した設定\n got  %+v\n want %+v", got, c.want)
			}
		})
	}
}

// T-43: 使える値をすべて受け取り、変えた項目だけが変わることと、公開の定数の値を確かめる。
func TestT43_EveryValueChangesOnlyItsItem(t *testing.T) {
	// 基準のテーマは、OS の設定と違う値にする。どの項目も既定値ではない。
	baseTheme := map[string]string{"dark": "light", "light": "dark"}[libOSTheme(t)]
	baseIn := markview.Settings{
		Theme: baseTheme, GitHubView: markview.GitHubViewOn,
		MermaidStyle: markview.MermaidStyleMono, MermaidColor: markview.MermaidColorIndigo,
		PlantUMLStyle: markview.PlantUMLStyleClassic, PlantUMLColor: markview.PlantUMLColorRose,
		WaveDromStyle: markview.WaveDromStyleMono, FrontMatter: markview.FrontMatterTable,
	}
	baseWant := libView{
		Theme: baseTheme, GitHubView: true,
		MermaidStyle: "mono", MermaidColor: "indigo",
		PlantUMLStyle: "classic", PlantUMLColor: "rose",
		WaveDromStyle: "mono", FrontMatter: "table",
	}
	type value struct{ constant, text string }
	colors := func(none, indigo, emerald, rose, amber, midnight string) []value {
		return []value{{none, "none"}, {indigo, "indigo"}, {emerald, "emerald"}, {rose, "rose"}, {amber, "amber"}, {midnight, "midnight"}}
	}
	color := func(s string) string {
		if s == "none" {
			return "" // 同期元の空文字（色の指定なし）
		}
		return s
	}
	kit := markview.New()
	for _, item := range []struct {
		name   string
		values []value
		set    func(*markview.Settings, string)
		want   func(*libView, string)
	}{
		{"Theme", []value{{markview.ThemeLight, "light"}, {markview.ThemeDark, "dark"}},
			func(s *markview.Settings, v string) { s.Theme = v }, func(w *libView, v string) { w.Theme = v }},
		{"GitHubView", []value{{markview.GitHubViewOn, "on"}, {markview.GitHubViewOff, "off"}},
			func(s *markview.Settings, v string) { s.GitHubView = v }, func(w *libView, v string) { w.GitHubView = v == "on" }},
		{"MermaidStyle", []value{{markview.MermaidStyleDefault, "default"}, {markview.MermaidStyleMono, "mono"}, {markview.MermaidStyleClassic, "classic"}, {markview.MermaidStyleGitHub, "github"}},
			func(s *markview.Settings, v string) { s.MermaidStyle = v }, func(w *libView, v string) { w.MermaidStyle = v }},
		{"MermaidColor", colors(markview.MermaidColorNone, markview.MermaidColorIndigo, markview.MermaidColorEmerald, markview.MermaidColorRose, markview.MermaidColorAmber, markview.MermaidColorMidnight),
			func(s *markview.Settings, v string) { s.MermaidColor = v }, func(w *libView, v string) { w.MermaidColor = color(v) }},
		{"PlantUMLStyle", []value{{markview.PlantUMLStyleDefault, "default"}, {markview.PlantUMLStyleMono, "mono"}, {markview.PlantUMLStyleClassic, "classic"}},
			func(s *markview.Settings, v string) { s.PlantUMLStyle = v }, func(w *libView, v string) { w.PlantUMLStyle = v }},
		{"PlantUMLColor", colors(markview.PlantUMLColorNone, markview.PlantUMLColorIndigo, markview.PlantUMLColorEmerald, markview.PlantUMLColorRose, markview.PlantUMLColorAmber, markview.PlantUMLColorMidnight),
			func(s *markview.Settings, v string) { s.PlantUMLColor = v }, func(w *libView, v string) { w.PlantUMLColor = color(v) }},
		{"WaveDromStyle", []value{{markview.WaveDromStyleDefault, "default"}, {markview.WaveDromStyleMono, "mono"}},
			func(s *markview.Settings, v string) { s.WaveDromStyle = v }, func(w *libView, v string) { w.WaveDromStyle = v }},
		{"FrontMatter", []value{{markview.FrontMatterHidden, "hidden"}, {markview.FrontMatterTable, "table"}, {markview.FrontMatterSource, "source"}},
			func(s *markview.Settings, v string) { s.FrontMatter = v }, func(w *libView, v string) { w.FrontMatter = v }},
	} {
		for _, v := range item.values {
			t.Run(item.name+"="+v.text, func(t *testing.T) {
				if v.constant != v.text {
					t.Errorf("定数の値 = %q, want %q", v.constant, v.text)
				}
				in, want := baseIn, baseWant
				item.set(&in, v.constant)
				item.want(&want, v.text)
				got := libApplied(libViewOf(libRenderRaw(t, kit, markview.Request{Source: "本文", Settings: in})))
				if !reflect.DeepEqual(got, want) {
					t.Errorf("適用した設定\n got  %+v\n want %+v", got, want)
				}
			})
		}
	}
}

// T-47: 設定と許可が、次の依頼にも、ほかの Kit にも引き継がれないことを確かめる。
func TestT47_RequestsDoNotCarryOver(t *testing.T) {
	const external = "https://example.com/a.png"
	f := libNewFiles(t)
	source := libAt3("![外部](" + external + ")\n\n![外](../outside/b.png)")
	a, b := markview.New(), markview.New()
	for _, step := range []struct {
		name    string
		kit     *markview.Kit
		theme   string
		allowed bool
	}{
		{"1 Kit A で許可あり", a, "light", true},
		{"2 Kit B で許可なし", b, "dark", false},
		{"3 Kit A で許可なし", a, "light", false},
	} {
		res := libRenderRaw(t, step.kit, markview.Request{
			Source: source, Settings: markview.Settings{Theme: step.theme}, BaseDir: f.base,
			AllowOutsideImages: step.allowed, AllowExternalImages: step.allowed,
		})
		v, root := libViewOf(res), libParse(t, res.HTML)
		if v.Theme != step.theme {
			t.Errorf("%s: テーマ = %q, want %q", step.name, v.Theme, step.theme)
		}
		if v.AllowExternal != step.allowed {
			t.Errorf("%s: 外部の画像の許可 = %v, want %v", step.name, v.AllowExternal, step.allowed)
		}
		urls, frames := libImageURLs(root), libAll(root, libFrame)
		if !step.allowed {
			if len(urls) != 0 || len(frames) != 2 {
				t.Errorf("%s: URL = %q, 枠 = %d 個, want URL なし、枠2個", step.name, urls, len(frames))
			}
			continue
		}
		if len(urls) != 2 || urls[0] != external || len(frames) != 0 {
			t.Fatalf("%s: URL = %q, 枠 = %d 個, want %q と、外の画像の URL", step.name, urls, len(frames), external)
		}
		libWantServed(t, step.kit, urls[1], f.read(t, "outside/b.png"))
	}
}

// T-48: 1つの Kit を同時に使っても、結果と画像が混ざらないことを確かめる（GitHub Actions の Linux では -race も使う）。
func TestT48_ConcurrentRequestsDoNotMix(t *testing.T) {
	const kinds, rounds = 8, 50
	f := libNewFiles(t)
	kit := markview.New()

	// outcome は、鍵と識別子を除いた結果と、取得した画像の内容。
	type outcome struct {
		html   string
		view   libView
		images [][]byte
	}
	run := func(req markview.Request) (outcome, error) {
		res, err := kit.Render(req)
		if err != nil || res == nil {
			return outcome{}, fmt.Errorf("Render = %v, %v, want 結果", res, err)
		}
		v := libViewOf(res)
		if !libKeyPattern.MatchString(v.Key) || !strings.Contains(res.HTML, v.Key) {
			return outcome{}, fmt.Errorf("鍵 %q の形が違うか、HTML にない", v.Key)
		}
		out := outcome{html: strings.ReplaceAll(res.HTML, v.Key, "KEY"), view: v}
		out.view.Key = ""
		root, err := libParseHTML(res.HTML)
		if err != nil {
			return outcome{}, err
		}
		for _, u := range libImageURLs(root) {
			if strings.HasPrefix(u, "https:") {
				continue
			}
			got, err := libAsk(kit, http.MethodGet, u)
			if err != nil || got.Code != http.StatusOK || got.Passed != 0 {
				return outcome{}, fmt.Errorf("画像 %s: 状態 = %d, エラー = %v, want 200", u, got.Code, err)
			}
			out.images = append(out.images, got.Body)
		}
		return out, nil
	}

	var reqs []markview.Request
	var want []outcome
	for i := range kinds {
		own := libPNG(t, i+10)
		f.write(t, fmt.Sprintf("docs%d/p.png", i), own)
		req := markview.Request{
			Source: fmt.Sprintf("# 文書 %d\n\n$x_%d$\n\n![中](p.png)\n\n![外](../outside/b.png)\n\n![外部](https://example.com/%d.png)\n", i, i, i),
			Settings: markview.Settings{
				Theme:        []string{"light", "dark"}[i%2],
				GitHubView:   []string{"off", "on"}[i/2%2],
				MermaidColor: []string{"none", "indigo", "emerald", "rose", "amber", "midnight"}[i%6],
				FrontMatter:  []string{"hidden", "table", "source"}[i%3],
			},
			BaseDir:            f.path(fmt.Sprintf("docs%d", i)),
			AllowOutsideImages: i%3 == 0, AllowExternalImages: i%4 < 2,
		}
		o, err := run(req)
		if err != nil {
			t.Fatalf("順に呼んだ依頼 %d: %v", i, err)
		}
		if len(o.images) == 0 || !bytes.Equal(o.images[0], own) {
			t.Fatalf("順に呼んだ依頼 %d: 基準フォルダーの画像の内容が違う", i)
		}
		if slices.ContainsFunc(want, func(p outcome) bool { return p.html == o.html }) {
			t.Fatalf("依頼 %d の結果が、ほかの依頼と同じである", i)
		}
		reqs, want = append(reqs, req), append(want, o)
	}

	var wg sync.WaitGroup
	for g := range kinds {
		wg.Go(func() {
			for n := range rounds {
				i := (g + n) % kinds
				got, err := run(reqs[i])
				if err != nil {
					t.Errorf("同時に呼んだ依頼 %d: %v", i, err)
					return
				}
				if !reflect.DeepEqual(got, want[i]) {
					t.Errorf("同時に呼んだ依頼 %d の結果が、順に呼んだ結果と違う\n got  %s\n %+v\n want %s\n %+v", i, got.html, got.view, want[i].html, want[i].view)
					return
				}
			}
		})
	}
	wg.Wait()
}
