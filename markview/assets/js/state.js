// state.js — 同期元から写した処理が読む、描画の状態（D-12 の差し替え）。

// 名前と既定値は、同期元の state.js に合わせる。表示設定の4項目は、描画のたびに frame.js が書き込む。
export const state = {
  doc: null, // 表示中の文書 { kind, refKey }。まだなければ null
  theme: "light", // "light" | "dark"
  gitHubView: false,
  mermaidTheme: "default", // "default" | "mono" | "classic" | "github"
  mermaidColor: "", // "" | "indigo" | "emerald" | "rose" | "amber" | "midnight"
  plantumlTheme: "default", // "default" | "mono" | "classic"
  plantumlColor: "", // mermaidColor と同じ
  wavedromTheme: "default", // "default" | "mono"
  frontMatter: "hidden", // "hidden" | "table" | "source"
  lazy: { mermaid: false, katex: false, plantuml: false, wavedrom: false }, // 読み込み済みの部品
  // mermaidlimit.js と frame.js が共有する（同期元にはない）。abort は今の依頼の打ち切りの合図、failure は最後に始めた図の失敗の種類
  mermaidRun: { abort: new AbortController(), failure: "" }, // failure は "" | "timeout" | "load-failed"
};

// diagramLook は、図の見え方を決める設定を1つの文字列にする。計算は同期元と同じ。
export function diagramLook() {
  return [state.theme, state.mermaidTheme, state.mermaidColor, state.plantumlTheme, state.plantumlColor, state.wavedromTheme].join("/");
}

// saveConfig は何もしない。設定は利用アプリが持ち、ここでは保存しない。
export function saveConfig() {
  return Promise.resolve();
}
