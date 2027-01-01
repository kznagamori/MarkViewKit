// api.js — 同期元のアプリの Go の API の代わり（D-12 の差し替え）。

// copyToClipboard は、コピーせずにエラーを返す。null を返すと、copy.js がコピーに成功したと表示するためである。
export async function copyToClipboard(text) {
  return { kind: "clipboard", message: "コピーの機能はありません", path: "", size: 0, limit: 0 };
}
