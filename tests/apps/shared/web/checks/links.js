// links.js — リンクの確認（T-134〜T-139。system-interaction.md の「リンク」）。
//
// 後半の export した関数は、host.js と safety.js でも使う。
import { check } from "./registry.js";
import { diagram, diagrams, blocks, heading, link, press, scrollTop, topOf, visible } from "../dom.js";

// ---- 共通の補助 ----

// until は、get が真になるまで待ち、真になったかを返す。上限を過ぎても止めず、合否は呼ぶ側で記録する。
export async function until(t, get, timeout = 3000) {
  const end = performance.now() + timeout;
  while (performance.now() < end) {
    if (await get()) return true;
    await t.sleep(20);
  }
  return Boolean(await get());
}

// paragraphs は、表示領域より長い本文にするための段落を作る。1つの段落は 40 px ほどの高さになる。
export const paragraphs = (name, count) => Array.from({ length: count }, (_, i) => `${name}の${i + 1}番目の段落です。`).join("\n\n");

// fence は、図のコードブロックを作る。
export const fence = (kind, ...lines) => ["```" + kind, ...lines, "```"].join("\n");

// textHolder は、text を直接含む、見えている要素を返す。サニタイズで a が除かれても、同じ場所を押せる。
export function textHolder(root, text) {
  const found = [...root.querySelectorAll("#markdown *")].find((e) => !["style", "title", "desc", "annotation"].includes(e.localName)
    && [...e.childNodes].some((n) => n.nodeType === Node.TEXT_NODE && n.data.includes(text)) && visible(e));
  if (!found) throw new Error(`文字がない: ${text}`);
  return found;
}

// inView は、要素の上下の中央が、表示領域の見えている範囲にあるかを返す。
export function inView(element) {
  const middle = topOf(element) + element.getBoundingClientRect().height / 2;
  return middle >= 0 && middle < element.ownerDocument.getElementById("viewer").clientHeight;
}

// pointOf は、要素を押せる位置を、画面の左上からの px で返す。本文の見えない所にあれば、先に見える位置まで動かす。
export function pointOf(t, element) {
  const doc = element.ownerDocument;
  const view = doc.defaultView;
  const viewer = view === window ? null : doc.getElementById("viewer");
  const find = () => {
    const range = doc.createRange();
    range.selectNodeContents(element);
    for (const r of [...range.getClientRects(), ...element.getClientRects()]) {
      if (r.width <= 1 || r.height <= 1) continue;
      const [x, y] = [r.left + r.width / 2, r.top + r.height / 2];
      const hit = doc.elementFromPoint(x, y);
      if (hit && (element.contains(hit) || hit.closest("a")?.contains(element))) return { x, y };
    }
    return null;
  };
  let point = find();
  if (!point && viewer) {
    viewer.scrollTop += topOf(element) - viewer.clientHeight / 2;
    point = find();
  }
  if (!point) t.fail("押す位置が見つからない", element.outerHTML.slice(0, 300), "要素が画面に見える");
  const frame = view.frameElement;
  const offset = frame ? frame.getBoundingClientRect() : { left: 0, top: 0 };
  return { x: offset.left + point.x, y: offset.top + point.y };
}

// pressOn は、要素を左ボタンで押す。Chrome では本物のマウスの操作を送り、アプリでは画面のスクリプトから押す。
// input（button、modifiers）は、Chrome だけで指定できる。
export async function pressOn(t, element, input = {}) {
  if (t.env === "chrome") await t.cdp("click", { ...pointOf(t, element), ...input });
  else press(element);
}

// watchPages は、今の画面を控え、「画面が移っていない」ことを確かめる関数を返す。
// URL が同じままの読み直しも見つけるため、iframe の document が同じことも調べる。新しいウィンドウは、Chrome だけで調べる。
export function watchPages(t, area = t.area) {
  const frame = t.frame(area);
  const doc = frame.contentDocument;
  const url = () => {
    try {
      return frame.contentWindow.location.href;
    } catch (e) {
      return `読めない: ${e.name}`;
    }
  };
  const before = { page: location.href, frame: url() };
  return async (label) => {
    const now = { page: location.href, frame: url(), sameDocument: frame.isConnected && frame.contentDocument === doc };
    const want = { ...before, sameDocument: true };
    if (t.env === "chrome") {
      now.windows = (await t.cdp("targets")).length;
      want.windows = 1;
    }
    return t.equal(now, want, `${label}: 画面が移らず、新しいウィンドウが開かない`);
  };
}

// follow は、要素を押し、それで届いた通知を比べる。余分な通知がないことは、最後に expectEvents でまとめて確かめる。
async function follow(t, run, element, expected, label, input) {
  const count = run.events.length;
  await pressOn(t, element, input);
  await until(t, () => run.events.length > count);
  t.equal(run.events.slice(count).map(({ type, href }) => ({ type, href })), [expected], label);
}

const goto = (href) => ({ type: "link", href });
const missing = (href) => ({ type: "missing", href });
const atTop = (element) => Math.abs(topOf(element)) <= 2;

// linksOf は、文字が一致するリンクを、文書の順にすべて返す。
const linksOf = (doc, text) => [...doc.querySelectorAll("#markdown a")].filter((a) => a.textContent.trim() === text);

// nodeLink は、図の中のリンクを返す。
function nodeLink(doc, kind) {
  const found = doc.querySelector(`#markdown .${kind}-rendered svg a`);
  if (!found) throw new Error(`図の中にリンクがない: ${kind}`);
  return found;
}

// ---- T-134 ----

const LONG = `# リンクの見本

[概要](#概要)

[折りたたみの中](#折りたたみの中の見出し)

${paragraphs("前", 30)}

## 概要

${paragraphs("概要", 30)}

<details>
<summary>折りたたみ</summary>

## 折りたたみの中の見出し

${paragraphs("中", 3)}

</details>

${paragraphs("後", 30)}

[空]()

[先頭へ](#)

[先頭へ](#top)

[先頭へ](#TOP)
`;

check("T-134", "見出しと先頭", {}, async (t) => {
  const run = await t.draw({ source: LONG, settings: { theme: "light" } });
  const doc = t.fdoc();
  const pages = watchPages(t);

  await t.case("[概要](#概要)", async () => {
    const target = heading(doc, "概要");
    t.need(topOf(target) > 600, "押す前は、見出しが表示領域の外にある", topOf(target));
    await pressOn(t, link(doc, "概要"));
    await until(t, () => atTop(target));
    t.ok(atTop(target), "見出しが上端から 2 px 以内に来る", topOf(target));
  });

  await t.case("閉じた details の中の見出し", async () => {
    const details = doc.querySelector("#markdown details");
    const target = heading(doc, "折りたたみの中の見出し");
    t.need(!details.open, "押す前は閉じている", details.open);
    await pressOn(t, link(doc, "折りたたみの中"));
    await until(t, () => details.open && atTop(target));
    t.ok(details.open, "折りたたみが開く", details.open);
    t.ok(visible(target) && atTop(target), "見出しが見え、上端から 2 px 以内に来る", topOf(target));
  });

  await t.case("[空]()", async () => {
    const target = textHolder(doc, "空");
    if (!inView(target)) doc.getElementById("viewer").scrollTop += topOf(target) - 300;
    const before = scrollTop(doc);
    t.need(before > 0, "押す前は、先頭ではない", before);
    await pressOn(t, target);
    await t.sleep(300); // 画面が読み直される場合の時間。最後の静観でも、もう一度確かめる
    t.equal(scrollTop(doc), before, "スクロールの位置が変わらない");
    await pages("空のリンク");
  });

  for (const [i, href] of ["#", "#top", "#TOP"].entries()) {
    await t.case(`[先頭へ](${href})`, async () => {
      const target = linksOf(doc, "先頭へ")[i];
      doc.getElementById("viewer").scrollTop = 1e6;
      t.need(scrollTop(doc) > 600, "押す前は、先頭ではない", scrollTop(doc));
      await pressOn(t, target);
      await until(t, () => scrollTop(doc) === 0);
      t.equal(scrollTop(doc), 0, "スクロールの位置");
    });
  }

  await t.expectEvents(run, [{ type: "complete" }], "onLink と onMissingAnchor は呼ばれない");
  await pages("最後");
});

check("T-134", "脚注と、top という id の要素", { envs: ["chrome"] }, async (t) => {
  await t.case("脚注の番号と、戻りのリンク", async () => {
    const run = await t.draw({
      source: `${paragraphs("前", 25)}\n\n番号のある文章です[^1]。\n\n${paragraphs("後", 30)}\n\n[^1]: 脚注の内容です。\n`,
      settings: { theme: "light" },
    });
    const doc = t.fdoc();
    const pages = watchPages(t);
    const number = doc.querySelector('#markdown a[role="doc-noteref"]');
    const back = doc.querySelector('#markdown a[role="doc-backlink"]');
    t.need(number && back, "脚注の番号と、戻りのリンクがある", [Boolean(number), Boolean(back)]);
    const note = textHolder(doc, "脚注の内容です。");

    const from = pointOf(t, number); // 番号が見える位置まで動かす
    t.need(!inView(note), "押す前は、脚注が見えない", topOf(note));
    await t.cdp("click", from);
    await until(t, () => inView(note));
    t.ok(inView(note), "脚注が見える", topOf(note));

    const to = pointOf(t, back);
    t.need(!inView(number), "押す前は、本文の元の場所が見えない", topOf(number));
    await t.cdp("click", to);
    await until(t, () => inView(number));
    t.ok(inView(number), "本文の元の場所が見える", topOf(number));
    await t.expectEvents(run, [{ type: "complete" }], "onLink と onMissingAnchor は呼ばれない");
    await pages("脚注");
  });

  await t.case("[x](#top)", async () => {
    const run = await t.draw({
      source: `[x](#top)\n\n${paragraphs("前", 30)}\n\n<div id="top">目印の要素です。</div>\n\n${paragraphs("後", 30)}\n`,
      settings: { theme: "light" },
    });
    const doc = t.fdoc();
    const pages = watchPages(t);
    const target = textHolder(doc, "目印の要素です。");
    t.need(topOf(target) > 600, "押す前は、要素が表示領域の外にある", topOf(target));
    await pressOn(t, link(doc, "x"));
    await until(t, () => atTop(target));
    t.ok(atTop(target), "要素が上端から 2 px 以内に来る", topOf(target));
    await t.expectEvents(run, [{ type: "complete" }], "onLink と onMissingAnchor は呼ばれない");
    await pages("top");
  });
});

// ---- T-135 ----

check("T-135", "移動先がないページ内リンク", {}, async (t) => {
  const run = await t.draw({
    source: `${paragraphs("前", 20)}\n\n[不明](#不明)\n\n[x](#viewer)\n\n${paragraphs("後", 30)}\n`,
    settings: { theme: "light" },
  });
  const doc = t.fdoc();
  const pages = watchPages(t);
  t.need(doc.getElementById("viewer") && !doc.querySelector("#markdown #viewer"), "viewer は、iframe の枠だけにある ID である",
    doc.querySelectorAll("#viewer").length);
  doc.getElementById("viewer").scrollTop += topOf(link(doc, "不明")) - 200;
  const before = scrollTop(doc);
  t.need(before > 0, "押す前は、先頭ではない", before);

  for (const [text, href] of [["不明", "#不明"], ["x", "#viewer"]]) {
    await t.case(`[${text}](${href})`, async () => {
      await follow(t, run, link(doc, text), missing(href), "onMissingAnchor が1回呼ばれる");
      t.equal(scrollTop(doc), before, "スクロールの位置が変わらない");
    });
  }
  await t.expectEvents(run, [{ type: "complete" }, missing("#不明"), missing("#viewer")], "onLink と onError は呼ばれない");
  t.equal(scrollTop(doc), before, "静観した後も、スクロールの位置が変わらない");
  await pages("最後");
});

// ---- T-136 ----

const OTHERS = `[サイト](https://example.com)

[文書](other.md)

[文書](日本語.md)

<a href="日本語.md">文書</a>

www.example.com

user@example.com

[http://example.com/a](b.md)

<a href="https://example.com/t" target="_blank">別の窓</a>

[![図](none.png)](c.md)

${fence("mermaid", "flowchart LR", "  A[リンクのある図] --> B[終わり]", '  click A "https://example.com/n"')}

${fence("plantuml", "@startuml", "Alice -> Bob : [[https://example.com/p guide]]", "@enduml")}
`;

check("T-136", "利用アプリへ渡す値", {}, async (t) => {
  const run = await t.draw({ source: OTHERS, settings: { theme: "light", gitHubView: "off" } });
  const doc = t.fdoc();
  const pages = watchPages(t);
  const documents = linksOf(doc, "文書");
  t.need(documents.length === 3, "「文書」のリンクの数", documents.length, 3);

  const rows = [
    ["[サイト](https://example.com)", () => link(doc, "サイト"), "https://example.com"],
    ["[文書](other.md)", () => documents[0], "other.md"],
    ["[文書](日本語.md)", () => documents[1], "日本語.md"],
    ['<a href="日本語.md">文書</a>', () => documents[2], "日本語.md"],
    ["www.example.com", () => link(doc, "www.example.com"), "http://www.example.com"],
    ["user@example.com", () => link(doc, "user@example.com"), "mailto:user@example.com"],
    ["[http://example.com/a](b.md)", () => link(doc, "http://example.com/a"), "b.md"],
    ['target="_blank"', () => link(doc, "別の窓"), "https://example.com/t"],
    ["ない画像に付けたリンクの枠", () => doc.querySelector("#markdown a span.img-broken"), "c.md"],
    ["Mermaid のノード", () => nodeLink(doc, "mermaid"), "https://example.com/n"],
    ["PlantUML の文字", () => nodeLink(doc, "plantuml"), "https://example.com/p"],
  ];
  for (const [name, find, href] of rows) {
    await t.case(name, async () => {
      const element = find();
      t.need(element, "押す要素がある", element);
      await follow(t, run, element, goto(href), "onLink が1回呼ばれる");
      await pages(name);
    });
  }
  // ない画像は17行目にある。
  await t.expectEvents(run, [
    { type: "error", kind: "image", line: 17, code: "image-unreadable" }, { type: "complete" }, ...rows.map(([, , href]) => goto(href)),
  ], "それぞれ1回だけ呼ばれる");
  await pages("最後");
});

check("T-136", "呼ばれないもの", { envs: ["chrome"] }, async (t) => {
  const run = await t.draw({
    source: `<a href="javascript:alert(1)">実行する</a>\n\n${fence("wavedrom", '{ signal: [ { name: "clk", wave: "p....." } ] }')}\n\n[サイト](https://example.com)\n`,
    settings: { theme: "light", gitHubView: "off" },
  });
  const doc = t.fdoc();
  const pages = watchPages(t);
  await t.case("javascript: のリンク", () => pressOn(t, textHolder(doc, "実行する")));
  await t.case("WaveDrom の図", async () => {
    const image = diagram(blocks(doc, "wavedrom")[0]);
    t.need(image, "図が描かれている", image);
    await pressOn(t, image);
  });
  await t.expectEvents(run, [{ type: "complete" }], "onLink は呼ばれない");
  t.equal(await t.cdp("dialogs"), [], "ダイアログは開かない");
  await pages("押した後");
  await follow(t, run, link(doc, "サイト"), goto("https://example.com"), "同じ文書の、ほかのリンクでは呼ばれる（対照）");
});

// ---- T-137 ----

check("T-137", "中ボタンと右ボタン", { envs: ["chrome"] }, async (t) => {
  const run = await t.draw({
    source: `[サイト](https://example.com)

[概要](#概要)

${fence("mermaid", "flowchart LR", "  A[リンクのある図] --> B[終わり]", '  click A "https://example.com/n"')}

${paragraphs("前", 30)}

## 概要

${paragraphs("概要", 30)}
`,
    settings: { theme: "light" },
  });
  const doc = t.fdoc();
  const pages = watchPages(t);
  const targets = [["サイト", link(doc, "サイト")], ["概要", link(doc, "概要")], ["Mermaid のノード", nodeLink(doc, "mermaid")]];

  for (const button of ["middle", "right"]) {
    for (const [name, element] of targets) {
      await t.case(`${button} ${name}`, async () => {
        await pressOn(t, element, { button });
        await pages("押した直後");
        t.equal(scrollTop(doc), 0, "スクロールの位置が変わらない");
      });
    }
  }
  await t.expectEvents(run, [{ type: "complete" }], "onLink は呼ばれない");
  await pages("静観した後");
  t.equal(scrollTop(doc), 0, "静観した後も、スクロールの位置が変わらない");

  const ctrl = { modifiers: 2 };
  await follow(t, run, targets[0][1], goto("https://example.com"), "左ボタンのサイト（対照）");
  await follow(t, run, targets[2][1], goto("https://example.com/n"), "左ボタンの Mermaid のノード（対照）");
  await follow(t, run, targets[0][1], goto("https://example.com"), "Ctrl と左ボタンのサイト", ctrl);
  await follow(t, run, targets[2][1], goto("https://example.com/n"), "Ctrl と左ボタンの Mermaid のノード", ctrl);
  await pressOn(t, targets[1][1]);
  const target = heading(doc, "概要");
  await until(t, () => atTop(target));
  t.ok(atTop(target), "左ボタンの概要では、見出しが上端に来る（対照）", topOf(target));
  await t.expectEvents(run, [
    { type: "complete" }, goto("https://example.com"), goto("https://example.com/n"), goto("https://example.com"), goto("https://example.com/n"),
  ], "左ボタンでは、1回ずつ呼ばれる");
  await pages("左ボタンの後");
});

// ---- T-138 ----

const TAB = { key: "Tab", code: "Tab", keyCode: 9 };
export const ENTER = { key: "Enter", code: "Enter", keyCode: 13, text: "\r" };

// hasRing は、リンクに枠が描かれているかを返す。図の中のリンクでは、リンクの中に置いた四角も枠とみなす。
function hasRing(a) {
  const view = a.ownerDocument.defaultView;
  const style = view.getComputedStyle(a);
  if (style.outlineStyle !== "none" && parseFloat(style.outlineWidth) > 0) return true;
  return [...a.querySelectorAll(":scope > rect")].some((rect) => {
    const s = view.getComputedStyle(rect);
    return s.display !== "none" && s.visibility !== "hidden" && s.stroke !== "none" && parseFloat(s.strokeWidth) > 0;
  });
}

check("T-138", "Tab と Enter", { envs: ["chrome"] }, async (t) => {
  const run = await t.draw({
    source: `はじめの段落です。

[概要](#概要)

[サイト](https://example.com)

${fence("mermaid", "flowchart LR", "  A[リンクのある図] --> B[終わり]", '  click A "https://example.com/n"')}

${paragraphs("前", 30)}

## 概要

${paragraphs("概要", 30)}
`,
    settings: { theme: "light" },
  });
  const doc = t.fdoc();
  const pages = watchPages(t);
  await pressOn(t, textHolder(doc, "はじめの段落です。")); // ここから Tab キーで進む

  const target = heading(doc, "概要");
  const rows = [
    ["ページ内リンク", link(doc, "概要"), null],
    ["外部へのリンク", link(doc, "サイト"), "https://example.com"],
    ["Mermaid の図の中のリンク", nodeLink(doc, "mermaid"), "https://example.com/n"],
  ];
  for (const [name, element, href] of rows) {
    const moved = await t.case(name, async () => {
      t.need(!hasRing(element), "フォーカスがないときは、枠がない", hasRing(element));
      await t.cdp("key", TAB);
      await until(t, () => doc.activeElement === element);
      t.need(doc.activeElement === element, "Tab キーで、このリンクに移る", doc.activeElement && doc.activeElement.outerHTML.slice(0, 200));
      await until(t, () => hasRing(element));
      t.ok(hasRing(element), "フォーカスがあると、枠がある", hasRing(element));
      const count = run.events.length;
      await t.cdp("key", ENTER);
      if (href === null) {
        await until(t, () => atTop(target));
        t.ok(atTop(target), "見出しが上端から 2 px 以内に来る", topOf(target));
      } else {
        await until(t, () => run.events.length > count);
        t.equal(run.events.slice(count).map((e) => e.href), [href], "onLink が1回呼ばれる");
      }
      await pages("Enter キーの後");
    });
    if (!moved) break; // 途中で外れると、次のリンクには進めない
  }
  await t.expectEvents(run, [{ type: "complete" }, goto("https://example.com"), goto("https://example.com/n")], "通知の全体");
  await pages("最後");
});

// ---- T-139 ----

const GROWING = `[見出し](#移動先)

${[1, 2, 3].map((n) => fence("mermaid", "flowchart TD", ...Array.from({ length: 6 }, (_, i) => `  N${i}[図${n}の${i}] --> N${i + 1}[図${n}の${i + 1}]`))).join("\n\n")}

## 移動先

[先頭へ](#)

${paragraphs("後", 40)}
`;

// drawHeld は、Mermaid の部品を保留して描画し、見出しへのリンクを押す。
// finish は、保留を解いて完了まで待ち、見出しの前の高さが変わったこと（確かめる条件が成り立ったこと）を確かめる。
async function drawHeld(t) {
  const release = await t.hold("/lib/mermaid/");
  const run = t.show(await t.render({ source: GROWING, settings: { theme: "light", mermaidStyle: "default" } }));
  await run.shown;
  await t.wait(async () => (await t.libRequests()).some((r) => r.held), "Mermaid の部品の要求が保留される");
  const doc = t.fdoc();
  const target = heading(doc, "移動先");
  const place = () => topOf(target) - topOf(doc.getElementById("markdown"));
  const before = place();
  t.need(diagrams(doc, "mermaid").length === 0, "図はまだ描かれていない", diagrams(doc, "mermaid").length, 0);
  await pressOn(t, link(doc, "見出し"));
  await until(t, () => atTop(target));
  t.need(atTop(target), "描く前に、見出しが上端に来る", topOf(target));
  const finish = async () => {
    await release();
    await run.complete();
    t.equal(diagrams(doc, "mermaid").length, 3, "描かれた図の数");
    t.need(Math.abs(place() - before) > 50, "図が描かれて、見出しの前の高さが変わる", [before, place()]);
    await t.expectEvents(run, [{ type: "complete" }]); // 1秒待つ間に、遅れて動くことがないかも見る
  };
  return { doc, target, finish };
}

check("T-139", "見出しへ移る", { envs: ["chrome"] }, async (t) => {
  const { target, finish } = await drawHeld(t);
  await finish();
  t.ok(atTop(target), "描き終わった後も、見出しが上端から 2 px 以内にある", topOf(target));
});

check("T-139", "先頭へ移る", { envs: ["chrome"] }, async (t) => {
  const { doc, finish } = await drawHeld(t);
  await pressOn(t, link(doc, "先頭へ"));
  await until(t, () => scrollTop(doc) === 0);
  t.need(scrollTop(doc) === 0, "描く前に、先頭に移る", scrollTop(doc), 0);
  await finish();
  t.equal(scrollTop(doc), 0, "描き終わった後も、スクロールの位置が 0 のままである");
});

check("T-139", "利用者がスクロールする", { envs: ["chrome"] }, async (t) => {
  const { doc, target, finish } = await drawHeld(t);
  const start = scrollTop(doc);
  await t.cdp("wheel", { x: 400, y: 300, deltaY: 300 });
  // ホイールの動きが止まるまで待つ（300 ミリ秒の間、位置が変わらない）。
  let [last, since] = [scrollTop(doc), performance.now()];
  await t.wait(() => {
    if (scrollTop(doc) !== last) [last, since] = [scrollTop(doc), performance.now()];
    return last > start + 100 && performance.now() - since > 300;
  }, "ホイールでスクロールし、止まる", 5000);
  const [scrolled, offset] = [scrollTop(doc), topOf(target)];
  await finish();
  t.ok(topOf(target) < -50 || topOf(target) > 50, "見出しの位置に引き戻されない", topOf(target));
  // 図の高さの分だけブラウザが位置を直すことがあるため、見えている内容か、スクロールの位置のどちらかが同じであればよい。
  t.ok(Math.abs(topOf(target) - offset) <= 2 || Math.abs(scrollTop(doc) - scrolled) <= 2, "利用者がスクロールした位置に残る",
    { scrollTop: [scrolled, scrollTop(doc)], heading: [offset, topOf(target)] });
});
