package main

// 記入方法のうち、テストの種類によらない行。
var (
	guideInput  = [2]string{"記入する欄", "黄色の欄に書く。表紙の「実施の記録」と「実施前の確認」を先に書く。"}
	guideResult = [2]string{"テスト確認結果", "手順ごとに、合格、不合格、未実施、対象外から選ぶ。空欄は未実施として数える。気付いたことは「実測・備考」に書く。"}
	guideSheets = [2]string{"テスト一覧と表紙", "判定と件数は数式で求めるので、書き換えない。手順の行は並べ替えない。"}
)

// records は、表紙の「実施の記録」の項目を返す。extra は、確認者の前に入れる。
func records(extra ...string) []string {
	labels := []string{
		"確認したコミット", "実施開始日", "実施終了日", "実施者", "Windows の版", "CPU の種類",
		"Wails v3 の版", "Wails v2 の版", "WebView2 の版",
	}
	labels = append(labels, extra...)
	return append(labels, "確認者", "確認日")
}

// kinds は、-kind の値ごとの内容。
// Attributes は ID ごとの分類と優先度（Q-121、Q-127）。仕様書にテストを加えたら、ここにも加える。
var kinds = map[string]testKind{
	"system": {
		Spec:       "docs/specs/testing/system-manual.md",
		FilePrefix: "system-manual-test_",
		Title:      "MarkViewKit システムテスト（手動） テスト仕様・結果",
		Attributes: map[string]attribute{
			"T-152": {Group: "表示設定", Priority: "中", App: "確認用アプリ"},
			"T-153": {Group: "同期", Priority: "高"},
			"T-154": {Group: "安全性", Priority: "高", App: "確認用アプリ"},
			"T-155": {Group: "オフライン動作", Priority: "中", App: "確認用アプリ"},
			"T-156": {Group: "画面の操作", Priority: "中", App: "確認用アプリ"},
			"T-157": {Group: "About とライセンス", Priority: "中", App: "確認用アプリ"},
			"T-158": {Group: "同期", Priority: "高"},
			"T-159": {Group: "テスト結果の記録", Priority: "中"},
		},
		AppGroup: "確認用アプリ",
		Records:  records(),
		Preconditions: []string{
			"自動テストがすべて合格している",
			"Wails v3 のコマンドの導入を、始める前にユーザに確認した",
			"確認用アプリを task app:v3 と task app:v2 でビルドした",
		},
		Guide: [][2]string{
			guideInput,
			{"始める前", "自動テストがすべて合格していることを確かめる。Wails v3 のコマンドの導入については、始める前にユーザに確認する。"},
			{"対象が「アプリ」のテスト", "task app:v3 と task app:v2 でビルドした確認用アプリの両方で行う。Wails の版ごとに行がある。"},
			guideResult,
			{"不合格の扱い", "不合格の手順が1つでもあれば、そのテストは不合格とする。直した後は、そのテストの最初の手順からやり直す。不具合番号には、docs/bugs/ のバグ報告書の番号や名前を書く。"},
			guideSheets,
			{"優先度", "高: 安全性と、開発者が始めない同期や中断で生成物を壊さないことに関わるテスト。中: そのほか。"},
		},
	},
	"e2e": {
		Spec:       "docs/specs/testing/e2e-manual.md",
		FilePrefix: "e2e-manual-test_",
		Title:      "MarkViewKit E2E テスト（手動） テスト仕様・結果",
		Attributes: map[string]attribute{
			"T-172": {Group: "同期と反映", Priority: "高"},
			"T-173": {Group: "組み込み", Priority: "中", App: "新しいアプリ"},
			"T-174": {Group: "文書の閲覧", Priority: "中", App: "確認用アプリ"},
		},
		AppGroup: "アプリ",
		Records:  records("同期したタグ（T-172）"),
		Preconditions: []string{
			"単体テスト、システムテスト、E2E テストの自動テストがすべて合格している",
			"Wails v3 のコマンドの導入を、始める前にユーザに確認した",
			"README.md と docs/guide/ の使用方法ドキュメントができている（T-173）",
			"候補のコミットが GitHub にある（T-173）",
		},
		Guide: [][2]string{
			guideInput,
			{"始める前", "単体テスト、システムテスト、E2E テストの自動テストがすべて合格していることを確かめる。Wails v3 のコマンドの導入については、始める前にユーザに確認する。"},
			{"手順の進め方", "手順は上から順に行い、途中でアプリを起動し直したり、設定を戻したりしない。"},
			{"Wails の版ごとの行", "T-173 と T-174 は、Wails v3 と v2 の版ごとに行がある。T-173 は、1つずつ行う。"},
			guideResult,
			{"不合格の扱い", "手順が不合格なら、そのテストの残りの手順は行わず「未実施」のままにし、テスト全体を不合格とする。「実測・備考」には、実際の値と期待する値を書く。ほかのテストは続けて行う。直した後は、新しいファイルを作り、そのテストの最初の手順からやり直す。不具合番号には、docs/bugs/ のバグ報告書の番号や名前を書く。"},
			guideSheets,
			{"優先度", "高: 生成物を壊さないことに関わるテスト（T-172）。中: そのほか。"},
		},
	},
}
