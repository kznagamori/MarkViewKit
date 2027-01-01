package main

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

// bookInfo は、仕様書にない、ファイルごとの情報を表す。
type bookInfo struct {
	Version string // ソフトウェアバージョン
	Commit  string // 作成したときのコミット
	Created time.Time
}

// attribute は、仕様書にない、テストの分類と優先度を表す。
type attribute struct {
	Group    string
	Priority string
}

// attributes は、ID ごとの分類と優先度（Q-121）。仕様書にテストを加えたら、ここにも加える。
var attributes = map[string]attribute{
	"T-152": {"表示設定", "中"},
	"T-153": {"同期", "高"},
	"T-154": {"安全性", "高"},
	"T-155": {"オフライン動作", "中"},
	"T-156": {"画面の操作", "中"},
	"T-157": {"About とライセンス", "中"},
	"T-158": {"同期", "高"},
	"T-159": {"テスト結果の記録", "中"},
}

// appTarget は、Wails v3 と v2 の両方で行うテストの「対象」の値。
const appTarget = "アプリ"

const (
	sheetCover = "表紙"
	sheetGuide = "記入方法"
	sheetList  = "テスト一覧"
	sheetSteps = "テスト手順"

	resultPass = "合格"
	resultFail = "不合格"
	resultTodo = "未実施"
	resultSkip = "対象外"

	lineHeight   = 15.0
	maxRowHeight = 409.0
)

// run1 は、1つのテストを1つの環境で行う単位で、テスト一覧の1行になる。
type run1 struct {
	testCase
	attribute
	Environment string
	First, Last int // テスト手順シートの行
}

func environments(target string) []string {
	if target == appTarget {
		return []string{
			"Windows 11 実機 / Wails v3 の確認用アプリ",
			"Windows 11 実機 / Wails v2 の確認用アプリ",
		}
	}
	return []string{"Windows 11 実機 / " + target}
}

type column struct {
	name  string
	width float64
	input bool // 実施者が書く欄
}

// writer は、最初に起きたエラーを覚えて、エクセルの操作を続けて書けるようにする。
type writer struct {
	f      *excelize.File
	styles map[string]int
	err    error
}

func (w *writer) check(err error) {
	if w.err == nil && err != nil {
		w.err = err
	}
}

func cellName(col, row int) string {
	name, err := excelize.CoordinatesToCellName(col, row)
	if err != nil {
		panic(err) // 列と行は、このプログラムが決める正の数だけを渡す。
	}
	return name
}

func (w *writer) set(sheet string, col, row int, value any, style string) {
	cell := cellName(col, row)
	w.check(w.f.SetCellValue(sheet, cell, value))
	w.style(sheet, col, row, col, row, style)
}

func (w *writer) formula(sheet string, col, row int, formula, style string) {
	w.check(w.f.SetCellFormula(sheet, cellName(col, row), formula))
	w.style(sheet, col, row, col, row, style)
}

func (w *writer) style(sheet string, col1, row1, col2, row2 int, style string) {
	id, ok := w.styles[style]
	if !ok {
		w.check(fmt.Errorf("書式 %q がありません", style))
		return
	}
	w.check(w.f.SetCellStyle(sheet, cellName(col1, row1), cellName(col2, row2), id))
}

func (w *writer) newStyles() {
	border := []excelize.Border{
		{Type: "left", Color: "808080", Style: 1},
		{Type: "right", Color: "808080", Style: 1},
		{Type: "top", Color: "808080", Style: 1},
		{Type: "bottom", Color: "808080", Style: 1},
	}
	fill := func(color string) excelize.Fill {
		return excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{color}}
	}
	wrap := &excelize.Alignment{Vertical: "top", WrapText: true}
	center := &excelize.Alignment{Vertical: "top", Horizontal: "center", WrapText: true}
	date := "yyyy-mm-dd"

	for name, s := range map[string]*excelize.Style{
		"title":   {Font: &excelize.Font{Bold: true, Size: 14, Family: "Meiryo UI"}},
		"section": {Font: &excelize.Font{Bold: true, Size: 11, Family: "Meiryo UI"}},
		"header":  {Border: border, Fill: fill("1F4E78"), Alignment: center, Font: &excelize.Font{Bold: true, Color: "FFFFFF", Family: "Meiryo UI", Size: 10}},
		"label":   {Border: border, Fill: fill("D9E1F2"), Alignment: wrap},
		"text":    {Border: border, Alignment: wrap},
		"center":  {Border: border, Alignment: center},
		"input":   {Border: border, Fill: fill("FFF2CC"), Alignment: wrap, NumFmt: 49}, // 49 は文字列
		"choice":  {Border: border, Fill: fill("FFF2CC"), Alignment: center},
		"date":    {Border: border, Fill: fill("FFF2CC"), Alignment: center, CustomNumFmt: &date},
	} {
		id, err := w.f.NewStyle(s)
		w.check(err)
		w.styles[name] = id
	}
}

// textLines は、幅 width の列に text を折り返して表示するときの行数を見積もる。
func textLines(text string, width float64) int {
	usable := math.Max(width-1.5, 1)
	total := 0
	for _, line := range strings.Split(text, "\n") {
		length := 0.0
		for _, r := range line {
			if r < 0x80 {
				length++
			} else {
				length += 2
			}
		}
		total += max(1, int(math.Ceil(length/usable)))
	}
	return total
}

func textHeight(text string, width float64) float64 {
	return float64(textLines(text, width))*lineHeight + 3
}

// sheetSetup は、列の幅と、印刷の設定をする。
func (w *writer) sheetSetup(sheet string, widths []float64) {
	for i, width := range widths {
		name, err := excelize.ColumnNumberToName(i + 1)
		w.check(err)
		w.check(w.f.SetColWidth(sheet, name, name, width))
	}
	size, fitWidth, fitHeight := 8, 1, 0 // 8 は A3
	orientation := "landscape"
	w.check(w.f.SetPageLayout(sheet, &excelize.PageLayoutOptions{
		Size: &size, Orientation: &orientation, FitToWidth: &fitWidth, FitToHeight: &fitHeight,
	}))
	w.fitToPage(sheet)
	w.check(w.f.SetHeaderFooter(sheet, &excelize.HeaderFooterOptions{
		OddFooter: "&L&A&R&P / &N",
	}))
}

// fitToPage は、印刷の「ページ数に合わせる」を有効にする。
// AutoFilter はシートの設定を書き換えるので、その後にも呼ぶ。
func (w *writer) fitToPage(sheet string) {
	fit := true
	w.check(w.f.SetSheetProps(sheet, &excelize.SheetPropsOptions{FitToPage: &fit}))
}

// table は、1行目に見出しを書き、見出しの固定、絞り込み、印刷の見出しを設定する。
func (w *writer) table(sheet string, columns []column, lastRow, frozenCols int) {
	widths := make([]float64, len(columns))
	for i, c := range columns {
		widths[i] = c.width
		w.set(sheet, i+1, 1, c.name, "header")
	}
	w.sheetSetup(sheet, widths)
	w.check(w.f.SetPanes(sheet, &excelize.Panes{
		Freeze: true, XSplit: frozenCols, YSplit: 1,
		TopLeftCell: cellName(frozenCols+1, 2), ActivePane: "bottomRight",
	}))
	w.check(w.f.AutoFilter(sheet, "A1:"+cellName(len(columns), lastRow), nil))
	w.fitToPage(sheet)
	w.printTitles(sheet, "'"+sheet+"'!$1:$1")
}

func (w *writer) printTitles(sheet, refersTo string) {
	w.check(w.f.SetDefinedName(&excelize.DefinedName{
		Name: "_xlnm.Print_Titles", RefersTo: refersTo, Scope: sheet,
	}))
}

// splitPrint は、cell の列から次のページにして、幅2ページで印刷する。
// 2ページ目にも、左端の No. と ID の列を印刷する。
func (w *writer) splitPrint(sheet, cell string) {
	width := 2
	w.check(w.f.SetPageLayout(sheet, &excelize.PageLayoutOptions{FitToWidth: &width}))
	w.check(w.f.InsertPageBreak(sheet, cell))
	w.check(w.f.DeleteDefinedName(&excelize.DefinedName{Name: "_xlnm.Print_Titles", Scope: sheet}))
	w.printTitles(sheet, "'"+sheet+"'!$A:$B,'"+sheet+"'!$1:$1")
}

func (w *writer) choices(sheet, ref string, values ...string) {
	dv := excelize.NewDataValidation(true)
	dv.Sqref = ref
	w.check(dv.SetDropList(values))
	dv.SetError(excelize.DataValidationErrorStyleStop, "入力できない値です",
		"次から選んでください: "+strings.Join(values, "、"))
	w.check(w.f.AddDataValidation(sheet, dv))
}

// colorResults は、結果の値に応じて、セルの色を変える。
func (w *writer) colorResults(sheet, ref string) {
	first, _, _ := strings.Cut(ref, ":")
	var formats []excelize.ConditionalFormatOptions
	for _, c := range []struct{ value, font, fill string }{
		{resultPass, "006100", "C6EFCE"},
		{resultFail, "9C0006", "FFC7CE"},
		{resultSkip, "404040", "D9D9D9"},
		{"対象外あり", "9C5700", "FFEB9C"},
	} {
		id, err := w.f.NewConditionalStyle(&excelize.Style{
			Font: &excelize.Font{Color: c.font},
			Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{c.fill}},
		})
		w.check(err)
		formats = append(formats, excelize.ConditionalFormatOptions{
			Type: "formula", Criteria: fmt.Sprintf(`%s="%s"`, first, c.value), Format: &id,
		})
	}
	w.check(w.f.SetConditionalFormat(sheet, ref, formats))
}

// buildWorkbook は、仕様書のテストから、エクセルファイルを作る。
func buildWorkbook(tests []testCase, info bookInfo) (*excelize.File, error) {
	var runs []run1
	row := 2
	for _, t := range tests {
		a, ok := attributes[t.ID]
		if !ok {
			return nil, fmt.Errorf("%s の分類と優先度がありません。tests/manualsheet の attributes に加えてください", t.ID)
		}
		for _, env := range environments(t.Target) {
			runs = append(runs, run1{t, a, env, row, row + len(t.Steps) - 1})
			row += len(t.Steps)
		}
	}
	if len(runs) == 0 {
		return nil, fmt.Errorf("テストが1件もありません")
	}

	w := &writer{f: excelize.NewFile(), styles: map[string]int{}}
	w.check(w.f.SetDefaultFont("Meiryo UI"))
	w.newStyles()
	w.check(w.f.SetSheetName("Sheet1", sheetCover))
	for _, name := range []string{sheetGuide, sheetList, sheetSteps} {
		_, err := w.f.NewSheet(name)
		w.check(err)
	}

	w.cover(runs, info)
	w.guide()
	w.list(runs)
	w.steps(runs, info)

	full := true
	w.check(w.f.SetCalcProps(&excelize.CalcPropsOptions{FullCalcOnLoad: &full}))
	if w.err != nil {
		w.f.Close()
		return nil, w.err
	}
	return w.f, nil
}

func (w *writer) steps(runs []run1, info bookInfo) {
	columns := []column{
		{"No.", 6, false}, {"ID", 8, false}, {"テストグループ", 14, false}, {"テスト環境", 22, false},
		{"優先度", 8, false}, {"テスト概要", 24, false}, {"前提条件", 40, false}, {"手順", 6, false},
		{"テスト手順", 46, false}, {"テスト確認内容", 46, false}, {"後処理・注意", 22, false},
		{"関連要求", 12, false}, {"関連仕様", 12, false},
		{"テスト実施日", 13, true}, {"ソフトウェアバージョン", 18, true}, {"実施環境", 22, true},
		{"実施者", 12, true}, {"テスト確認結果", 13, true}, {"実測・備考", 36, true},
		{"不具合番号", 12, true}, {"確認者", 12, true}, {"確認日", 13, true},
	}
	last := runs[len(runs)-1].Last
	no := 0
	for _, r := range runs {
		heights := make([]float64, len(r.Steps))
		for i, s := range r.Steps {
			row := r.First + i
			no++
			for col, v := range map[int]any{1: no, 2: r.ID, 3: r.Group, 5: r.Priority, 8: s.Number} {
				w.set(sheetSteps, col, row, v, "center")
			}
			w.set(sheetSteps, 4, row, r.Environment, "text")
			w.set(sheetSteps, 9, row, s.Action, "text")
			w.set(sheetSteps, 10, row, s.Expected, "text")
			for col := 14; col <= len(columns); col++ {
				w.set(sheetSteps, col, row, nil, "input")
			}
			w.style(sheetSteps, 14, row, 14, row, "date")
			w.style(sheetSteps, 18, row, 18, row, "choice")
			w.style(sheetSteps, 22, row, 22, row, "date")
			w.set(sheetSteps, 15, row, info.Version, "input")
			heights[i] = math.Max(
				math.Max(textHeight(s.Action, columns[8].width), textHeight(s.Expected, columns[9].width)),
				textHeight(r.Environment, columns[3].width))
		}

		// テストごとの内容は、手順の行をまとめたセルに書く。
		needed := 0.0
		for col, v := range map[int]string{6: r.Title, 7: r.Precondition, 11: r.Notes, 12: r.Requirements, 13: r.Design} {
			w.set(sheetSteps, col, r.First, v, "text")
			w.style(sheetSteps, col, r.First, col, r.Last, "text")
			if r.First != r.Last {
				w.check(w.f.MergeCell(sheetSteps, cellName(col, r.First), cellName(col, r.Last)))
			}
			needed = math.Max(needed, textHeight(v, columns[col-1].width))
		}
		total := 0.0
		for _, h := range heights {
			total += h
		}
		extra := math.Max(needed-total, 0) / float64(len(heights))
		for i, h := range heights {
			w.check(w.f.SetRowHeight(sheetSteps, r.First+i, math.Min(math.Ceil(h+extra), maxRowHeight)))
		}
	}
	w.table(sheetSteps, columns, last, 5)
	// テスト実施日（N列）から後の記入欄を、2ページ目にする。
	w.splitPrint(sheetSteps, "N1")
	results := fmt.Sprintf("R2:R%d", last)
	w.choices(sheetSteps, results, resultPass, resultFail, resultTodo, resultSkip)
	w.colorResults(sheetSteps, results)
}

func (w *writer) list(runs []run1) {
	columns := []column{
		{"No.", 6, false}, {"ID", 8, false}, {"テストグループ", 18, false}, {"テスト環境", 40, false},
		{"優先度", 8, false}, {"テスト概要", 50, false}, {"手動で行う理由", 40, false}, {"関連要求", 14, false},
		{"手順数", 8, false}, {"合格", 7, false}, {"不合格", 8, false}, {"未実施", 8, false}, {"対象外", 8, false},
		{"判定", 12, false}, {"不具合番号", 16, false}, {"備考", 30, true},
	}
	for i, r := range runs {
		row := i + 2
		for col, v := range map[int]any{1: i + 1, 2: r.ID, 3: r.Group, 5: r.Priority, 9: len(r.Steps)} {
			w.set(sheetList, col, row, v, "center")
		}
		for col, v := range map[int]string{4: r.Environment, 6: r.Title, 7: r.ManualReason, 8: r.Requirements} {
			w.set(sheetList, col, row, v, "text")
		}
		results := fmt.Sprintf("'%s'!$R$%d:$R$%d", sheetSteps, r.First, r.Last)
		bugs := fmt.Sprintf("'%s'!$T$%d:$T$%d", sheetSteps, r.First, r.Last)
		w.formula(sheetList, 10, row, fmt.Sprintf(`COUNTIF(%s,"%s")`, results, resultPass), "center")
		w.formula(sheetList, 11, row, fmt.Sprintf(`COUNTIF(%s,"%s")`, results, resultFail), "center")
		w.formula(sheetList, 12, row, fmt.Sprintf("I%d-J%d-K%d-M%d", row, row, row, row), "center")
		w.formula(sheetList, 13, row, fmt.Sprintf(`COUNTIF(%s,"%s")`, results, resultSkip), "center")
		w.formula(sheetList, 14, row, fmt.Sprintf(
			`IF(K%[1]d>0,"%[2]s",IF(L%[1]d>0,"%[3]s",IF(M%[1]d=I%[1]d,"%[4]s",IF(M%[1]d>0,"%[4]sあり","%[5]s"))))`,
			row, resultFail, resultTodo, resultSkip, resultPass), "center")
		w.formula(sheetList, 15, row, fmt.Sprintf(`_xlfn.TEXTJOIN(", ",TRUE,%s)`, bugs), "text")
		w.set(sheetList, 16, row, nil, "input")
		w.check(w.f.SetRowHeight(sheetList, row, math.Max(
			textHeight(r.Title, columns[5].width),
			math.Max(textHeight(r.ManualReason, columns[6].width), textHeight(r.Requirements, columns[7].width)))))
	}
	last := len(runs) + 1
	w.table(sheetList, columns, last, 2)
	w.colorResults(sheetList, fmt.Sprintf("N2:N%d", last))
}

func (w *writer) cover(runs []run1, info bookInfo) {
	const s = sheetCover
	w.sheetSetup(s, []float64{36, 16, 16, 16, 16, 16})
	w.set(s, 1, 1, "MarkViewKit システムテスト（手動） テスト仕様・結果", "title")
	row := 3

	section := func(title string) {
		w.set(s, 1, row, title, "section")
		row++
	}
	// item は、項目の名前と、B〜F 列をまとめた値の欄を1行に書く。
	item := func(label string, value any, style string) {
		w.set(s, 1, row, label, "label")
		w.style(s, 2, row, 6, row, style)
		w.check(w.f.SetCellValue(s, cellName(2, row), value))
		w.check(w.f.MergeCell(s, cellName(2, row), cellName(6, row)))
		row++
	}

	section("文書の情報")
	item("ソフトウェアバージョン", info.Version, "text")
	item("作成時のコミット", info.Commit, "text")
	item("作成日", info.Created.Format("2006-01-02"), "text")
	item("元の仕様書", specPath, "text")
	row++

	section("実施の記録")
	for _, label := range []string{
		"確認したコミット", "実施開始日", "実施終了日", "実施者", "Windows の版", "CPU の種類",
		"Wails v3 の版", "Wails v2 の版", "WebView2 の版", "確認者", "確認日",
	} {
		style := "input"
		if strings.HasSuffix(label, "日") {
			style = "date"
		}
		item(label, nil, style)
	}
	row++

	section("実施前の確認")
	first := row
	for _, label := range []string{
		"自動テストがすべて合格している",
		"Wails v3 のコマンドの導入を、始める前にユーザに確認した",
		"確認用アプリを task app:v3 と task app:v2 でビルドした",
	} {
		item(label, nil, "choice")
		w.check(w.f.SetRowHeight(s, row-1, textHeight(label, 36)))
	}
	w.choices(s, fmt.Sprintf("B%d:B%d", first, row-1), "はい", "いいえ")
	row++

	section("集計（テストと環境の組ごと）")
	header := []string{"テスト環境の区分", "件数", resultPass, resultFail, resultTodo, "対象外を含む"}
	for i, h := range header {
		w.set(s, i+1, row, h, "header")
	}
	row++
	last := len(runs) + 1
	env := fmt.Sprintf("'%s'!$D$2:$D$%d", sheetList, last)
	verdict := fmt.Sprintf("'%s'!$N$2:$N$%d", sheetList, last)
	firstSum := row
	for _, group := range []struct{ label, pattern string }{
		{"Wails v3 の確認用アプリ", "*Wails v3*"},
		{"Wails v2 の確認用アプリ", "*Wails v2*"},
		{"そのほか", ""},
	} {
		w.set(s, 1, row, group.label, "label")
		for i, value := range []string{"", resultPass, resultFail, resultTodo, resultSkip + "*"} {
			col := i + 2
			var formula string
			switch {
			case group.pattern != "" && value == "":
				formula = fmt.Sprintf(`COUNTIF(%s,"%s")`, env, group.pattern)
			case group.pattern != "":
				formula = fmt.Sprintf(`COUNTIFS(%s,"%s",%s,"%s")`, env, group.pattern, verdict, value)
			case value == "":
				formula = fmt.Sprintf(`COUNTIFS(%[1]s,"<>*Wails v3*",%[1]s,"<>*Wails v2*")`, env)
			default:
				formula = fmt.Sprintf(`COUNTIFS(%[1]s,"<>*Wails v3*",%[1]s,"<>*Wails v2*",%[2]s,"%[3]s")`, env, verdict, value)
			}
			w.formula(s, col, row, formula, "center")
		}
		row++
	}
	w.set(s, 1, row, "合計", "label")
	for col := 2; col <= len(header); col++ {
		w.formula(s, col, row, fmt.Sprintf("SUM(%s:%s)", cellName(col, firstSum), cellName(col, row-1)), "center")
	}
	total := row
	row += 2

	// 実行されなかったテストは合格としないので、すべて合格した場合だけ「合格」にする。
	w.set(s, 1, row, "総合判定", "label")
	w.formula(s, 2, row, fmt.Sprintf(`IF(D%[1]d>0,"%[2]s",IF(C%[1]d=B%[1]d,"%[3]s","未完了"))`,
		total, resultFail, resultPass), "center")
	w.colorResults(s, cellName(2, row))
}

func (w *writer) guide() {
	const s = sheetGuide
	w.sheetSetup(s, []float64{24, 100})
	w.set(s, 1, 1, "記入方法", "title")
	w.set(s, 1, 2, "項目", "header")
	w.set(s, 2, 2, "内容", "header")
	for i, r := range [][2]string{
		{"記入する欄", "黄色の欄に書く。表紙の「実施の記録」と「実施前の確認」を先に書く。"},
		{"始める前", "自動テストがすべて合格していることを確かめる。Wails v3 のコマンドの導入については、始める前にユーザに確認する。"},
		{"対象が「アプリ」のテスト", "task app:v3 と task app:v2 でビルドした確認用アプリの両方で行う。Wails の版ごとに行がある。"},
		{"テスト確認結果", "手順ごとに、合格、不合格、未実施、対象外から選ぶ。空欄は未実施として数える。気付いたことは「実測・備考」に書く。"},
		{"不合格の扱い", "不合格の手順が1つでもあれば、そのテストは不合格とする。直した後は、そのテストの最初の手順からやり直す。不具合番号には、docs/bugs/ のバグ報告書の番号や名前を書く。"},
		{"テスト一覧と表紙", "判定と件数は数式で求めるので、書き換えない。手順の行は並べ替えない。"},
		{"優先度", "高: 安全性と、開発者が始めない同期や中断で生成物を壊さないことに関わるテスト。中: そのほか。"},
	} {
		row := i + 3
		w.set(s, 1, row, r[0], "label")
		w.set(s, 2, row, r[1], "text")
		w.check(w.f.SetRowHeight(s, row, textHeight(r[1], 100)))
	}
}
