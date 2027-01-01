// dom.js — 表示領域の iframe の中を、利用者から見える形で読む。

const BLOCKS = {
  mermaid: "[data-mermaid]",
  plantuml: "[data-plantuml], [data-puml-error]",
  wavedrom: "[data-wavedrom]",
};
const ERRORS = { mermaid: ".mermaid-error", plantuml: ".plantuml-error", wavedrom: ".wavedrom-error" };

// visible は、要素が画面に出ているか（スクロールの位置は問わない）を返す。
export function visible(element) {
  if (!element || !element.isConnected) return false;
  const style = element.ownerDocument.defaultView.getComputedStyle(element);
  return style.visibility !== "hidden" && style.display !== "none" && element.getClientRects().length > 0;
}

// hex は、rgb() の色を #rrggbb にする。透明なら "transparent"、半透明なら元の値のまま返す。
export function hex(color) {
  const m = /^rgba?\((\d+), (\d+), (\d+)(?:, ([\d.]+))?\)$/.exec(color);
  if (!m) return color;
  if (m[4] === "0") return "transparent";
  if (m[4] !== undefined) return color;
  return `#${[1, 2, 3].map((i) => Number(m[i]).toString(16).padStart(2, "0")).join("")}`;
}

// color は、計算後の色を読む。
export function color(element, property = "color") {
  return hex(element.ownerDocument.defaultView.getComputedStyle(element)[property]);
}

// background は、表示領域の背景の色を返す。
export const background = (doc) => color(doc.getElementById("viewer"), "backgroundColor");

// blocks は、図の種類ごとのブロックを、文書の順に返す。
export const blocks = (doc, kind) => [...doc.querySelectorAll(`#markdown :is(${BLOCKS[kind]})`)];

// diagram は、ブロックの中の、描かれた図（svg か、WaveDrom の img）を返す。なければ null。
export function diagram(block) {
  const found = [...block.querySelectorAll("svg, .wavedrom-rendered img")].find((e) => visible(e) && !e.closest("button"));
  return found || null;
}

// diagrams は、描かれた図をすべて返す。
export const diagrams = (doc, kind) => blocks(doc, kind).map(diagram).filter(Boolean);

// errorText は、ブロックのエラーの文を返す。なければ null。
export function errorText(block, kind) {
  const line = block.querySelector(ERRORS[kind]);
  return line && visible(line) ? line.textContent : null;
}

// source は、ブロックに見えている元のコードを返す。見えていなければ null。
export function source(block) {
  const pre = [...block.querySelectorAll("pre")].find(visible);
  return pre ? pre.textContent.replace(/\n$/, "") : null;
}

// svgOf は、図の SVG を返す。WaveDrom の図は data: の画像なので、SVG を取り出して host の中に置く。
function svgOf(element, host) {
  if (element.localName === "svg") return element;
  const m = /^data:image\/svg\+xml(;[^,]*)?,(.*)$/s.exec(element.src);
  if (!m) throw new Error(`WaveDrom の図が data: の SVG ではない: ${element.src.slice(0, 80)}`);
  const text = /;base64/.test(m[1] || "")
    ? new TextDecoder().decode(Uint8Array.from(atob(m[2]), (c) => c.charCodeAt(0)))
    : decodeURIComponent(m[2]);
  host.innerHTML = text;
  const svg = host.querySelector("svg");
  if (!svg) throw new Error("WaveDrom の画像に SVG がない");
  return svg;
}

// diagramColors は、「図の色」（system-rendering.md）を返す。図形と文字の fill と stroke の計算後の値を、順に並べる。
// 図が1つもないと比べたことにならないので、例外にする。
export function diagramColors(doc, kind) {
  const list = diagrams(doc, kind);
  if (!list.length) throw new Error(`図がない: ${kind}`);
  const host = document.createElement("div");
  host.style.cssText = "position:absolute;left:-10000px;top:0;";
  document.body.append(host);
  try {
    return list.map((element) => {
      const svg = svgOf(element, host);
      const view = svg.ownerDocument.defaultView;
      const shapes = svg.querySelectorAll("path, rect, circle, ellipse, polygon, polyline, line, text, tspan, foreignObject *");
      const colors = [...shapes].filter((e) => !e.closest("defs, marker")).map((e) => {
        const style = view.getComputedStyle(e);
        return e.closest("foreignObject") ? hex(style.color) : `${hex(style.fill)}/${hex(style.stroke)}`;
      });
      if (!colors.length) throw new Error(`図の中に図形がない: ${kind}`);
      return colors;
    });
  } finally {
    host.remove();
  }
}

// frontMatter は、見えている Front Matter の部分を返す。
export function frontMatter(doc) {
  const shown = (name) => [...doc.querySelectorAll(`#markdown .${name}`)].some(visible);
  return { table: shown("front-matter-table"), source: shown("front-matter-source") };
}

// placeholders は、代替テキストの枠の文字を、文書の順に返す。
export const placeholders = (doc) => [...doc.querySelectorAll("#markdown span.img-broken")].filter(visible).map((e) => e.textContent);

// images は、本文の画像（図の中を除く）を返す。
export const images = (doc) => [...doc.querySelectorAll("#markdown img")].filter((e) => !e.closest(".code-block"));

// size は、画像の元の大きさと、表示の大きさが 0 ではないかを返す。
export function size(img) {
  const box = img.getBoundingClientRect();
  return { width: img.naturalWidth, height: img.naturalHeight, shown: visible(img) && box.width > 0 && box.height > 0 };
}

// heading は、文字が一致する見出しを返す。見出しのリンクのアイコンは文字に含めない。
export function heading(doc, text) {
  const found = [...doc.querySelectorAll("#markdown :is(h1, h2, h3, h4, h5, h6)")].find((h) => h.textContent.trim() === text);
  if (!found) throw new Error(`見出しがない: ${text}`);
  return found;
}

// topOf は、表示領域の上端から要素の上端までの距離（px）を返す。
export function topOf(element) {
  const viewer = element.ownerDocument.getElementById("viewer");
  return element.getBoundingClientRect().top - viewer.getBoundingClientRect().top;
}

// scrollTop は、本文のスクロールの位置を返す。
export const scrollTop = (doc) => doc.getElementById("viewer").scrollTop;

// link は、文字が一致するリンクを返す。
export function link(doc, text) {
  const found = [...doc.querySelectorAll("#markdown a")].find((a) => a.textContent.trim() === text);
  if (!found) throw new Error(`リンクがない: ${text}`);
  return found;
}

// press は、画面のスクリプトからリンクを押す。図の中の SVG の要素には click() がないので、イベントを送る。
export function press(element) {
  if (typeof element.click === "function") {
    element.click();
    return;
  }
  const view = element.ownerDocument.defaultView;
  element.dispatchEvent(new view.MouseEvent("click", { bubbles: true, cancelable: true, view }));
}
