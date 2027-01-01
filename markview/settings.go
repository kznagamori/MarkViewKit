package markview

// Settings は、表示設定（D-20）。空文字は省略とみなす。
type Settings struct {
	Theme         string // "light"、"dark"
	GitHubView    string // "on"、"off"
	MermaidStyle  string // "default"、"mono"、"classic"、"github"
	MermaidColor  string // "none"、"indigo"、"emerald"、"rose"、"amber"、"midnight"
	PlantUMLStyle string // "default"、"mono"、"classic"
	PlantUMLColor string // MermaidColor と同じ
	WaveDromStyle string // "default"、"mono"
	FrontMatter   string // "hidden"、"table"、"source"
}

// 表示設定の使える値（D-20）。
const (
	ThemeLight = "light"
	ThemeDark  = "dark"

	GitHubViewOn  = "on"
	GitHubViewOff = "off"

	MermaidStyleDefault = "default"
	MermaidStyleMono    = "mono"
	MermaidStyleClassic = "classic"
	MermaidStyleGitHub  = "github"

	MermaidColorNone     = "none"
	MermaidColorIndigo   = "indigo"
	MermaidColorEmerald  = "emerald"
	MermaidColorRose     = "rose"
	MermaidColorAmber    = "amber"
	MermaidColorMidnight = "midnight"

	PlantUMLStyleDefault = "default"
	PlantUMLStyleMono    = "mono"
	PlantUMLStyleClassic = "classic"

	PlantUMLColorNone     = "none"
	PlantUMLColorIndigo   = "indigo"
	PlantUMLColorEmerald  = "emerald"
	PlantUMLColorRose     = "rose"
	PlantUMLColorAmber    = "amber"
	PlantUMLColorMidnight = "midnight"

	WaveDromStyleDefault = "default"
	WaveDromStyleMono    = "mono"

	FrontMatterHidden = "hidden"
	FrontMatterTable  = "table"
	FrontMatterSource = "source"
)
