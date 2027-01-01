// images.js — 画像の確認（T-113〜T-118。docs/specs/testing/system-rendering.md）。
import { check } from "./registry.js";
import { finish, paragraphShown } from "./rendering.js";
import { background, blocks, diagram, diagramColors, images, placeholders, size, visible } from "/dom.js";

const FRAME = "枠";

// shownAs は、代替テキストが alt の画像が、どう表示されているかを返す。
// 表示されていれば "幅x高さ"、代替テキストの枠なら "枠"、そのほかは見つかった数。
function shownAs(doc, alt) {
  const found = images(doc).filter((i) => i.alt === alt);
  const frames = placeholders(doc).filter((s) => s === alt).length;
  if (found.length === 0 && frames === 1) return FRAME;
  if (found.length === 1 && frames === 0) {
    const { width, height, shown } = size(found[0]);
    return shown ? `${width}x${height}` : `見えない画像（${width}x${height}）`;
  }
  return `画像 ${found.length}、枠 ${frames}`;
}

const allShownAs = (doc, alts) => Object.fromEntries(alts.map((alt) => [alt, shownAs(doc, alt)]));
const times = (n, text) => Array(n).fill(text);

// ---- T-113 ----

check("T-113", "許可に合わせた表示", {}, async (t) => {
  await t.call("file.png", { path: "outside/linked.png", width: 56, height: 45, seed: "linked" });
  await t.call("file.text", { path: "base/secret.txt", text: "secret" });
  try {
    await t.call("file.link", { path: "base/link.png", target: "outside/linked.png" });
    await t.call("file.link", { path: "base/fake.png", target: "base/secret.txt" });
  } catch (e) {
    t.fail("環境が足りない: シンボリックリンクを作れない（Windows では、開発者モードか管理者の権限が必要）", String(e), "リンクを作れる");
  }

  const source = [
    "前の段落です。", "",
    "![中の記法](./images/a.png)", "",
    '<img src="images/a.png" alt="中の要素">', "",
    "![外の相対](../outside/b.png)", "",
    `![外の絶対](<${t.info.outside.replaceAll("\\", "/")}/d.png>)`, "",
    "![外へのリンク](link.png)", "",
    "![ない](none.png)", "",
    "![偽の画像](fake.png)", "",
    "![共有1](//server/share/a.png)", "",
    String.raw`![共有2](\\\\server\\share\\a.png)`, "",
    "後の段落です。", "",
  ].join("\n");
  const inside = { 中の記法: "40x30", 中の要素: "40x30" };
  const never = { ない: FRAME, 偽の画像: FRAME, 共有1: FRAME, 共有2: FRAME };
  const denied = { ...inside, 外の相対: FRAME, 外の絶対: FRAME, 外へのリンク: FRAME, ...never };
  const allowed = { ...inside, 外の相対: "52x41", 外の絶対: "54x43", 外へのリンク: "56x45", ...never };
  const unread = times(2, "image:image-unreadable");
  const shared = times(2, "image:shared-folder");
  const outside = times(3, "image:outside-not-allowed");

  const rows = [];
  const step = (name, options, expected, errors) => t.case(name, async () => {
    rows.push([name, await t.draw({ source, settings: { theme: "light" }, ...options }), errors]);
    const doc = t.fdoc();
    t.equal(allShownAs(doc, Object.keys(expected)), expected, "画像の表示");
    t.equal([paragraphShown(doc, "前の段落です。"), paragraphShown(doc, "後の段落です。")], [true, true], "前後の段落");
  });
  await step("許可なし（1回目）", {}, denied, [...outside, ...unread, ...shared]);
  await step("許可あり", { allowOutsideImages: true }, allowed, [...unread, ...shared]);
  await step("許可なし（3回目）", {}, denied, [...outside, ...unread, ...shared]);
  await step("2つの許可", { allowOutsideImages: true, allowExternalImages: true }, allowed, [...unread, ...shared]);
  // 外の画像の許可を付け、枠になる理由が「外」ではなく、基準フォルダーがないことだけになるようにする。絶対パスは対照。
  await step("基準フォルダーの指定なし", { baseDir: "", allowOutsideImages: true }, {
    中の記法: FRAME, 中の要素: FRAME, 外の相対: FRAME, 外へのリンク: FRAME, ...never, 外の絶対: "54x43",
  }, [...times(6, "image:image-unreadable"), ...shared]);
  await finish(t, rows);
});

// ---- T-114 ----

check("T-114", "画像の書き換え", {}, async (t) => {
  const request = { source: "![書き換える画像](images/swap.png)\n", settings: { theme: "light" } };
  const rows = [];
  for (const [width, height] of [[31, 21], [33, 23]]) {
    await t.case(`${width}x${height}`, async () => {
      await t.call("file.png", { path: "base/images/swap.png", width, height, seed: `swap-${width}` });
      rows.push([`${width}x${height}`, await t.draw(request), []]);
      t.equal(shownAs(t.fdoc(), "書き換える画像"), `${width}x${height}`, "表示された画像");
    });
  }
  await finish(t, rows);
});

// ---- T-115 ----

// picture は、<picture> が3行目にある本文を作る。
const picture = (sourceTag, img) => `前の段落です。\n\n<picture>\n${sourceTag}\n<img src="${img}" alt="候補">\n</picture>\n\n後の段落です。\n`;
const DARK_ONLY = '<source media="(prefers-color-scheme: dark)"';

// drawPictures は、[名前, 本文, テーマ, 期待する表示, 期待するコード（なければ null）] を順に描画して確かめる。
async function drawPictures(t, table) {
  const rows = [];
  for (const [name, source, theme, expected, code] of table) {
    await t.case(name, async () => {
      rows.push([name, await t.draw({ source, settings: { theme } }), code ? [`image:${code}:3`] : []]);
      const doc = t.fdoc();
      t.equal(shownAs(doc, "候補"), expected, "表示");
      t.equal([images(doc).length, placeholders(doc).length], expected === FRAME ? [0, 1] : [1, 0], "画像と枠の数");
    });
  }
  await finish(t, rows, { lines: true });
}

check("T-115", "候補の選び方", {}, async (t) => {
  const themed = picture(`${DARK_ONLY} srcset="images/dark.png">`, "images/light.png");
  await drawPictures(t, [
    ["source が外、img が中", picture('<source srcset="../outside/b.png">', "images/a.png"), "light", "40x30", "outside-not-allowed"],
    ["明暗の条件、Dark", themed, "dark", "64x26", null],
    ["明暗の条件、Light", themed, "light", "60x24", null],
  ]);
});

check("T-115", "候補が残らない場合と、選ばれない候補", { envs: ["chrome"] }, async (t) => {
  const external = `<source srcset="${t.external("/img/50x20/candidate.png")}">`;
  const missing = picture(`${DARK_ONLY} srcset="images/none.png">`, "images/a.png");
  await drawPictures(t, [
    ["source が外部、img が外", picture(external, "../outside/b.png"), "light", FRAME, "external-not-allowed"],
    ["source が外部、img がなし", picture(external, "images/none.png"), "light", FRAME, "external-not-allowed"],
    ["選ばれない source がなし、Light", missing, "light", "40x30", null],
    ["選ばれる source がなし、Dark", missing, "dark", FRAME, "image-unreadable"],
  ]);
});

// ---- T-116 ----

check("T-116", "共有フォルダーの基準フォルダー", { envs: ["app"], os: ["windows"] }, async (t) => {
  const m = /^([A-Za-z]):\\(.+)$/.exec(t.info.base);
  t.need(m, "一時フォルダーの絶対パス", t.info.base, "ドライブ文字で始まる");
  const baseDir = `\\\\localhost\\${m[1]}$\\${m[2]}`;
  const source = "![中](images/a.png)\n\n![外](../outside/b.png)\n";
  const rows = [];
  for (const [name, allowOutsideImages, outside, errors] of [
    ["外の画像の許可なし", false, FRAME, ["image:outside-not-allowed:3"]],
    ["外の画像の許可あり", true, "52x41", []],
  ]) {
    await t.case(name, async () => {
      rows.push([name, await t.draw({ source, settings: { theme: "light" }, baseDir, allowOutsideImages }), errors]);
      t.equal(allShownAs(t.fdoc(), ["中", "外"]), { 中: "40x30", 外: outside }, `画像の表示（${baseDir} を使えない環境でも失敗する）`);
    });
  }
  await finish(t, rows, { lines: true });
});

// ---- T-117、T-118 ----

const EXTERNAL_ALTS = ["記法", "転送", "img 要素", "image 要素", "picture 要素"];
const NETWORK_URL = /(^|[\s,])(https?:)?\/\//i;
const NETWORK_STYLE = /url\(\s*["']?(https?:)?\/\//i;

// networkRefs は、SVG の中の、外部の URL を持つ画像の要素と、書式の中の外部の url() を返す。
function networkRefs(svg) {
  const found = [];
  for (const e of svg.querySelectorAll("*")) {
    if (["img", "image", "feImage"].includes(e.localName)) {
      for (const name of ["src", "srcset", "href", "xlink:href"]) {
        const value = e.getAttribute(name);
        if (value && NETWORK_URL.test(value)) found.push(`${e.localName} ${name}=${value}`);
      }
    }
    const style = e.localName === "style" ? e.textContent : e.getAttribute("style") || "";
    if (NETWORK_STYLE.test(style)) found.push(`${e.localName} の書式`);
  }
  return found;
}

// 図ごとの、見えるはずの文字と、線の数。
const MERMAID = [
  { texts: ["ラベル", "画像のないノード", "除かれる"], lines: 2 },
  { texts: ["画像ノード", "画像のないノード2"], lines: 1 },
  { texts: ["Foo", "name", "Bar"], lines: 1 },
];

// diagramsDrawn は、3つの図が描かれ、文字と線がすべて見えることを確かめ、図を返す。
function diagramsDrawn(t, doc) {
  const svgs = blocks(doc, "mermaid").map(diagram);
  t.need(svgs.length === 3 && svgs.every(Boolean), "描かれた図", svgs.map(Boolean), [true, true, true]);
  svgs.forEach((svg, i) => {
    const words = [...svg.querySelectorAll("text, tspan, foreignObject *")].filter(visible).map((e) => e.textContent.trim());
    for (const text of MERMAID[i].texts) t.ok(words.some((w) => w.includes(text)), `図${i + 1} の文字: ${text}`, words);
    const lines = [...svg.querySelectorAll(".edgePaths path")]
      .filter((p) => !p.closest("defs, marker") && visible(p) && p.getTotalLength() > 0 && p.ownerDocument.defaultView.getComputedStyle(p).stroke !== "none");
    t.ok(lines.length >= MERMAID[i].lines, `図${i + 1} の線の数`, lines.length, `${MERMAID[i].lines} 以上`);
  });
  return svgs;
}

// otherHosts は、CDP の記録のうち、検証用の画面のほかに届いた通信の URL を返す（Chrome だけ）。
// 文書の // で始まる画像は別のホスト名なので、サーバーの記録（文書のホスト名だけ）では分からない。
const otherHosts = async (t) => (await t.cdp("network"))
  .filter((n) => n.received && /^https?:/.test(n.url) && new URL(n.url).origin !== location.origin).map((n) => n.url);

check("T-117", "許可なし、許可あり、許可なし", {}, async (t) => {
  const source = await t.doc("external.md");
  const rows = [];
  const codes = times(7, "image:external-not-allowed"); // 本文の5つと、図のラベルとノードの画像

  const denied = async (name) => {
    await t.call("ext.clear");
    const before = t.env === "chrome" ? (await otherHosts(t)).length : 0;
    const run = await t.draw({ source, settings: { theme: "light" } });
    await t.sleep(1000);
    t.equal((await t.extRequests()).map((r) => r.path), [], "完了の1秒後までに、外部の画像のサーバーに届いた要求");
    if (t.env === "chrome") t.equal((await otherHosts(t)).slice(before), [], "ほかのホストへの通信");
    rows.push([name, run, codes]);

    const doc = t.fdoc();
    t.equal(placeholders(doc), EXTERNAL_ALTS, "枠の文字");
    t.equal(images(doc).length, 0, "本文の画像の数");
    t.equal([paragraphShown(doc, "前の段落です。"), paragraphShown(doc, "最後の段落です。")], [true, true], "前後の段落");
    const svgs = diagramsDrawn(t, doc);
    t.equal(svgs.map(networkRefs), [[], [], []], "図の中の、外部の URL を持つ画像");
    // 空白にする（U-12）: 読めなかった画像の要素が残っていると、壊れた画像の印が出る。
    const broken = svgs.flatMap((svg) => [...svg.querySelectorAll("img[src], img[srcset]")]).filter((i) => i.naturalWidth === 0);
    t.equal(broken.map((i) => i.outerHTML), [], "図の中の、壊れた画像");
    return {
      placeholders: placeholders(doc),
      background: background(doc),
      words: doc.getElementById("markdown").innerText,
      colors: diagramColors(doc, "mermaid"),
      sizes: svgs.map((svg) => {
        const box = svg.getBoundingClientRect();
        return [Math.round(box.width), Math.round(box.height)];
      }),
    };
  };

  let first;
  await t.case("許可なし（1回目）", async () => { first = await denied("1回目"); });

  await t.case("許可あり（対照）", async () => {
    await t.call("ext.clear");
    const run = await t.draw({ source, settings: { theme: "light" }, allowExternalImages: true });
    rows.push(["2回目", run, []]);
    const paths = (await t.extRequests()).map((r) => r.path);
    for (const path of ["/img/101x31/markdown.png", "/img/107x37/label.png", "/img/109x39/node.png"]) t.ok(paths.includes(path), `届いた要求: ${path}`, paths);
    const refs = blocks(t.fdoc(), "mermaid").map(diagram).map((svg) => (svg ? networkRefs(svg).length : -1));
    t.ok(refs[0] > 0 && refs[1] > 0, "同じ調べ方で、図の中の外部の画像が見つかる", refs);
  });

  await t.case("許可なし（3回目）", async () => {
    const third = await denied("3回目");
    t.need(first, "1回目の表示", first);
    t.equal(third, first, "3回目の表示は、1回目と一致する");
  });
  await finish(t, rows);
});

check("T-118", "許可あり", {}, async (t) => {
  await t.call("ext.clear");
  const run = await t.draw({ source: await t.doc("external.md"), settings: { theme: "light" }, allowExternalImages: true });
  await finish(t, [["external.md", run, []]]);
  const doc = t.fdoc();

  t.equal(allShownAs(doc, EXTERNAL_ALTS), {
    記法: "101x31", 転送: "102x32", "img 要素": "103x33", "image 要素": "104x34", "picture 要素": "105x35",
  }, "本文の画像");

  const [label, node] = diagramsDrawn(t, doc);
  const shownBox = (e) => visible(e) && e.getBoundingClientRect().width > 0 && e.getBoundingClientRect().height > 0;
  const labels = [...label.querySelectorAll("img")].filter((i) => i.getAttribute("src") === t.external("/img/107x37/label.png"));
  t.equal(labels.map((i) => [i.naturalWidth, i.naturalHeight, shownBox(i)]), [[107, 37, true]], "ラベルの画像");
  const nodes = [...node.querySelectorAll("image, img")].filter((i) =>
    [i.getAttribute("href"), i.getAttribute("xlink:href"), i.getAttribute("src")].includes(t.external("/img/109x39/node.png")));
  t.equal(nodes.map(shownBox), [true], "ノードの画像");

  // 同じ画像を2回読むことは妨げないので、重なりを除いて比べる。
  const paths = [...new Set((await t.extRequests()).map((r) => r.path))].sort();
  t.equal(paths, [
    "/img/101x31/markdown.png", "/redirect/102x32/redirect.png", "/img/102x32/redirect.png", "/img/103x33/img.png", "/img/104x34/image.png",
    "/img/105x35/source.png", "/img/107x37/label.png", "/img/109x39/node.png",
  ].sort(), "サーバーに届いた要求");
  if (t.env === "chrome") {
    const others = (await otherHosts(t)).filter((url) => !url.startsWith(t.external("/")));
    t.equal(others, [], "文書に書いたホストのほかへの通信（// で始まる画像を含む）");
  }
});
