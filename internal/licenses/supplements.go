package licenses

// Supplements は、自動で決められない情報の補足の一覧を返す（D-38）。
//
// 確かめた版と違う版では使われない。同期が失敗したら、確認した場所を見直して、版と内容を更新する。
func Supplements() []Supplement {
	const plantUML = "1.2026.10" // 補足を確かめた、含んでいる PlantUML の版
	return []Supplement{
		{
			// 同梱の文書は EPL-2.0 の全文だけで、著作権表示がない。
			Name: "Graphviz", ContainerVersion: plantUML,
			Copyright: "Copyright (c) 2011 AT&T Intellectual Property",
			CheckedAt: "https://gitlab.com/graphviz/graphviz/-/blob/main/lib/gvc/gvc.c",
		},
		{
			// 同梱の文書は Apache-2.0 の全文だけで、作者は themes.js の author に書かれている（Q-110）。
			Name: "PlantUML themes (Apache-2.0)", ContainerVersion: plantUML,
			Copyright: "Copyright (c) future-architect (https://github.com/future-architect)",
			CheckedAt: "frontend/vendor/plantuml/themes.js（mars、toy、vibrant）",
		},
	}
}
