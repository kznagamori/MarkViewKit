// errors.js — 描画エラーの内容の確認（T-124〜T-129）。
//
// 行番号は、本文の配列の何番目に置いたかで決まる。本文を変えるときは、期待する行も数え直す。
import { check } from "./registry.js";
import {
  arrive, BAD_FLOW, BAD_SEQUENCE, COMPLETE, error, FLOW, held, lines, mathDrawn, SEQUENCE, shownErrors,
} from "./notification.js";
import { blocks, diagrams, errorText, heading, source, visible } from "/dom.js";

const WAVE = ['{ signal: [ { name: "clk", wave: "p..." } ] }'];
const BAD_WAVE = ['{ signal: [ { name: "clk", wave: "p..."'];

// drawRows は、行ごとに1つの文書を描画し、通知を確かめる。
//   { name, source, settings, outside, external, errors: [通知], anyOrder, look(t, run, doc) }
// 完了の後の1秒間に余分な通知がないことは、Chrome ではすべての行で確かめる。アプリでは、組の時間の上限（120秒）に
// 収めるため、最後の行だけで確かめる（件数、順序、完了が最後であることは、どの行でも確かめる）。
async function drawRows(t, rows) {
  for (const [i, row] of rows.entries()) {
    await t.case(row.name, async () => {
      const run = await t.draw({
        source: row.source, settings: { gitHubView: "off", ...row.settings },
        allowOutsideImages: row.outside, allowExternalImages: row.external,
      });
      const quiet = t.env === "chrome" || i === rows.length - 1;
      await t.expectEvents(run, [...row.errors, COMPLETE], "通知", { quiet, anyOrder: row.anyOrder });
      t.equal(run.events.at(-1).type, "complete", "最後の通知");
      if (row.look) await row.look(t, run, t.fdoc());
    });
  }
}

const first = (run) => String(run.errors()[0]?.message);

// sameAsScreen は、message が、画面に1つだけ出ている図のエラーの文と一致することを確かめる。
const sameAsScreen = (kind) => (t, run, doc) => t.equal([first(run)], shownErrors(doc, kind), "message と、画面のエラーの文");
const messageIs = (text) => (t, run) => t.equal(first(run), text, "message");
const messageStarts = (text) => (t, run) => t.ok(first(run).startsWith(text), "message の始まり", first(run), text);
const messageNotEmpty = (t, run) => t.ok(run.errors()[0]?.message, "message が空ではない", run.errors()[0]?.message);

// ---- T-124 エラーの種類、行、コード、詳細を通知する ----

check("T-124", "箇所ごと", {}, async (t) => {
  const undefinedCommand = lines("前の段落です。", "", "未定義の命令 $\\undefinedcommand x$ です。");
  const mermaid = lines("前の段落です。", "", "```mermaid", ...BAD_FLOW, "```");
  await drawRows(t, [
    { name: "Mermaid の構文エラー", source: mermaid, errors: [error("mermaid", 3, "render-failed")], look: sameAsScreen("mermaid") },
    {
      name: "Mermaid の構文エラー（GitHub view のオン）", source: mermaid, settings: { gitHubView: "on" },
      errors: [error("mermaid", 3, "render-failed")], look: sameAsScreen("mermaid"),
    },
    {
      name: "PlantUML の構文エラー",
      source: lines("前の段落の1行目です。", "2行目です。", "", "```plantuml", ...BAD_SEQUENCE, "```"),
      errors: [error("plantuml", 4, "render-failed")],
      look: (_, run) => t.ok(first(run).startsWith("line ") && first(run).includes("Syntax Error"), "message", first(run),
        "line で始まり、Syntax Error を含む"),
    },
    {
      name: "PlantUML の !include",
      source: lines("前の段落です。", "", "もう1つの段落です。", "", "```plantuml", "@startuml", "!include common.puml", "Alice -> Bob", "@enduml", "```"),
      errors: [error("plantuml", 5, "render-failed")],
      look: (_, run, doc) => {
        messageIs("Include directives are not supported.")(t, run);
        sameAsScreen("plantuml")(t, run, doc);
      },
    },
    {
      name: "WaveDrom の構文エラー",
      source: lines("前の段落の1行目です。", "2行目です。", "3行目です。", "", "", "```wavedrom", ...BAD_WAVE, "```"),
      errors: [error("wavedrom", 6, "render-failed")], look: sameAsScreen("wavedrom"),
    },
    {
      name: "段落の2行目の途中にある、括弧の閉じていない数式",
      source: lines("前の段落です。", "", "段落の1行目です。", "2行目の途中に $\\frac{1}{2$ があります。", "3行目です。"),
      errors: [error("math", 4, "render-failed")],
      look: (_, run) => {
        messageNotEmpty(t, run);
        t.ok(!first(run).startsWith("ParseError: "), "message の始まり", first(run), "ParseError: で始まらない");
      },
    },
    { name: "未定義の命令（GitHub view のオフ）", source: undefinedCommand, errors: [error("math", 3, "render-failed")], look: messageNotEmpty },
    {
      name: "未定義の命令（GitHub view のオン）", source: undefinedCommand, settings: { gitHubView: "on" },
      errors: [error("math", 3, "render-failed")], look: messageNotEmpty,
    },
    {
      name: "段落の途中にある、ない画像",
      source: lines("前の段落です。", "", "段落の1行目です。", "2行目です。", "3行目の途中に ![ない画像](none.png) があります。"),
      errors: [error("image", 5, "image-unreadable")], look: messageStarts("The image could not be read."),
    },
    {
      name: "画像として壊れている broken.png",
      source: lines("前の段落です。", "", "段落の1行目です。", "2行目の途中に ![壊れた画像](images/broken.png) があります。"),
      errors: [error("image", 4, "image-unreadable")], look: messageIs("The image could not be read."),
    },
    {
      name: "404 を返す外部の画像", external: true,
      source: lines("前の段落です。", "", `![404 の画像](${t.external("/none/t124.png")})`),
      errors: [error("image", 3, "image-unreadable")], look: messageIs("The image could not be read."),
    },
    {
      name: "3つのエラーをまとめた文書", anyOrder: true,
      source: lines(
        "前の段落です。", // 1
        "",
        "```wavedrom", // 3
        ...BAD_WAVE,
        "```",
        "",
        "段落の1行目です。", // 7
        "2行目の途中に $\\frac{1}{2$ があります。",
        "",
        "![ない画像](none.png)", // 10
      ),
      errors: [error("wavedrom", 3, "render-failed"), error("math", 8, "render-failed"), error("image", 10, "image-unreadable")],
    },
  ]);
});

check("T-124", "描けない図と、図を置く場所", { envs: ["chrome"] }, async (t) => {
  // 波形の部品の数は、信号ごとの「長さ × 2」の合計である。幅の上限を超えないように、3つの信号に分けて 12000 にする。
  const wide = JSON.stringify({ signal: ["a", "b", "c"].map((name) => ({ name, wave: "x".repeat(2000) })) });
  await drawRows(t, [
    {
      name: "PlantUML が対応していない図",
      source: lines("前の段落です。", "", "```plantuml", "@startditaa", "+--------+", "| Hello  |", "+--------+", "@endditaa", "```"),
      errors: [error("plantuml", 3, "render-failed")],
      look: (_, run, doc) => {
        messageStarts("PlantUML could not render this diagram.")(t, run);
        sameAsScreen("plantuml")(t, run, doc);
      },
    },
    {
      name: "大きさの上限を超える WaveDrom",
      source: lines("前の段落です。", "", "もう1つの段落です。", "", "```wavedrom", wide, "```"),
      errors: [error("wavedrom", 5, "render-failed")],
      look: (_, run, doc) => {
        messageIs("This diagram is too large to draw.")(t, run);
        sameAsScreen("wavedrom")(t, run, doc);
      },
    },
    {
      name: "引用の中",
      source: lines("前の段落です。", "", "> 引用の中の段落です。", ">", "> ```mermaid", ...BAD_FLOW.map((l) => `> ${l}`), "> ```"),
      errors: [error("mermaid", 5, "render-failed")], look: sameAsScreen("mermaid"),
    },
    {
      name: "リストの中",
      source: lines("前の段落です。", "", "- 1つ目の項目です。", "- 2つ目の項目です。", "", "  ```mermaid", ...BAD_FLOW.map((l) => `  ${l}`), "  ```"),
      errors: [error("mermaid", 6, "render-failed")], look: sameAsScreen("mermaid"),
    },
    {
      name: "YAML の Front Matter の後",
      source: lines("---", "title: 題名", "---", "", "前の段落です。", "", "```mermaid", ...BAD_FLOW, "```"),
      errors: [error("mermaid", 7, "render-failed")], look: sameAsScreen("mermaid"),
    },
    {
      name: "改行が CRLF",
      source: ["前の段落の1行目です。", "2行目です。", "", "もう1つの段落です。", "", "```mermaid", ...BAD_FLOW, "```"].join("\r\n"),
      errors: [error("mermaid", 6, "render-failed")], look: sameAsScreen("mermaid"),
    },
  ]);
});

// ---- T-125 GitHub view で原文を表示する図は、エラーにせず、変換も待たない ----

check("T-125", "原文で表示する図", {}, async (t) => {
  const text = lines(
    "前の段落です。", // 1
    "",
    "```plantuml", // 3
    ...SEQUENCE,
    "```",
    "",
    "```plantuml", // 9
    ...BAD_SEQUENCE,
    "```",
    "",
    "```wavedrom", // 16
    ...WAVE,
    "```",
    "",
    "```wavedrom", // 20
    ...BAD_WAVE,
    "```",
  );
  const PARTS = ["lib/plantuml/", "lib/wavedrom/", "lib/json5/"];
  const releases = [];
  for (const part of PARTS) releases.push(await t.hold(part));
  const requested = async () => (await t.libRequests()).map((r) => r.path).filter((p) => PARTS.some((part) => p.includes(part)));

  await t.case("GitHub view のオン", async () => {
    const run = await t.draw({ source: text, settings: { gitHubView: "on" } });
    await t.expectEvents(run, [COMPLETE]);
    const doc = t.fdoc();
    t.equal(blocks(doc, "plantuml").map(source), [lines(...SEQUENCE), lines(...BAD_SEQUENCE)], "PlantUML の原文");
    t.equal(blocks(doc, "wavedrom").map(source), [lines(...WAVE), lines(...BAD_WAVE)], "WaveDrom の原文");
    for (const kind of ["plantuml", "wavedrom"]) {
      t.equal([diagrams(doc, kind).length, shownErrors(doc, kind).length], [0, 0], `${kind} の図とエラーの数`);
    }
    t.equal(await requested(), [], "保留した部品への要求");
  });
  await t.case("GitHub view のオフ（対照）", async () => {
    const run = t.show(await t.render({ source: text, settings: { gitHubView: "off" } }));
    await held(t, "lib/plantuml/");
    await held(t, "lib/json5/"); // WaveDrom の部品のうち、最初に読み込まれるもの
    await t.expectEvents(run, [], "保留中の通知");
    for (const release of releases) await release();
    await run.complete();
    await t.expectEvents(run, [error("plantuml", 9, "render-failed"), error("wavedrom", 20, "render-failed"), COMPLETE],
      "保留を解いた後の通知", { anyOrder: true });
    t.equal(run.events.at(-1).type, "complete", "最後の通知");
  });
});

// ---- T-126 Front Matter のエラーを、表示される場合だけ通知する ----

// shownReason は、message が、画面に出ている Front Matter のエラーの文と一致することを確かめる。
const shownReason = (t, run, doc) => t.equal([first(run)],
  [...doc.querySelectorAll("#markdown :is(.front-matter-error, .front-matter-alias)")].filter(visible).map((e) => e.textContent),
  "message と、画面のエラーの文");

const unreadable = [error("frontmatter", 1, "front-matter-unreadable")];

check("T-126", "YAML", {}, async (t) => {
  const broken = await t.doc("frontmatter-yaml-broken.md");
  const alias = await t.doc("frontmatter-alias.md");
  const row = (name, text, gitHubView, frontMatter, errors) => ({
    name: `${name}、GitHub view ${gitHubView}、${frontMatter}`, source: text, settings: { gitHubView, frontMatter }, errors,
    look: errors.length ? shownReason : undefined,
  });
  await drawRows(t, [
    row("読めない YAML", broken, "off", "table", unreadable),
    row("読めない YAML", broken, "off", "hidden", []),
    row("読めない YAML", broken, "off", "source", []),
    row("読めない YAML", broken, "on", "hidden", unreadable),
    row("読めない YAML", broken, "on", "table", unreadable),
    row("読めない YAML", broken, "on", "source", unreadable),
    row("別名を使った YAML", alias, "on", "hidden", unreadable),
    row("別名を使った YAML", alias, "off", "table", []),
  ]);
});

check("T-126", "TOML", { envs: ["chrome"] }, async (t) => {
  await t.call("file.text", { path: "base/broken.png", text: "画像ではない内容" });
  const broken = await t.doc("frontmatter-toml-broken.md");
  const withImage = (name) => lines("+++", `i = "![i](${name})"`, "+++", "", "# 本文", "", "本文です。");
  const image = [error("image", 1, "image-unreadable")];
  const row = (name, text, gitHubView, errors, look) => ({
    name: `${name}、GitHub view ${gitHubView}`, source: text, settings: { gitHubView, frontMatter: "table" }, errors, look,
  });
  await drawRows(t, [
    row("読めない TOML", broken, "off", unreadable, shownReason),
    row("読めない TOML", broken, "on", []),
    row("ない画像を値に含む TOML", withImage("none.png"), "on", image, messageStarts("The image could not be read.")),
    row("ない画像を値に含む TOML", withImage("none.png"), "off", []),
    row("壊れている画像を値に含む TOML", withImage("broken.png"), "on", image, messageIs("The image could not be read.")),
    row("壊れている画像を値に含む TOML", withImage("broken.png"), "off", []),
  ]);
});

// ---- T-127 読み込まなかった画像を、理由が分かるように通知する ----

const NOT_ALLOWED = "External images are not allowed.";

// 画像か図を3行目に書いた文書。
const atLine3 = (...body) => lines("前の段落です。", "", ...body);
const label = (url, text) => `"<img src='${url}' width='40' height='30'/> ${text}"`;
const graph = (...body) => atLine3("```mermaid", "flowchart LR", ...body, "```");

// drawn は、Mermaid の図が1つ描かれていることを確かめる。図が描けずに通知がない場合と見分けるためである。
const drawn = (t, doc) => t.equal(diagrams(doc, "mermaid").length, 1, "描かれた図の数");

check("T-127", "画像ごと", {}, async (t) => {
  const url = t.external("/img/40x30/t127.png");
  const other = t.external("/img/41x31/t127-second.png");
  const shared = {
    source: atLine3("![共有フォルダーの画像](//server/share/a.png)"), errors: [error("image", 3, "shared-folder")],
    look: messageIs("Images on network shares are not loaded. (//server/share/a.png)"),
  };
  await drawRows(t, [
    {
      name: "外部の画像", source: atLine3(`![外部の画像](${url})`), errors: [error("image", 3, "external-not-allowed")],
      look: messageIs(`${NOT_ALLOWED} (${url})`),
    },
    {
      name: "基準フォルダーの外の画像", source: atLine3("![外の画像](../outside/b.png)"), errors: [error("image", 3, "outside-not-allowed")],
      look: messageIs("Images outside the base folder are not allowed. (../outside/b.png)"),
    },
    { name: "共有フォルダーの画像（許可なし）", ...shared },
    {
      name: "<source> が2つとも外部の画像",
      source: atLine3(
        "<picture>", `<source media="(prefers-color-scheme: dark)" srcset="${url}">`, `<source srcset="${other}">`,
        '<img src="images/a.png" alt="中の画像">', "</picture>",
      ),
      errors: [error("image", 3, "external-not-allowed")], look: messageIs(`${NOT_ALLOWED} (${url})`),
    },
    {
      name: "図の2つのノードに、同じ URL", source: graph(`  A[${label(url, "1つ目")}] --> B[${label(url, "2つ目")}]`),
      errors: [error("image", 3, "external-not-allowed")],
      look: (_, run, doc) => {
        messageIs(`${NOT_ALLOWED} (${url})`)(t, run);
        drawn(t, doc);
      },
    },
    {
      name: "図のラベルに、// で始まる URL", source: graph(`  A[${label("//example.net/img/40x30/t127.png", "画像")}] --> B`),
      errors: [], look: (_, run, doc) => drawn(t, doc),
    },
    { name: "共有フォルダーの画像（許可あり）", ...shared, outside: true, external: true },
  ]);
});

check("T-127", "図の中の画像", { envs: ["chrome"] }, async (t) => {
  const url = t.external("/img/40x30/t127.png");
  const other = t.external("/img/41x31/t127-second.png");
  await drawRows(t, [
    {
      name: "図の2つのノードに、違う URL", source: graph(`  A[${label(url, "1つ目")}] --> B[${label(other, "2つ目")}]`),
      errors: [error("image", 3, "external-not-allowed"), error("image", 3, "external-not-allowed")],
      look: (_, run, doc) => {
        t.equal(run.errors().map((e) => e.message).sort(), [`${NOT_ALLOWED} (${url})`, `${NOT_ALLOWED} (${other})`].sort(), "message");
        drawn(t, doc);
      },
    },
    {
      name: "図のラベルに、ローカルの画像", source: graph(`  A[${label("a.png", "画像")}] --> B`),
      errors: [], look: (_, run, doc) => drawn(t, doc),
    },
    {
      name: "外部の画像を含み、構文エラーのある図", source: graph(`  A[${label(url, "画像")}] -->`),
      errors: [error("mermaid", 3, "render-failed")], look: sameAsScreen("mermaid"),
    },
  ]);
});

// ---- T-128 描画部品を読み込めないと、使う箇所ごとに通知する ----

// missing は、match の部品を 404 にして描画し、通知と、描けなかった図、描かれた図を確かめる。
//   failed: [{ line, code }]（描けない図）、drawn: { 種類: 描かれる図の数 }
async function missing(t, { match, kind, source: text, failed, drawn: others }) {
  await t.notFound(match);
  const run = await t.draw({ source: text, settings: { gitHubView: "off" } });
  const requests = await t.libRequests();
  t.ok(requests.some((r) => r.path.includes(match) && r.status === 404), "部品を 404 にした（対照）", requests);
  await t.expectEvents(run, [...failed.map(({ line }) => error(kind, line, "load-failed")), COMPLETE]);
  const doc = t.fdoc();
  const errors = blocks(doc, kind).filter((block) => errorText(block, kind) !== null);
  t.equal(errors.map((block) => errorText(block, kind)), run.errors().map((e) => e.message), "画面のエラーの文と message");
  t.ok(run.errors().every((e) => e.message), "message が空ではない", run.errors());
  t.equal(errors.map(source), failed.map(({ code }) => lines(...code)), "描けなかった図の元のコード");
  for (const [name, count] of Object.entries(others)) t.equal(diagrams(doc, name).length, count, `描かれた ${name} の図の数`);
}

// 同じ記法の図を3行目と9行目に、ほかの記法の図をその後に書いた文書。前の2つの図の中身は3行ずつとする。
const three = (kind, a, b, otherKind, other) => lines(
  "前の段落です。", // 1
  "",
  `\`\`\`${kind}`, // 3
  ...a,
  "```",
  "",
  `\`\`\`${kind}`, // 9
  ...b,
  "```",
  "",
  `\`\`\`${otherKind}`,
  ...other,
  "```",
);
const FLOW3 = [...FLOW, "  B --> C"];
const WAVE3 = ["{ signal: [", '  { name: "clk", wave: "p..." }', "] }"];
const WAVE3B = ["{ signal: [", '  { name: "req", wave: "0.1." }', "] }"];

check("T-128", "KaTeX", {}, async (t) => {
  await t.notFound("lib/katex/");
  const run = await t.draw({
    source: lines(
      "前の段落です。", // 1
      "",
      "数式は $a + b$ です。", // 3
      "",
      "$$", // 5
      "c + d",
      "$$",
      "",
      "```wavedrom", // 9
      ...WAVE,
      "```",
    ),
    settings: { gitHubView: "off" },
  });
  const requests = await t.libRequests();
  t.ok(requests.some((r) => r.path.includes("lib/katex/") && r.status === 404), "部品を 404 にした（対照）", requests);
  await t.expectEvents(run, [3, 5].map((line) => ({
    ...error("math", line, "load-failed"), message: "The math renderer could not be loaded.",
  })).concat(COMPLETE), "通知", { anyOrder: true });
  t.equal(run.events.at(-1).type, "complete", "最後の通知");
  const doc = t.fdoc();
  const formulas = [...doc.querySelectorAll("#markdown :is(.math-inline, .math-block)")];
  t.equal(formulas.filter(visible).map((e) => e.textContent.trim()), ["a + b", "c + d"], "文字のまま表示された式");
  t.ok(!mathDrawn(doc), "数式は描かれていない", "描かれている");
  t.equal(diagrams(doc, "wavedrom").length, 1, "描かれた WaveDrom の図の数");
});

check("T-128", "Mermaid", {}, (t) => missing(t, {
  match: "lib/mermaid/", kind: "mermaid", source: three("mermaid", FLOW3, [...FLOW, "  A --> C"], "wavedrom", WAVE),
  failed: [{ line: 3, code: FLOW3 }, { line: 9, code: [...FLOW, "  A --> C"] }], drawn: { mermaid: 0, wavedrom: 1 },
}));

check("T-128", "PlantUML", { envs: ["chrome"] }, (t) => {
  const second = ["@startuml", "Bob -> Alice : hi", "@enduml"];
  return missing(t, {
    match: "lib/plantuml/", kind: "plantuml", source: three("plantuml", SEQUENCE, second, "wavedrom", WAVE),
    failed: [{ line: 3, code: SEQUENCE }, { line: 9, code: second }], drawn: { plantuml: 0, wavedrom: 1 },
  });
});

check("T-128", "WaveDrom", { envs: ["chrome"] }, (t) => missing(t, {
  match: "lib/wavedrom/", kind: "wavedrom", source: three("wavedrom", WAVE3, WAVE3B, "mermaid", FLOW),
  failed: [{ line: 3, code: WAVE3 }, { line: 9, code: WAVE3B }], drawn: { wavedrom: 0, mermaid: 1 },
}));

check("T-128", "Mermaid の分割されたファイル", { envs: ["chrome"] }, (t) => {
  // 円グラフだけが使うファイル（同期元の frontend/vendor/mermaid/chunks/）。
  const pie = ["pie", '  "A" : 3', '  "B" : 2'];
  return missing(t, {
    match: "lib/mermaid/chunks/diagram-pie.mjs", kind: "mermaid", source: three("mermaid", pie, FLOW3, "wavedrom", WAVE),
    failed: [{ line: 3, code: pie }], drawn: { mermaid: 1, wavedrom: 1 },
  });
});

check("T-128", "PlantUML のテーマの定義", { envs: ["chrome"] }, (t) => {
  const themed = ["@startuml", "!theme cerulean", "Alice -> Bob : hello", "@enduml"];
  return missing(t, {
    match: "lib/plantuml/themes.js", kind: "plantuml", source: three("plantuml", themed, SEQUENCE, "wavedrom", WAVE),
    failed: [{ line: 3, code: themed }], drawn: { plantuml: 1, wavedrom: 1 },
  });
});

// ---- T-129 利用アプリの関数で例外が起きても、描画と通知を続ける ----

const TWO_MISSING = lines(
  "# エラーが2つある文書", // 1
  "",
  "![1つ目](none-1.png)", // 3
  "",
  "![2つ目](none-2.png)", // 5
);

check("T-129", "例外と、通知の中の show", { envs: ["chrome"] }, async (t) => {
  const missingAt = (line) => error("image", line, "image-unreadable");
  await t.case("例外を起こす", async () => {
    const message = "T-129 の利用アプリの例外";
    const consoleLines = async () => (await t.cdp("console")).filter((line) => line.includes(message)).length;
    t.equal(await consoleLines(), 0, "例外の前のコンソール");
    let thrown = 0;
    const run = await t.draw({ source: TWO_MISSING }, {
      onEvent: (event) => {
        if (event.type !== "error" || thrown) return;
        thrown += 1;
        throw new Error(message);
      },
    });
    await t.expectEvents(run, [missingAt(3), missingAt(5), COMPLETE]);
    t.equal(thrown, 1, "例外を起こした回数");
    await t.wait(async () => await consoleLines() > 0, "例外がコンソールに記録される");
  });
  await t.case("次の show を呼ぶ", async () => {
    const next = await t.render({ source: "# 次の文書\n\n本文です。" });
    let second = null;
    const run = t.show(await t.render({ source: TWO_MISSING }), {
      onEvent: () => { second ??= t.show(next); },
    });
    await arrive(t, run, 1);
    t.need(second, "通知の中で show を呼んだ", second);
    await second.complete();
    await t.expectEvents(second, [COMPLETE], "次の依頼の通知");
    await t.expectEvents(run, [missingAt(3)], "前の依頼の通知", { quiet: false });
    t.ok(visible(heading(t.fdoc(), "次の文書")), "次の依頼の本文", "見えていない");
  });
});
