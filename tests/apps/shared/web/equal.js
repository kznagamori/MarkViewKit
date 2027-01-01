// equal.js — 値の比べ方と、失敗したときの表示。

export function equal(a, b) {
  if (Object.is(a, b)) return true;
  if (typeof a !== "object" || typeof b !== "object" || a === null || b === null) return false;
  if (Array.isArray(a) !== Array.isArray(b)) return false;
  const keys = Object.keys(a);
  return keys.length === Object.keys(b).length && keys.every((k) => Object.hasOwn(b, k) && equal(a[k], b[k]));
}

export function describe(value) {
  let text;
  try {
    text = typeof value === "string" ? value : JSON.stringify(value, (k, v) => (v === undefined ? "（undefined）" : v));
  } catch {
    text = String(value);
  }
  text = String(text);
  return text.length > 4000 ? `${text.slice(0, 4000)}…（全体は ${text.length} 文字）` : text;
}
