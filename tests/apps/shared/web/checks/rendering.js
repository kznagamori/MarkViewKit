// rendering.js — 表示設定と本文の表示の確認（T-102〜T-104、T-107〜T-112。docs/specs/testing/system-rendering.md）。
import { check } from "./registry.js";
import { equal } from "/equal.js";
import {
  background, blocks, color, diagram, diagramColors, diagrams, errorText, frontMatter, heading, scrollTop, source, topOf, visible,
} from "/dom.js";

const LIGHT = "#ffffff"; // U-02
const DARK = "#0d1117"; // U-02
const ERROR_LIGHT = "#d1242f"; // U-02
const KINDS = ["mermaid", "plantuml", "wavedrom"];
const DIAGRAMS_MD = { mermaid: 3, plantuml: 2, wavedrom: 1 }; // diagrams.md の図の数

// 3種類の図の見た目。
const styles = (style) => ({ mermaidStyle: style, plantumlStyle: style, wavedromStyle: style });

// ---- images.js と共有する補助 ----

// finish は、それぞれの描画の通知に余分がないことを、1秒待ってから確かめる。完了は最後に1回だけ届く。
// rows は [名前, Run, 期待するエラーの一覧]。エラーは "種類:コード" か、lines: true なら "種類:コード:行" と書く（順序は問わない）。
export async function finish(t, rows, { lines = false } = {}) {
  await t.sleep(1000);
  t.need(rows.length > 0, "通知を調べる描画の数", rows.length);
  for (const [name, run, errors] of rows) {
    const got = run.errors().map((e) => [e.kind, e.code, ...(lines ? [e.line] : [])].join(":")).sort();
    t.equal(got, [...errors].sort(), `${name}: エラーの通知`);
    t.equal(run.events.filter((e) => e.type !== "error").map((e) => e.type), ["complete"], `${name}: エラーのほかの通知`);
    t.equal(run.events.at(-1)?.type, "complete", `${name}: 最後の通知`);
    t.equal([...new Set(run.events.map((e) => e.id))], [run.result.id], `${name}: 通知の id`);
  }
}

// paragraphShown は、文字が一致する段落が見えているかを返す。
export const paragraphShown = (doc, text) =>
  [...doc.querySelectorAll("#markdown p")].some((p) => visible(p) && p.textContent.trim() === text);

// ---- このファイルだけの補助 ----

const counts = (doc) => Object.fromEntries(KINDS.map((k) => [k, diagrams(doc, k).length]));
const colors = (doc) => Object.fromEntries(KINDS.map((k) => [k, diagramColors(doc, k)]));
const lastParagraph = (doc) => [...doc.querySelectorAll("#markdown > p")].at(-1);

// snapshot は、T-104 で比べる表示を集める。
function snapshot(doc) {
  return {
    background: background(doc),
    text: color(lastParagraph(doc)),
    frontMatter: frontMatter(doc),
    counts: counts(doc),
    ...colors(doc),
    words: doc.getElementById("markdown").innerText,
    sizes: KINDS.flatMap((k) => diagrams(doc, k)).map((e) => {
      const box = e.getBoundingClientRect();
      return [Math.round(box.width), Math.round(box.height)];
    }),
  };
}

// different は、2つの値が違うことを確かめる。
const different = (t, actual, other, label) => t.ok(!equal(actual, other), label, actual, "比べる値と違う");

// sourceShown は、Front Matter の原文が、コードブロックとして見えていることを確かめる。
function sourceShown(t, doc) {
  t.equal(frontMatter(doc), { table: false, source: true }, "Front Matter は原文だけが見える");
  const pre = doc.querySelector("#markdown .front-matter-source pre");
  const text = pre ? pre.textContent : "";
  for (const line of ["title: 図の見本", "author: 山田", "tags:", "  - 図", "  - 見本"]) {
    t.ok(text.split("\n").includes(line), `Front Matter の原文の行: ${line}`, text);
  }
}

// fences は、本文のコードブロックのうち、lang のものの中身を順に返す。
function fences(text, lang) {
  const found = [...text.matchAll(/^```(\w+)\n([\s\S]*?)\n```$/gm)].filter((m) => m[1] === lang).map((m) => m[2]);
  if (!found.length) throw new Error(`コードブロックがない: ${lang}`);
  return found;
}

// pointOf は、iframe の中の要素の中央の、画面の中の位置を返す。
function pointOf(t, element) {
  const frame = t.frame().getBoundingClientRect();
  const box = element.getBoundingClientRect();
  return { x: frame.left + box.left + box.width / 2, y: frame.top + box.top + box.height / 2 };
}

// ---- T-102 ----

check("T-102", "渡した設定の反映", {}, async (t) => {
  const text = await t.doc("diagrams.md");
  const rows = [];
  const draw = async (name, settings) => {
    const run = await t.draw({ source: text, settings });
    rows.push([name, run, []]);
    return t.fdoc();
  };
  const explicit = { gitHubView: "off", ...styles("default"), mermaidColor: "none", plantumlColor: "none", frontMatter: "hidden" };

  // 比べる元。値を明示した場合の図の色。
  const darkDefault = colors(await draw("Dark、Default を明示", { theme: "dark", ...explicit }));
  const lightDefault = colors(await draw("Light、Default を明示", { theme: "light", ...explicit }));
  const lightMono = colors(await draw("Light、Mono だけ", { theme: "light", mermaidStyle: "mono" }));

  await t.case("テーマ Dark", async () => {
    const doc = await draw("テーマ Dark", { theme: "dark" });
    t.equal(background(doc), DARK, "背景");
    t.equal(frontMatter(doc), { table: false, source: false }, "Front Matter は見えない");
    t.equal(counts(doc), DIAGRAMS_MD, "図の数");
    t.equal(colors(doc), darkDefault, "図の色は、Default と色の指定なしを明示した場合と同じ");
  });

  await t.case("テーマ Light、Front Matter 表", async () => {
    const doc = await draw("Front Matter 表", { theme: "light", frontMatter: "table" });
    t.equal(background(doc), LIGHT, "背景");
    t.equal(frontMatter(doc), { table: true, source: false }, "Front Matter は表だけが見える");
    const table = doc.querySelector("#markdown .front-matter-table");
    t.need(table, "Front Matter の表", null);
    const words = [...table.querySelectorAll("th, td")].map((c) => c.textContent.trim());
    for (const word of ["title", "図の見本", "author", "山田", "tags"]) t.ok(words.includes(word), `表の中の文字: ${word}`, words);
    const title = heading(doc, "図の見本");
    t.ok(table.compareDocumentPosition(title) & Node.DOCUMENT_POSITION_FOLLOWING, "表は、本文の最初の見出しより前にある", "後にある");
    t.ok(table.getBoundingClientRect().bottom <= title.getBoundingClientRect().top, "表は、最初の見出しより上に見える",
      [table.getBoundingClientRect().bottom, title.getBoundingClientRect().top]);
  });

  await t.case("テーマ Light、Front Matter 原文", async () => {
    sourceShown(t, await draw("Front Matter 原文", { theme: "light", frontMatter: "source" }));
  });

  await t.case("Mermaid の見た目 Mono、WaveDrom の見た目 classic（不正な値）", async () => {
    const got = colors(await draw("不正な値", { theme: "light", mermaidStyle: "mono", wavedromStyle: "classic" }));
    t.equal(got.mermaid, lightMono.mermaid, "Mermaid の色は、Mono だけを指定した場合と同じ");
    different(t, got.mermaid, lightDefault.mermaid, "Mermaid の色は、Default の場合と違う");
    t.equal(got.wavedrom, lightDefault.wavedrom, "WaveDrom の色は、Default の場合と同じ");
  });

  await t.case("見た目 Default、色 Indigo", async () => {
    const got = colors(await draw("色 Indigo", {
      theme: "light", mermaidStyle: "default", plantumlStyle: "default", mermaidColor: "indigo", plantumlColor: "indigo",
    }));
    different(t, got.mermaid, lightDefault.mermaid, "Mermaid の色は、色の指定なしの場合と違う");
    different(t, got.plantuml, lightDefault.plantuml, "PlantUML の色は、色の指定なしの場合と違う");
  });

  await t.case("Mermaid の見た目 Mono、色 Indigo", async () => {
    const got = colors(await draw("Mono と Indigo", { theme: "light", mermaidStyle: "mono", mermaidColor: "indigo" }));
    t.equal(got.mermaid, lightMono.mermaid, "Mermaid の色は、Mono で色の指定なしの場合と同じ");
  });

  await finish(t, rows);
});

// ---- T-103 ----

check("T-103", "OS の設定に従う", { envs: ["app"] }, async (t) => {
  const text = await t.doc("diagrams.md");
  const theme = await t.call("os.theme"); // 生成ライブラリとは別の方法で読んだ値
  t.need(["light", "dark"].includes(theme), "OS のテーマ", theme, "light か dark");
  const expected = theme === "dark" ? DARK : LIGHT;
  const rows = [];

  await t.case("すべて省略", async () => {
    rows.push(["すべて省略", await t.draw({ source: text }), []]);
    t.equal(background(t.fdoc()), expected, `背景は、OS のテーマ（${theme}）の色`);
    t.equal(frontMatter(t.fdoc()), { table: false, source: false }, "Front Matter は見えない");
  });

  await t.case("テーマ blue、GitHub view オフ、Front Matter 原文", async () => {
    rows.push(["テーマ blue", await t.draw({ source: text, settings: { theme: "blue", gitHubView: "off", frontMatter: "source" } }), []]);
    t.equal(background(t.fdoc()), expected, `背景は、OS のテーマ（${theme}）の色`);
    sourceShown(t, t.fdoc());
    t.equal(counts(t.fdoc()), DIAGRAMS_MD, "図の数");
    const got = colors(t.fdoc());
    // 比べる元。テーマと Default を明示した場合。
    rows.push(["明示", await t.draw({
      source: text, settings: { theme, gitHubView: "off", ...styles("default"), mermaidColor: "none", plantumlColor: "none" },
    }), []]);
    t.equal(got, colors(t.fdoc()), "図の色は、Default を明示した場合と同じ");
  });

  await finish(t, rows);
});

// ---- T-104 ----

check("T-104", "1項目だけの変更", {}, async (t) => {
  const text = await t.doc("diagrams.md");
  const base = { theme: "dark", gitHubView: "off", ...styles("mono"), frontMatter: "source" };
  const rows = [];
  const draw = async (name, change = {}) => {
    rows.push([name, await t.draw({ source: text, settings: { ...base, ...change } }), []]);
    return snapshot(t.fdoc());
  };

  const first = await draw("最初");
  t.equal(first.background, DARK, "最初の背景");
  t.equal(first.counts, DIAGRAMS_MD, "最初の図の数");
  t.equal(first.frontMatter, { table: false, source: true }, "最初の Front Matter は原文");

  // [変える項目, 設定, 変わるもの, 変わらないもの]
  const table = [
    ["テーマを Light", { theme: "light" }, ["background", "text", ...KINDS], ["frontMatter", "counts"]],
    ["Mermaid の見た目を Classic", { mermaidStyle: "classic" }, ["mermaid"], ["background", "plantuml", "wavedrom", "frontMatter"]],
    ["PlantUML の見た目を Classic", { plantumlStyle: "classic" }, ["plantuml"], ["background", "mermaid", "wavedrom", "frontMatter"]],
    ["WaveDrom の見た目を Default", { wavedromStyle: "default" }, ["wavedrom"], ["background", "mermaid", "plantuml", "frontMatter"]],
    ["Front Matter を表", { frontMatter: "table" }, ["frontMatter"], ["background", ...KINDS]],
  ];
  for (const [name, change, changed, kept] of table) {
    await t.case(name, async () => {
      const got = await draw(name, change);
      for (const key of changed) different(t, got[key], first[key], `変わる: ${key}`);
      for (const key of kept) t.equal(got[key], first[key], `変わらない: ${key}`);
      if (change.theme) t.equal(got.background, LIGHT, "Light の背景");
      if (change.frontMatter) t.equal(got.frontMatter, { table: true, source: false }, "Front Matter は表");
      t.equal(await draw(`${name}（戻した後）`), first, "元に戻すと、最初の表示と一致する");
    });
  }
  await finish(t, rows);
});

// ---- T-107 ----

// T-106 で隠す一覧（操作部品）。
const OPERATIONS = ".copy-btn, .media-actions, .media-btn, .sort-btn, .table-actions, .hscroll";
const WITH_OPERATIONS = ["gfm.md", "diagrams.md", "images.md"];

const buttons = (doc) => doc.querySelectorAll("#markdown button").length;
const operations = (doc) => [...doc.querySelectorAll("#markdown *")].filter((e) => e.matches(OPERATIONS)).map((e) => e.getAttribute("class"));
const checkboxes = (doc) => [...doc.querySelectorAll('#markdown input[type="checkbox"]')];

// unfolded は、折りたたみの中身が見えているかを返す。閉じた折りたたみの中身にも大きさがある WebView があるため、
// 使えれば checkVisibility で調べる。
const unfolded = (element) => (element.checkVisibility ? element.checkVisibility() : visible(element));

function details(t, doc) {
  const box = doc.querySelector("#markdown details");
  t.need(box, "折りたたみ", null);
  const content = [...box.querySelectorAll("p")].find((p) => p.textContent.trim() === "折りたたみの中身です。");
  t.need(content, "折りたたみの中身の段落", box.innerHTML);
  return { summary: box.querySelector("summary"), content };
}

check("T-107", "操作部品がない", {}, async (t) => {
  const rows = [];
  for (const name of WITH_OPERATIONS) {
    const text = await t.doc(name);
    for (const gitHubView of ["off", "on"]) {
      await t.case(`${name}、GitHub view ${gitHubView}`, async () => {
        const run = await t.draw({ source: text, settings: { theme: "light", gitHubView } });
        // images.md は許可なしなので、外の画像2つ、外部の画像2つ、ない画像1つを通知する。
        rows.push([`${name} ${gitHubView}`, run, name !== "images.md" ? [] : [
          "image:outside-not-allowed", "image:outside-not-allowed", "image:external-not-allowed", "image:external-not-allowed", "image:image-unreadable",
        ]]);
        const doc = t.fdoc();
        t.equal(buttons(doc), 0, "button の数");
        t.equal(operations(doc), [], "操作部品の要素");
        const headings = [...doc.querySelectorAll("#markdown :is(h1, h2, h3, h4, h5, h6)")];
        t.need(headings.length > 0, "見出しの数", headings.length);
        t.equal(headings.map((h) => h.querySelectorAll(".heading-anchor").length), headings.map(() => 1), "見出しごとのリンクのアイコンの数");

        if (name !== "gfm.md") return;
        const { summary, content } = details(t, doc);
        t.equal(unfolded(content), false, "折りたたみは、初めは閉じている");
        summary.click();
        t.equal(unfolded(content), true, "押すと中身が見える");
        summary.click();
        t.equal(unfolded(content), false, "もう一度押すと隠れる");
        t.equal(checkboxes(doc).map((c) => c.checked), [true, false], "タスクリストの初めの状態");
        for (const box of checkboxes(doc)) box.click();
        t.equal(checkboxes(doc).map((c) => c.checked), [true, false], "押しても状態が変わらない");
      });
    }
  }
  await finish(t, rows);
});

check("T-107", "本物のマウスとキー", { envs: ["chrome"] }, async (t) => {
  await t.draw({ source: await t.doc("gfm.md"), settings: { theme: "light", gitHubView: "off" } });
  const doc = t.fdoc();
  const title = heading(doc, "GFM の見本");
  const anchor = title.querySelector(".heading-anchor");
  t.need(anchor, "見出しのリンクのアイコン", null);
  const opacity = () => doc.defaultView.getComputedStyle(anchor).opacity;
  const away = { x: 1000, y: 300 }; // 表示領域の外

  await t.case("見出しにマウスを重ねる", async () => {
    await t.cdp("move", away);
    await t.wait(() => opacity() === "0", "重ねる前は見えない", 3000);
    await t.cdp("move", pointOf(t, title));
    await t.wait(() => opacity() === "1" && visible(anchor), "重ねると見える", 3000);
    await t.cdp("move", away);
    await t.wait(() => opacity() === "0", "離すと見えなくなる", 3000);
  });

  await t.case("Tab キーでフォーカスを移す", async () => {
    t.frame().contentWindow.focus();
    doc.getElementById("viewer").focus();
    t.equal(opacity(), "0", "移す前は見えない");
    await t.cdp("key", { key: "Tab", code: "Tab", keyCode: 9 });
    t.need(doc.activeElement === anchor, "フォーカスのある要素", doc.activeElement?.outerHTML.slice(0, 200), "最初の見出しのアイコン");
    await t.wait(() => opacity() === "1" && visible(anchor), "フォーカスを移すと見える", 3000);
  });

  await t.case("折りたたみとチェックボックスを押す", async () => {
    const { summary, content } = details(t, doc);
    summary.scrollIntoView({ block: "center" });
    await t.cdp("click", pointOf(t, summary));
    await t.wait(() => unfolded(content), "押すと中身が見える", 3000);
    await t.cdp("click", pointOf(t, summary));
    await t.wait(() => !unfolded(content), "もう一度押すと隠れる", 3000);

    const boxes = checkboxes(doc);
    t.equal(boxes.map((c) => c.checked), [true, false], "タスクリストの初めの状態");
    for (const box of boxes) {
      box.scrollIntoView({ block: "center" });
      await t.cdp("click", pointOf(t, box));
    }
    t.equal(boxes.map((c) => c.checked), [true, false], "押しても状態が変わらない");
  });
});

// 対照: 同じ調べ方で、比較用の同期元の画面にはボタンが見つかる。
check("T-107", "対照（同期元の画面）", { envs: ["chrome"] }, async (t) => {
  t.need(t.info.upstream, "比較用の同期元の画面", t.info.upstream, true);
  const { openUpstream } = await import("./compare.js");
  for (const name of WITH_OPERATIONS) {
    await t.case(name, async () => {
      const upstream = await openUpstream(t, { source: await t.doc(name), settings: { theme: "light", gitHubView: "off" }, baseDir: t.info.base });
      try {
        t.ok(buttons(upstream.doc) > 0, "button が見つかる", buttons(upstream.doc), "1 以上");
        t.ok(operations(upstream.doc).length > 0, "操作部品の要素が見つかる", operations(upstream.doc), "1 つ以上");
      } finally {
        await upstream.close();
      }
    });
  }
});

// ---- T-108 ----

const ERROR_LINES = ["mermaid:render-failed:5", "plantuml:render-failed:14", "wavedrom:render-failed:25", "math:render-failed:33", "plantuml:render-failed:41"];

check("T-108", "エラーの場所とほかの部分", {}, async (t) => {
  const run = await t.draw({ source: await t.doc("errors.md"), settings: { theme: "light", gitHubView: "off" } });
  const doc = t.fdoc();

  const sources = {
    mermaid: "flowchart TD\n  A[開始 --> B",
    wavedrom: '{ signal: [ { name: "clk", wave: "p..."',
  };
  for (const [kind, code] of Object.entries(sources)) {
    await t.case(`${kind} の構文エラー`, async () => {
      const list = blocks(doc, kind);
      t.need(list.length === 1, "ブロックの数", list.length, 1);
      const message = errorText(list[0], kind);
      t.need(message !== null && message.trim() !== "", "エラーの文", message, "空ではない文");
      t.equal(color(list[0].querySelector(`.${kind}-error`)), ERROR_LIGHT, "エラーの文の色");
      if (kind === "mermaid") t.ok(!message.trim().includes("\n"), "エラーの文は1行", message);
      t.equal(source(list[0]), code, "元のコード");
      t.equal(diagram(list[0]), null, "図はない");
    });
  }

  await t.case("PlantUML の構文エラー", async () => {
    const list = blocks(doc, "plantuml");
    t.need(list.length === 2, "PlantUML のブロックの数", list.length, 2);
    const svg = list[0].querySelector("svg");
    t.need(svg && visible(svg), "エラー図の svg", list[0].innerHTML.slice(0, 500));
    const words = svg.textContent.replaceAll("\u00a0", " ");
    t.ok(words.includes("Syntax Error"), "エラー図の文字", words, "Syntax Error を含む");
    t.equal(source(list[0]), null, "元のコードは加えない");
    t.equal(errorText(list[0], "plantuml"), null, "エラーの文は加えない");
  });

  await t.case("!include のある PlantUML", async () => {
    const block = blocks(doc, "plantuml")[1];
    t.equal(errorText(block, "plantuml"), "Include directives are not supported.", "エラーの文");
    t.equal(color(block.querySelector(".plantuml-error")), ERROR_LIGHT, "エラーの文の色");
    t.equal(source(block), "@startuml\n!include common.puml\nAlice -> Bob\n@enduml", "元のコード");
  });

  await t.case("数式の構文エラー", async () => {
    const maths = [...doc.querySelectorAll("#markdown .math-block")];
    t.need(maths.length === 1, "数式の数", maths.length, 1);
    const red = [maths[0], ...maths[0].querySelectorAll("*")]
      .filter((e) => visible(e) && color(e) === ERROR_LIGHT && e.textContent.trim()).map((e) => e.textContent.trim());
    t.ok(red.some((s) => s.includes("\\frac{1}{2") || s === "\\frac"), "赤い文字", red, "元の式か、読めない命令");
  });

  await t.case("前後の段落", async () => {
    for (const name of ["Mermaid", "PlantUML", "WaveDrom", "数式", "取り込み"]) {
      for (const side of ["前", "後"]) t.ok(paragraphShown(doc, `${name} の${side}の段落です。`) || paragraphShown(doc, `${name}の${side}の段落です。`), `${name}の${side}の段落`, "見えない");
    }
  });

  await finish(t, [["errors.md", run, ERROR_LINES]], { lines: true });
});

check("T-108", "最後の正しい図", { envs: ["chrome"] }, async (t) => {
  const text = `${(await t.doc("errors.md")).trimEnd()}\n\n\`\`\`mermaid\nflowchart TD\n  P[正しい図] --> Q[終わり]\n\`\`\`\n`;
  const run = await t.draw({ source: text, settings: { theme: "light", gitHubView: "off" } });
  const list = blocks(t.fdoc(), "mermaid");
  t.need(list.length === 2, "Mermaid のブロックの数", list.length, 2);
  t.equal(diagram(list[0]), null, "構文エラーの図は描かれない");
  const svg = diagram(list[1]);
  t.need(svg, "最後の図", list[1].innerHTML.slice(0, 500));
  t.ok(svg.textContent.includes("正しい図") && svg.textContent.includes("終わり"), "最後の図の文字", svg.textContent);
  await finish(t, [["errors.md と正しい図", run, ERROR_LINES]], { lines: true });
});

// ---- T-109 ----

check("T-109", "2つのウィンドウ", { envs: ["chrome"] }, async (t) => {
  const win = window.open("/?blank=1");
  t.need(win, "2つ目のウィンドウ", win);
  try {
    const b = await t.wait(() => win.mvkPage, "2つ目のウィンドウの準備");
    const requestA = {
      source: "# 文書 A\n\n```plantuml\n@startuml\nAlice -> Bob: こんにちは\nこれは正しくない行です\n@enduml\n```\n\nA の段落です。\n",
      settings: { theme: "light", gitHubView: "off" },
    };
    const requestB = {
      source: "# 文書 B\n\n```mermaid\nflowchart TD\n  A[開始 --> B\n```\n\nB の段落です。\n",
      settings: { theme: "dark", gitHubView: "off" },
    };
    const [resultA, resultB] = await Promise.all([t.render(requestA), b.render(requestB)]);
    t.ok(resultA.id !== resultB.id, "依頼ごとに識別子が違う", [resultA.id, resultB.id]);
    const runA = t.show(resultA);
    const runB = b.show(resultB);
    await Promise.all([runA.complete(), runB.complete()]);
    await t.sleep(1000);

    await t.case("同時に描画した後", async () => {
      const a = t.fdoc();
      const other = t.fdoc(b.area);
      t.equal(background(a), LIGHT, "A の背景");
      t.equal(background(other), DARK, "B の背景");
      heading(a, "文書 A");
      heading(other, "文書 B");
      t.equal([paragraphShown(a, "A の段落です。"), paragraphShown(a, "B の段落です。")], [true, false], "A の段落");
      t.equal([paragraphShown(other, "A の段落です。"), paragraphShown(other, "B の段落です。")], [false, true], "B の段落");
      await t.expectEvents(runA, [{ type: "error", kind: "plantuml", line: 3, code: "render-failed" }, { type: "complete" }], "A の通知", { quiet: false });
      await t.expectEvents(runB, [{ type: "error", kind: "mermaid", line: 3, code: "render-failed" }, { type: "complete" }], "B の通知", { quiet: false });
    });

    await t.case("A を描画し直した後", async () => {
      const markdown = t.fdoc(b.area).getElementById("markdown");
      const before = markdown.innerHTML;
      const again = await t.draw({ source: "# 文書 A の2回目\n\n別の段落です。\n", settings: { theme: "light", gitHubView: "off" } });
      await t.sleep(1000);
      heading(t.fdoc(), "文書 A の2回目");
      await t.expectEvents(again, [{ type: "complete" }], "A の新しい通知", { quiet: false });
      t.equal(runA.events.length, 2, "A の前の依頼の通知の数");
      t.ok(t.fdoc(b.area).getElementById("markdown") === markdown, "B の本文の要素は同じ", "入れ替わった");
      t.equal(markdown.innerHTML, before, "B の本文は変わらない");
      t.equal(background(t.fdoc(b.area)), DARK, "B の背景は変わらない");
      t.equal(runB.events.length, 2, "B の通知の数");
    });
  } finally {
    win.close();
  }
});

// ---- T-110 ----

const TARGET = "見出し 20";

// longText は、表示領域（高さ 600 px）の5倍以上になる本文を作る。
const longText = (head = "") => head + Array.from({ length: 40 }, (_, i) =>
  `## 見出し ${i + 1}\n\n${`${i + 1} 番目の段落の文章です。`.repeat(8)}\n\n${i + 1} 番目の2つ目の段落です。\n`).join("\n");

// scrollToTarget は、途中の見出しが上端に来るまでスクロールする。
function scrollToTarget(t) {
  const doc = t.fdoc();
  const viewer = doc.getElementById("viewer");
  t.need(viewer.scrollHeight >= viewer.clientHeight * 5, "本文の高さ", [viewer.scrollHeight, viewer.clientHeight], "表示領域の5倍以上");
  viewer.scrollTop += topOf(heading(doc, TARGET));
  t.need(Math.abs(topOf(heading(doc, TARGET))) <= 2 && scrollTop(doc) > 600, "見出しを上端に置いた", [topOf(heading(doc, TARGET)), scrollTop(doc)]);
}

// kept は、同じ見出しが上端から 2 px 以内にあることを確かめる。
function kept(t, area = t.area) {
  const top = topOf(heading(t.fdoc(area), TARGET));
  t.ok(Math.abs(top) <= 2, "同じ見出しの、上端からの位置", top, "2 px 以内");
}

check("T-110", "スクロールの位置", {}, async (t) => {
  const text = longText();
  const light = { source: text, settings: { theme: "light", gitHubView: "off" } };
  const rows = [["最初", await t.draw(light), []]];

  await t.case("keepScroll なし", async () => {
    scrollToTarget(t);
    rows.push(["keepScroll なし", await t.draw(light), []]);
    t.equal(scrollTop(t.fdoc()), 0, "スクロールの位置");
  });
  await t.case("keepScroll: true", async () => {
    scrollToTarget(t);
    rows.push(["keepScroll: true", await t.draw(light, { keepScroll: true }), []]);
    kept(t);
  });
  await t.case("テーマだけを変える", async () => {
    scrollToTarget(t);
    rows.push(["テーマ", await t.draw({ ...light, settings: { ...light.settings, theme: "dark" } }, { keepScroll: true }), []]);
    t.equal(background(t.fdoc()), DARK, "背景");
    kept(t);
  });
  await finish(t, rows);
});

check("T-110", "図の高さ、iframe の入れ替え、別の表示領域", { envs: ["chrome"] }, async (t) => {
  const settings = { theme: "light", gitHubView: "off" };
  const rows = [];

  await t.case("見出しより前に Mermaid の図がある", async () => {
    // 縦に長い図にして、元のコードとの高さの違いを大きくする。
    const nodes = Array.from({ length: 12 }, (_, i) => `  N${i}[節 ${i}] --> N${i + 1}[節 ${i + 1}]`).join("\n");
    const request = { source: longText(`\`\`\`mermaid\nflowchart TD\n${nodes}\n\`\`\`\n\n`), settings };
    rows.push(["図の最初", await t.draw(request), []]);
    const [svg] = diagrams(t.fdoc(), "mermaid");
    t.need(svg && svg.getBoundingClientRect().height > 600, "図の高さ", svg?.getBoundingClientRect().height, "元のコードよりずっと高い（600 px を超える）");
    scrollToTarget(t);
    rows.push(["図", await t.draw(request, { keepScroll: true }), []]);
    t.equal(diagrams(t.fdoc(), "mermaid").length, 1, "図の数");
    kept(t);
  });

  const request = { source: longText(), settings };
  await t.case("外部の画像の許可だけを変える", async () => {
    rows.push(["許可の最初", await t.draw(request), []]);
    scrollToTarget(t);
    const before = t.frame();
    rows.push(["許可", await t.draw({ ...request, allowExternalImages: true }, { keepScroll: true }), []]);
    t.ok(t.frame() !== before, "iframe が入れ替わった", "同じ iframe");
    kept(t);
  });

  await t.case("別の表示領域に描画する", async () => {
    rows.push(["表示領域の最初", await t.draw(request), []]);
    scrollToTarget(t);
    const area = t.newArea();
    rows.push(["別の表示領域", await t.draw(request, { area, keepScroll: true }), []]);
    t.equal(t.area.querySelectorAll("iframe").length, 0, "前の表示領域の iframe の数");
    kept(t, area);
  });
  await finish(t, rows);
});

// ---- T-111 ----

check("T-111", "GitHub view の切り替え", {}, async (t) => {
  const text = await t.doc("diagrams.md");
  const rows = [];
  const draw = async (name, gitHubView) => {
    rows.push([name, await t.draw({ source: text, settings: { theme: "light", gitHubView, ...styles("mono"), frontMatter: "source" } }), []]);
    return t.fdoc();
  };
  let first;
  await t.case("最初のオフ", async () => {
    const doc = await draw("最初のオフ", "off");
    t.equal(counts(doc), DIAGRAMS_MD, "図の数");
    first = colors(doc);
    sourceShown(t, doc);
  });
  t.need(first, "最初の図の色", first);

  await t.case("オン", async () => {
    const doc = await draw("オン", "on");
    t.equal(diagrams(doc, "mermaid").length, DIAGRAMS_MD.mermaid, "Mermaid の図の数");
    different(t, diagramColors(doc, "mermaid"), first.mermaid, "Mermaid の色は、最初と違う");
    for (const kind of ["plantuml", "wavedrom"]) {
      const list = blocks(doc, kind);
      t.equal(list.map((b) => b.querySelectorAll("svg, img").length), list.map(() => 0), `${kind} の svg と画像の数`);
      t.equal(list.map(source), fences(text, kind), `${kind} の元のコード`);
    }
    t.equal(frontMatter(doc), { table: true, source: false }, "Front Matter は表だけが見える");
  });

  await t.case("最後のオフ", async () => {
    const doc = await draw("最後のオフ", "off");
    t.equal(counts(doc), DIAGRAMS_MD, "図の数");
    t.equal(colors(doc), first, "図の色は、最初と一致する");
    sourceShown(t, doc);
  });
  await finish(t, rows);
});

// ---- T-112 ----

// settled は、show の戻り値を待ち、{ value } か { rejected } を返す。
async function settled(t, run) {
  let result = null;
  run.shown.then((value) => { result = { value }; }, (e) => { result = { rejected: String(e) }; });
  return t.wait(() => result, "show の戻り値");
}

// rejects は、show が失敗（reject）することを確かめる。
async function rejects(t, run, label) {
  const result = await settled(t, run);
  t.ok("rejected" in result, label, result, "失敗（reject）する");
}

const SHORT = { source: "# 短い文書\n\n段落です。\n", settings: { theme: "light" } };

// 検証用の画面のファイル（利用アプリの役割）。これと data: のほかは、生成ライブラリが読み込んだものとする。
const PAGE_FILE = /^\/$|^\/(main|runner|registry|dom|equal|platform|app)\.js$|^\/app\.css$|^\/checks\/\w+\.js$|^\/__test\/call$/;

check("T-112", "show だけで描画する", {}, async (t) => {
  const result = await t.render({ source: await t.doc("all.md"), settings: { theme: "dark" } });
  const run = t.show(result);
  t.equal(await settled(t, run), { value: true }, "show の戻り値");
  await run.complete();

  const doc = t.fdoc();
  t.equal(background(doc), DARK, "背景");
  t.ok(visible(heading(doc, "すべての記法")), "見出し", "見えない");
  t.equal(counts(doc), { mermaid: 1, plantuml: 1, wavedrom: 1 }, "図の数");
  const maths = [...doc.querySelectorAll("#markdown :is(.math-inline, .math-block)")];
  t.equal(maths.map((m) => [m.classList.contains("math-block"), m.querySelectorAll(".katex").length > 0]), [[false, true], [true, true]], "数式の .katex");
  const fonts = [...doc.fonts].map((f) => [f.family.replace(/["']/g, ""), f.status]);
  t.ok(fonts.some(([family, status]) => family === "KaTeX_Main" && status === "loaded"), "KaTeX_Main の読み込み", fonts);
  await finish(t, [["all.md", run, []]]);
});

check("T-112", "読み込んだもの", { envs: ["chrome"] }, async (t) => {
  await t.draw({ source: await t.doc("all.md"), settings: { theme: "light" } });
  await t.sleep(1000);
  const outside = (list) => list.filter((n) => !n.url.startsWith("data:")
    && !(new URL(n.url).origin === location.origin && PAGE_FILE.test(new URL(n.url).pathname)));
  const loaded = outside(await t.cdp("network"));
  const paths = loaded.map((n) => new URL(n.url).pathname);
  for (const part of ["markview.js", "frame.html", "/lib/mermaid/", "/lib/plantuml/", "/lib/wavedrom/", "/lib/katex/"]) {
    t.ok(paths.some((p) => p.includes(part)), `読み込んだものに ${part} がある`, paths);
  }
  const wrong = loaded.filter((n) => new URL(n.url).origin !== location.origin
    || !new URL(n.url).pathname.startsWith("/__markview/") || !n.received || n.status !== 200);
  t.equal(wrong, [], "/__markview/ の下ではないか、状態が 200 ではないもの");
  t.equal(await t.extRequests(), [], "外部のサーバーに届いた要求");

  // 対照: 同じ調べ方で、外部への要求を見つけられる。
  const url = t.external("/img/10x10/control.png");
  const img = new Image();
  img.src = url;
  await img.decode();
  t.ok(outside(await t.cdp("network")).some((n) => n.url === url), "対照: 外部への要求が記録される", url);
});

check("T-112", "図と数式のない文書", { envs: ["chrome"] }, async (t) => {
  const inLib = async () => (await t.libRequests()).map((r) => r.path).filter((p) => p.includes("/lib/"));
  await t.draw(SHORT);
  await t.sleep(1000);
  t.ok((await t.libRequests()).length > 0, "生成ライブラリへの要求の数", 0, "1 以上");
  t.equal(await inLib(), [], "lib/ の下への要求");
  // 対照: 図と数式のある文書では、同じ調べ方で見つかる。
  await t.draw({ source: await t.doc("all.md"), settings: { theme: "light" } });
  t.ok((await inLib()).length > 0, "対照: all.md では lib/ の下を読み込む", await inLib());
});

check("T-112", "戻り値: 画面にない要素", { envs: ["chrome"] }, async (t) => {
  const result = await t.render(SHORT);
  await rejects(t, t.show(result, { area: document.createElement("div") }), "画面にない要素を渡す");
  // 対照: 同じ結果を、画面にある要素に渡せば表示できる。
  t.equal(await settled(t, t.show(result)), { value: true }, "対照: 画面にある要素");
});

check("T-112", "戻り値: frame.html が 404", { envs: ["chrome"] }, async (t) => {
  const result = await t.render(SHORT);
  const restore = await t.notFound("frame.html");
  await rejects(t, t.show(result), "frame.html が 404 になる");
  t.ok((await t.libRequests()).some((r) => r.path.endsWith("/frame.html") && r.status === 404), "frame.html に 404 を返した", await t.libRequests());
  await restore();
  t.equal(await settled(t, t.show(result)), { value: true }, "対照: 404 をやめる");
});

// holdFrame は、frame.html の応答を保留したまま show を呼び、要求が届くまで待つ。
async function holdFrame(t) {
  const release = await t.hold("frame.html");
  const run = t.show(await t.render(SHORT));
  await t.wait(async () => (await t.libRequests()).some((r) => r.path.endsWith("/frame.html") && r.held), "frame.html の要求が届く");
  return { run, release };
}

check("T-112", "戻り値: 保留の間に次の show", { envs: ["chrome"] }, async (t) => {
  const { run, release } = await holdFrame(t);
  const next = t.show(await t.render({ ...SHORT, source: "# 次の文書\n" }));
  await t.wait(() => next.startedAt !== undefined, "次の show を呼ぶ");
  await release();
  t.equal(await settled(t, run), { value: false }, "前の show");
  t.equal(await settled(t, next), { value: true }, "次の show");
  await next.complete();
  heading(t.fdoc(), "次の文書");
  await finish(t, [["次の show", next, []]]);
  t.equal(run.events, [], "前の show の通知");
});

check("T-112", "戻り値: 保留の間に表示領域を取り除く", { envs: ["chrome"] }, async (t) => {
  const { run, release } = await holdFrame(t);
  t.area.remove();
  await release();
  t.equal(await settled(t, run), { value: false }, "show の戻り値");
  await t.sleep(1000);
  t.equal(run.events, [], "通知");
});
