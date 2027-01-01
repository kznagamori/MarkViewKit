// compare.js — 同期元の画面と生成ライブラリの画面を、要素ごとに比べる（T-106、T-150）。
//
// 同期元の画面は、tests/internal/upstream が配信し、/__upstream/ の中継を通して、同じオリジンの iframe に出す。

import { check } from "./registry.js";
import { color, diagrams, errorText, blocks, visible } from "../dom.js";

const UPSTREAM = "/__upstream";
const PART_SIZE = 30000; // 依頼を分けて送る大きさ（URL の長さの上限より小さくする）
const HEIGHT = 850;

// ---- 同期元の画面 ----

// openUpstream は、同期元の画面に source を描き終えてから返す。使い終わったら close() を呼ぶ。
//   settings  生成ライブラリと同じ名前と値。省略した項目は、同期元の既定値になる
//   baseDir   文書のフォルダー（既定は検証用の文書のフォルダー）
//   parent    iframe を入れる要素（既定は body）
// 同期元は、基準フォルダーの外の画像も外部の画像も、いつも読み込む。allowOutsideImages と
// allowExternalImages は、生成ライブラリの依頼と同じ形で渡せるように受け取るだけで、false は指定できない。
export async function openUpstream(t, {
  source, settings = {}, baseDir = t.info.base, allowOutsideImages = true, allowExternalImages = true, width = 800, height = 600, parent = document.body,
}) {
  if (!allowOutsideImages || !allowExternalImages) throw new Error("同期元の画面では、画像の許可を外せない");
  const id = `${Date.now().toString(36)}-${Math.random().toString(36).slice(2)}`;
  const text = base64url(JSON.stringify({ source, settings, baseDir }));
  const total = Math.ceil(text.length / PART_SIZE);
  for (let part = 0; part < total; part += 1) {
    const data = text.slice(part * PART_SIZE, (part + 1) * PART_SIZE);
    await getJSON(`/__mvk/put?id=${id}&part=${part}&total=${total}&data=${data}`);
  }

  const frame = document.createElement("iframe");
  frame.style.cssText = `display:block;border:0;width:${width}px;height:${height}px;`;
  frame.src = `${UPSTREAM}/?mvk=${id}`;
  const loaded = new Promise((resolve) => frame.addEventListener("load", resolve, { once: true }));
  parent.append(frame);
  const close = () => frame.remove();
  try {
    await loaded;
    const result = frame.contentDocument.getElementById("markdown")
      ? await t.wait(() => frame.contentWindow.mvkUpstream, "同期元の画面の描画", 90000)
      : { error: `画面を読み込めない: ${frame.contentDocument.body?.textContent}` };
    t.need(!result.error, "同期元の画面を表示できる", result.error, "エラーがない");
    return { frame, doc: frame.contentDocument, close };
  } catch (e) {
    close();
    throw e;
  }
}

async function getJSON(path) {
  const response = await fetch(UPSTREAM + path);
  if (!response.ok) throw new Error(`同期元の画面の配信: ${response.status} ${await response.text()}`);
  return response.json();
}

function base64url(text) {
  const bytes = new TextEncoder().encode(text);
  let binary = "";
  for (let i = 0; i < bytes.length; i += 8192) binary += String.fromCharCode(...bytes.subarray(i, i + 8192));
  return btoa(binary).replaceAll("+", "-").replaceAll("/", "_").replace(/=+$/, "");
}

// ---- 要素を集める ----

const STYLES = [
  "color", "background-color",
  ...["top", "right", "bottom", "left"].flatMap((side) => ["width", "style", "color"].map((name) => `border-${side}-${name}`)),
  "font-family", "font-size", "font-weight", "font-style", "line-height",
  "text-decoration-line", "text-decoration-style", "text-decoration-color", "text-decoration-thickness",
  "text-align", "vertical-align", "float", "opacity",
];
const SVG_STYLES = [...STYLES, "fill", "stroke", "stroke-width", "fill-opacity", "stroke-opacity", "stroke-dasharray", "text-anchor"];
const UNSEEN = new Set(["style", "script", "template", "title", "desc", "metadata"]);

// collect は、#markdown の下の表示されている要素を、木の形で集める。
async function collect(doc) {
  const root = doc.getElementById("markdown");
  const origin = root.getBoundingClientRect();
  const view = doc.defaultView;
  const images = [];
  let count = 0;

  const visit = (element, where, svg) => {
    if (UNSEEN.has(element.localName)) return [];
    const style = view.getComputedStyle(element);
    if (style.display === "none") return [];
    const shown = svg ? style.visibility !== "hidden" : style.display === "contents" || (style.visibility !== "hidden" && element.checkVisibility());
    const inner = svg || (element.localName === "svg" ? idsOf(element) : null);
    const children = (path) => {
      const list = [];
      for (const child of element.children) list.push(...visit(child, path, inner));
      return list;
    };
    if (!shown) return children(where);

    count += 1;
    const box = element.getBoundingClientRect();
    const same = [...element.parentElement.children].filter((e) => e.localName === element.localName);
    const path = `${where} > ${element.localName}${same.length > 1 ? `:nth-of-type(${same.indexOf(element) + 1})` : ""}`;
    const clean = (text) => (inner ? inner(text) : text);
    const node = {
      path,
      name: element.localName,
      cls: clean([...element.classList].sort().join(" ")),
      text: clean([...element.childNodes].filter((n) => n.nodeType === Node.TEXT_NODE).map((n) => n.data).join("")),
      before: inner ? "" : view.getComputedStyle(element, "::before").content,
      after: inner ? "" : view.getComputedStyle(element, "::after").content,
      style: Object.fromEntries((inner ? SVG_STYLES : STYLES).map((name) => [name, clean(style.getPropertyValue(name))])),
      box: { 左: box.left - origin.left, 上: box.top - origin.top, 幅: box.width, 高さ: box.height },
      image: null,
    };
    if (element.localName === "img") images.push([node, element]);
    node.children = children(path);
    return [node];
  };
  const children = [...root.children].flatMap((e) => visit(e, "#markdown", null));
  for (const [node, img] of images) node.image = await imageOf(img);
  return {
    count,
    root: { path: "#markdown", name: "article", cls: "", text: "", before: "", after: "", style: {}, box: { 幅: origin.width, 高さ: origin.height }, image: null, children },
  };
}

// idsOf は、図の中の id を、図の中での順番に置き換える関数を返す。id は描くたびに変わる。
function idsOf(svg) {
  const ids = [svg, ...svg.querySelectorAll("[id]")].map((e) => e.id).filter(Boolean);
  const order = new Map([...new Set(ids)].map((id, i) => [id, `<id${i}>`]));
  const own = svg.id;
  return (text) => {
    const urls = text.replace(/url\("?[^"#)]*#([^")]+)"?\)/g, (all, id) => `url(#${order.get(id) || id})`);
    return own ? urls.replaceAll(own, "<svg>") : urls;
  };
}

// imageOf は、画像の比べる値を返す。画像の URL は、署名と、配信の方法の違いで変わるので、内容で比べる。
async function imageOf(img) {
  const url = img.currentSrc || img.src;
  const size = { naturalWidth: img.naturalWidth, naturalHeight: img.naturalHeight };
  if (url.startsWith("data:image/svg+xml") && img.closest(".wavedrom-rendered")) {
    return { ...size, WaveDromのSVG: decodeURIComponent(url.slice(url.indexOf(",") + 1)) };
  }
  if (url.startsWith("data:")) return { ...size, ファイル: url };
  if (new URL(url, location.href).origin !== location.origin) return { ...size, ファイル: url };
  const response = await fetch(url);
  const bytes = new Uint8Array(await response.arrayBuffer());
  let hash = 0xcbf29ce484222325n; // FNV-1a（64ビット）
  for (const b of bytes) hash = BigInt.asUintN(64, (hash ^ BigInt(b)) * 0x100000001b3n);
  return { ...size, ファイル: `状態 ${response.status}、${bytes.length} バイト、${hash.toString(16)}` };
}

// ---- 比べる ----

// compare は、2つの木の違いをすべて返す。[{ where, item, upstream, actual, top }]
function compare(upstream, actual) {
  const diffs = [];
  const add = (node, item, a, b) => diffs.push({ where: `${node.path}${node.text.trim() ? `「${node.text.trim().slice(0, 20)}」` : ""}`, item, upstream: a, actual: b, top: node.box.上 ?? 0 });
  const walk = (a, b) => {
    for (const [item, x, y] of [["文字", a.text, b.text], ["::before の内容", a.before, b.before], ["::after の内容", a.after, b.after]]) {
      if (x !== y) add(a, item, ...around(x, y));
    }
    for (const name of Object.keys(a.style)) if (a.style[name] !== b.style[name]) add(a, `書式 ${name}`, a.style[name], b.style[name]);
    for (const name of Object.keys(a.box)) if (!(Math.abs(a.box[name] - b.box[name]) < 1)) add(a, `位置と大きさ ${name}`, a.box[name], b.box[name]);
    for (const name of new Set([...Object.keys(a.image || {}), ...Object.keys(b.image || {})])) {
      const [x, y] = [a.image?.[name], b.image?.[name]];
      if (x !== y) add(a, `画像 ${name}`, ...(typeof x === "string" && typeof y === "string" ? around(x, y) : [x, y]));
    }

    // 子の並びが違うときは、前と後ろの同じ部分だけを続けて比べる
    const sign = (node) => node.name + (node.cls ? `.${node.cls.replaceAll(" ", ".")}` : "");
    const [p, q] = [a.children, b.children];
    let head = 0;
    while (head < p.length && head < q.length && sign(p[head]) === sign(q[head])) head += 1;
    let tail = 0;
    while (tail < p.length - head && tail < q.length - head && sign(p[p.length - 1 - tail]) === sign(q[q.length - 1 - tail])) tail += 1;
    if (head + tail < p.length || head + tail < q.length) {
      add(a, `要素の構成（${head + 1} 番目の子から）`, p.slice(head, p.length - tail).map(sign), q.slice(head, q.length - tail).map(sign));
    }
    for (let i = 0; i < head; i += 1) walk(p[i], q[i]);
    for (let i = tail; i > 0; i -= 1) walk(p[p.length - i], q[q.length - i]);
  };
  walk(upstream.root, actual.root);
  return diffs;
}

// around は、長い文字の、違いが始まる所の前後だけを返す。
function around(x, y) {
  if (x.length <= 200 && y.length <= 200) return [x, y];
  let i = 0;
  while (i < x.length && x[i] === y[i]) i += 1;
  const cut = (s) => `（${i} 文字目の前後、全体は ${s.length} 文字）${s.slice(Math.max(0, i - 40), i + 120)}`;
  return [cut(x), cut(y)];
}

const report = (diffs) => `${diffs.length} 件\n${diffs.map((d) => `${d.where} / ${d.item}: 同期元 ${JSON.stringify(d.upstream)}、生成ライブラリ ${JSON.stringify(d.actual)}`).join("\n")}`;

// settle は、生成ライブラリの画面の配置が落ち着くまで待つ。完了の通知の後に呼ぶ。
async function settle(t, doc) {
  const root = doc.getElementById("markdown");
  const view = doc.defaultView;
  await t.wait(() => [...root.querySelectorAll("img")].every((img) => img.complete), "画像の読み込み");
  await doc.fonts.ready;
  let [last, same] = ["", 0];
  await t.wait(async () => {
    await Promise.race([new Promise((resolve) => view.requestAnimationFrame(resolve)), t.sleep(200)]);
    const now = [root.querySelectorAll("*").length, root.getBoundingClientRect().height, doc.getElementById("viewer").scrollHeight].join();
    same = now === last ? same + 1 : 0;
    last = now;
    return same >= 5;
  }, "配置が落ち着く");
}

// overlay は、画面の左上に重ねて置く領域を作る。2つの画面を、同じ場所に同じ大きさで順に表示するため。
function overlay(t, width, order) {
  const area = t.newArea({ width, height: HEIGHT });
  Object.assign(area.style, { position: "fixed", left: "0", top: "0", zIndex: String(order), background: "#ffffff" });
  return area;
}

// compareScreens は、同じ依頼を2つの画面に順に表示して比べ、違いを返す。inspect には、2つの document を渡す。
async function compareScreens(t, name, request, { width = 1200, inspect = () => {} } = {}) {
  const full = { baseDir: t.info.base, allowOutsideImages: true, allowExternalImages: true, ...request };
  const areas = [overlay(t, width, 10)];
  let upstream;
  try {
    upstream = await openUpstream(t, { ...full, width, height: HEIGHT, parent: areas[0] });
    const want = await collect(upstream.doc);
    areas.push(overlay(t, width, 11));
    await t.draw(full, { area: areas[1] });
    const doc = t.fdoc(areas[1]);
    await settle(t, doc);
    const got = await collect(doc);
    t.ok(want.count > 0 && got.count > 0, "集めた要素の数が0ではない", [want.count, got.count], "どちらも 1 以上");
    await inspect(upstream.doc, doc);
    const diffs = compare(want, got);
    if (diffs.length) await keep(t, name, diffs, areas, [upstream.doc, doc]);
    return diffs;
  } finally {
    upstream?.close();
    for (const area of areas) area.remove();
  }
}

// keep は、違いと、両方の画面の画像を、結果に加える。tests/browser が tests/results/ に書く。
// アプリでは画面の画像を撮る手段がないので、違いだけを加える。
async function keep(t, name, diffs, areas, docs) {
  t.extra ??= { compare: [] };
  const entry = { name, count: diffs.length, diffs: t.env === "chrome" ? diffs : diffs.slice(0, 200), shots: [] };
  t.extra.compare.push(entry);
  if (t.env !== "chrome") return;
  const top = Math.max(0, Math.min(...diffs.map((d) => d.top)) - 100);
  for (const [i, side] of ["upstream", "markview"].entries()) {
    docs[i].getElementById("viewer").scrollTop = top;
    areas[i].style.zIndex = "20";
    await t.sleep(200); // 描き直した画面を撮るため。合否には関わらない
    entry.shots.push({ side, png: await t.cdp("screenshot") });
    areas[i].style.zIndex = "10";
  }
}

// same は、2つの画面が一致することを確かめる。
async function same(t, name, request, options) {
  const diffs = await compareScreens(t, name, request, options);
  t.ok(diffs.length === 0, "同期元と一致する", report(diffs), "0 件");
}

// ---- T-106 ----

const VIEWS = [
  ["Light、オフ", { theme: "light", gitHubView: "off" }],
  ["Light、オン", { theme: "light", gitHubView: "on" }],
  ["Dark、オフ", { theme: "dark", gitHubView: "off" }],
  ["Dark、オン", { theme: "dark", gitHubView: "on" }],
];
const COLORS = ["indigo", "emerald", "rose", "amber", "midnight"];
// 図の5つの値の、既定値ではない値（F-01、D-20）。
const DIAGRAM_VALUES = {
  mermaidStyle: ["mono", "classic", "github"],
  mermaidColor: COLORS,
  plantumlStyle: ["mono", "classic"],
  plantumlColor: COLORS,
  wavedromStyle: ["mono"],
};
const MONO = { mermaidStyle: "mono", plantumlStyle: "mono", wavedromStyle: "mono" };
const FRONT_MATTER = ["frontmatter-yaml.md", "frontmatter-toml.md", "frontmatter-yaml-broken.md", "frontmatter-toml-broken.md", "frontmatter-alias.md"];
const SHOWCASE = "testdata/showcase.md";

// load は、文書の本文と、基準にするフォルダーを返す。
async function load(t, name) {
  if (name !== SHOWCASE) return { source: await t.doc(name), baseDir: t.info.base };
  const { testdata } = await getJSON("/__mvk/info");
  const response = await fetch(`${UPSTREAM}/__mvk/showcase`);
  t.need(response.ok, "同期元の testdata/showcase.md を読める", response.status, 200);
  return { source: await response.text(), baseDir: testdata };
}

// CONTENTS は、対照として、同期元の画面に、その文書で比べたいものが表示されていることを確かめる。
// どちらの画面も同じように描けていない場合に、一致したとみなさないため。
const count = (selector) => (doc) => [...doc.querySelectorAll(`#markdown ${selector}`)].filter(visible).length;
const images = (doc) => [...doc.querySelectorAll("#markdown img")].filter((e) => visible(e) && e.naturalWidth > 0).length;
const drawn = (kind) => (doc) => (diagrams(doc, kind).length === blocks(doc, kind).length ? diagrams(doc, kind).length : 0);
const CONTENTS = {
  "gfm.md": { 表: count("table"), コード: count(".code-block") },
  "math.md": { 数式: count(".katex") },
  "images.md": { 画像: images },
  "errors.md": { エラー: (doc) => blocks(doc, "mermaid").filter((b) => errorText(b, "mermaid")).length },
  "external.md": { 画像: images, Mermaid: drawn("mermaid") },
  "diagrams.md": { Mermaid: drawn("mermaid"), PlantUML: drawn("plantuml"), WaveDrom: drawn("wavedrom") },
  [SHOWCASE]: { 表: count("table"), 数式: count(".katex"), 画像: images, Mermaid: count(".mermaid-rendered svg") },
};

async function document106(t, name, cases, width) {
  const { source, baseDir } = await load(t, name);
  for (const [label, settings] of cases) {
    await t.case(label, () => same(t, `${name} ${label} ${width}px`, { source, baseDir, settings }, {
      width,
      inspect: (upstream) => {
        for (const [what, get] of Object.entries(CONTENTS[name] || { 段落: count("p") })) {
          // GitHub view では、PlantUML と WaveDrom は図にならず、原文を表示する（F-12）
          if (settings.gitHubView === "on" && ["PlantUML", "WaveDrom"].includes(what)) continue;
          t.ok(get(upstream) > 0, `対照: 同期元の画面に表示されている: ${what}`, get(upstream), "1 以上");
        }
      },
    }));
  }
}

const register = (part, name, cases, width = 1200) => check("T-106", part, { envs: ["chrome"] }, (t) => document106(t, name, cases, width));

for (const name of ["gfm.md", "math.md", "images.md", "errors.md", SHOWCASE]) {
  for (const width of [1200, 600]) register(`${name} ${width}px`, name, VIEWS, width);
}
register("diagrams.md テーマと GitHub view", "diagrams.md", VIEWS);
for (const theme of ["light", "dark"]) {
  for (const [key, values] of Object.entries(DIAGRAM_VALUES)) {
    register(`diagrams.md ${theme} ${key}`, "diagrams.md", values.map((value) => [value, { theme, gitHubView: "off", [key]: value }]));
  }
}
register("diagrams.md GitHub view と個別の設定", "diagrams.md", [["Mono、原文、オン", { theme: "light", gitHubView: "on", frontMatter: "source", ...MONO }]]);
register("external.md", "external.md", [["Light", { theme: "light", gitHubView: "off" }]]);
for (const name of FRONT_MATTER) {
  register(name, name, [
    ...["hidden", "table", "source"].map((frontMatter) => [frontMatter, { theme: "light", gitHubView: "off", frontMatter }]),
    ["GitHub view オン", { theme: "light", gitHubView: "on" }],
  ]);
}
register("diagrams.md 4項目を省略", "diagrams.md", [["省略", {}]]);

// アプリでは、時間の上限に収めるため、幅と設定を絞る。
const APP = { envs: ["app"], groups: ["compare"], os: ["windows"] };
for (const name of ["gfm.md", "math.md", "images.md", "errors.md", "diagrams.md"]) {
  const front = (frontMatter) => (name === "diagrams.md" ? { frontMatter } : {});
  check("T-106", `${name} 800px`, APP, (t) => document106(t, name, [
    ["Light、オフ", { theme: "light", gitHubView: "off", ...front("table") }],
    ["Dark、オフ", { theme: "dark", gitHubView: "off", ...front("source") }],
    ["Light、オン", { theme: "light", gitHubView: "on" }],
  ], 800));
}
check("T-106", "diagrams.md 4項目を省略 800px", APP, (t) => document106(t, "diagrams.md", [["省略", {}]], 800));
check("T-106", "external.md 800px", APP, (t) => document106(t, "external.md", [["Light、オフ", { theme: "light", gitHubView: "off" }]], 800));

// 対照: 比べ方が、色だけの違いと、2 px のずれを見つけられる。
check("T-106", "対照", { groups: ["compare"], os: ["windows"] }, async (t) => {
  const { doc, close } = await openUpstream(t, { source: await t.doc("gfm.md"), settings: { theme: "light", gitHubView: "off" } });
  try {
    const before = await collect(doc);
    t.need(before.count > 0, "集めた要素の数が0ではない", before.count, "1 以上");
    t.equal(compare(before, await collect(doc)), [], "変えなければ一致する");
    const p = doc.querySelector("#markdown > p");
    t.need(p && visible(p), "変える段落がある", String(p), "段落");
    const find = async (change) => {
      p.style.cssText = change;
      const diffs = compare(before, await collect(doc));
      p.style.cssText = "";
      return diffs;
    };
    const colored = await find("color: #123456");
    t.ok(colored.some((d) => d.item === "書式 color" && d.actual === "rgb(18, 52, 86)"), "色だけの違いを見つける", report(colored), "色の違い");
    t.ok(!colored.some((d) => d.item.startsWith("位置")), "色だけを変えたとき、位置の違いはない", report(colored), "位置の違いがない");
    const moved = await find("position: relative; left: 2px");
    t.ok(moved.some((d) => d.item === "位置と大きさ 左" && Math.abs(d.actual - d.upstream - 2) < 0.01), "2 px のずれを見つける", report(moved), "左の位置の違い");
    t.ok(!moved.some((d) => d.item.startsWith("書式")), "ずらしたとき、書式の違いはない", report(moved), "書式の違いがない");
    t.equal(compare(before, await collect(doc)), [], "元に戻すと一致する");
  } finally {
    close();
  }
});

// ---- T-150 ----
// tests/browser/synced_test.go（本物の同期のテスト）だけが実行する。変更の内容は tests/apptest/change_test.go と同じにする。

const CHANGED_COLOR = "#8250df";
const CHANGED_TEXT = "Changed: include directives are rejected.";
const ORIGINAL_TEXT = "Include directives are not supported.";
const LIGHT = { theme: "light", gitHubView: "off" };
const style = (element, name) => element.ownerDocument.defaultView.getComputedStyle(element)[name];
const first = (doc, selector) => doc.querySelector(`#markdown ${selector}`);

// CHANGES の read は、表示から、変更によって変わる値を読む。
const CHANGES = [
  {
    name: "サニタイズ",
    source: "`コード`\n\n<tt>文字</tt>\n",
    read(doc) {
      const [code, p] = [first(doc, "code"), doc.querySelectorAll("#markdown p")[1]];
      const text = p.querySelector("tt") || p;
      const looks = (e) => ["fontFamily", "fontSize", "backgroundColor"].map((name) => style(e, name)).join(" / ");
      return { 文字: p.textContent.trim(), インラインコードと同じ書式: looks(text) === looks(code), 段落と同じ書式: looks(text) === looks(p) };
    },
    changed: { 文字: "文字", インラインコードと同じ書式: false, 段落と同じ書式: true },
    original: { 文字: "文字", インラインコードと同じ書式: true, 段落と同じ書式: false },
  },
  {
    name: "段落の色",
    source: "段落です。\n\n- 項目です。\n",
    read: (doc) => ({ 段落: color(first(doc, "p")), 項目と同じ色: color(first(doc, "p")) === color(first(doc, "li")) }),
    changed: { 段落: CHANGED_COLOR, 項目と同じ色: false },
    original: { 段落: "#1f2328", 項目と同じ色: true },
  },
  {
    name: "取り込みを拒む文",
    source: "```plantuml\n@startuml\n!include common.puml\nAlice -> Bob\n@enduml\n```\n",
    read: (doc) => blocks(doc, "plantuml").map((b) => errorText(b, "plantuml")),
    changed: [CHANGED_TEXT],
    original: [ORIGINAL_TEXT],
  },
];

check("T-150", "変更した同期元", { envs: ["chrome"] }, async (t) => {
  t.equal((await t.call("about")).upstreamVersion, "v1.3.0-rc.1", "UpstreamVersion()");
  for (const c of CHANGES) {
    await t.case(c.name, () => same(t, c.name, { source: c.source, settings: LIGHT }, {
      inspect: (upstream, doc) => {
        t.equal(c.read(upstream), c.changed, "変更した同期元の画面");
        t.equal(c.read(doc), c.changed, "生成ライブラリの表示");
      },
    }));
  }
});

// 対照: 変える前の同期元の画面では元の表示になり、生成ライブラリの表示とは一致しない。
check("T-150", "元の同期元", { envs: ["chrome"] }, async (t) => {
  for (const c of CHANGES) {
    await t.case(c.name, async () => {
      const diffs = await compareScreens(t, c.name, { source: c.source, settings: LIGHT }, {
        inspect: (upstream) => { t.equal(c.read(upstream), c.original, "元の同期元の画面"); },
      });
      t.ok(diffs.length > 0, "変更した版の生成ライブラリとは一致しない", diffs.length, "1 件以上");
    });
  }
});
