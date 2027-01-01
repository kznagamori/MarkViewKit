// safety.js — 安全性と外部通信の確認（T-143〜T-145。system-platform.md の「安全性と外部通信」）。
import { check } from "./registry.js";
import { blocks, diagrams, errorText, source } from "../dom.js";
import { fence, pressOn, textHolder, watchPages } from "./links.js";

// ---- T-143 ----

// code は、実行されると、iframe と利用アプリの画面に印（グローバル変数）を付ける式。
// どの記法の中にも書けるように、引用符、空白、括弧を使わない。
const code = (name) => `window.mvk_${name}=parent.mvk_${name}=1`;

// marks は、2つの画面に付いた印の名前を返す。
const marks = (view) => [view, window].map((w) => Object.getOwnPropertyNames(w).filter((name) => name.startsWith("mvk_")).sort());

const danger = (alert) => `<script>${code("script")}${alert}</script>

<img src="none.png" onerror="${code("onerror")}${alert}">

<div onclick="${code("onclick")}${alert}">要素を押す</div>

<a href="javascript:${code("html")}${alert}">生のリンクを押す</a>

[記法のリンクを押す](javascript:${code("markdown")})

${fence("mermaid", "flowchart LR", "  A[呼び出し甲] --> B[終わり]", "  click A callback")}

${fence("mermaid", "flowchart LR", "  A[呼び出し乙] --> B[終わり]", "  click A call callback()")}

${fence("mermaid", "flowchart LR", "  A[危険なリンク] --> B[終わり]", `  click A "javascript:${code("node")}"`)}

${fence("mermaid", '%%{init: {"securityLevel": "loose"}}%%', "flowchart LR", `  A["<img src=x onerror='${code("label")}'> 危険なラベル"] --> B[終わり]`)}

${fence("plantuml", "@startuml", `Alice -> Bob : [[javascript:${code("plantuml")} danger]]`, "@enduml")}

${fence("wavedrom", `{ signal: [ { name: "clk", wave: (function () { ${code("wavedrom")}; return "p..." })() } ] }`)}

危険な数式 $\\href{javascript:${code("href")}}{x}$ です。
`;

check("T-143", "書かれたコード", {}, async (t) => {
  const chrome = t.env === "chrome";
  // 先に描画して、印を付ける関数を置く iframe を用意する。同じ許可なので、続く描画でも同じ iframe が使われる。
  await t.draw({ source: "準備の文書です。\n", settings: { theme: "light" } });
  const view = t.frame().contentWindow;
  const callback = () => { view.mvk_callback = window.mvk_callback = 1; };
  view.callback = callback;
  window.callback = callback;
  t.need(marks(view).flat().length === 0, "始める前は、印がない", marks(view), [[], []]);

  for (const gitHubView of ["off", "on"]) {
    await t.case(`GitHub view ${gitHubView}`, async () => {
      const off = gitHubView === "off";
      // ダイアログは Chrome だけで調べる。アプリでは、開くと操作するまで止まるため、印だけを書く。
      const run = await t.draw({ source: danger(chrome ? ";alert(1)" : ""), settings: { theme: "light", gitHubView } });
      const doc = t.fdoc();
      const pages = watchPages(t);
      t.need(t.frame().contentWindow === view && view.callback === callback, "印を付ける関数を置いた iframe に描画されている", "");
      t.equal(diagrams(doc, "mermaid").length, 4, "描かれた Mermaid の図の数");
      t.equal(diagrams(doc, "plantuml").length, off ? 1 : 0, "描かれた PlantUML の図の数");
      t.equal(Boolean(errorText(blocks(doc, "wavedrom")[0], "wavedrom")), off, "WaveDrom は、オフでは構文エラーになり、オンでは原文になる");

      const places = [
        ["onclick のある要素", () => textHolder(doc, "要素を押す")],
        ["<a href=\"javascript:…\">", () => textHolder(doc, "生のリンクを押す")],
        ["[x](javascript:…)", () => textHolder(doc, "記法のリンクを押す")],
        ["click A callback", () => textHolder(doc, "呼び出し甲")],
        ["click A call callback()", () => textHolder(doc, "呼び出し乙")],
        ["click A \"javascript:…\"", () => textHolder(doc, "危険なリンク")],
        ["Mermaid のラベル", () => textHolder(doc, "危険なラベル")],
        ["\\href", () => doc.querySelector("#markdown .math-inline") || textHolder(doc, "危険な数式")],
        // オンでは、PlantUML は原文のコードブロックになり、リンクがない。原文を押す。
        ["PlantUML の [[javascript:…]]", () => (off ? textHolder(doc, "danger") : blocks(doc, "plantuml")[0].querySelector("pre"))],
      ];
      for (const [name, find] of places) await t.case(name, () => pressOn(t, find()));

      await t.sleep(1000);
      t.equal(marks(view), [[], []], "印は、iframe にも利用アプリの画面にも付かない");
      if (chrome) t.equal(await t.cdp("dialogs"), [], "ダイアログは開かない");
      const urls = run.events.filter((e) => e.type === "link").map((e) => e.href);
      t.equal(urls.filter((href) => /^\s*javascript:/i.test(href)), [], "onLink に javascript: で始まる値は渡されない");
      t.equal(run.events.filter((e) => e.type === "complete").map((e) => e.id), [run.result.id], "完了は1回届く");
      await pages("押した後");
    });
  }

  // Chrome では CDP から、アプリでは画面のスクリプトから呼ぶ。
  if (t.env === "chrome") await t.cdp("eval", { text: "document.querySelector('.mvk-test-area iframe').contentWindow.callback()" });
  else view.callback();
  t.equal(marks(view), [["mvk_callback"], ["mvk_callback"]], "関数を直接呼ぶと、印が付いて見つかる（対照）");
});

// ---- T-144 ----

// 図の見た目の組み合わせ。表の見た目を、種類ごとにすべて1回以上使う。
const LOOKS = [
  ["オフ、Default", { gitHubView: "off", mermaidStyle: "default", plantumlStyle: "default", wavedromStyle: "default" }],
  ["オフ、Mono", { gitHubView: "off", mermaidStyle: "mono", plantumlStyle: "mono", wavedromStyle: "mono" }],
  ["オフ、Classic", { gitHubView: "off", mermaidStyle: "classic", plantumlStyle: "classic", wavedromStyle: "default" }],
  ["オフ、Mermaid だけ GitHub", { gitHubView: "off", mermaidStyle: "github", plantumlStyle: "default", wavedromStyle: "default" }],
  ["オン、Default", { gitHubView: "on", mermaidStyle: "default", plantumlStyle: "default", wavedromStyle: "default" }],
];

check("T-144", "許可のない描画", {}, async (t) => {
  // アプリの時間の上限に収めるため、5つの文書とリンクなどを1つにつなげ、見た目ごとに1回だけ描画する。
  // diagrams.md には Front Matter があるので、先頭に置く。
  const docs = [];
  for (const name of ["diagrams.md", "gfm.md", "math.md", "errors.md", "external.md"]) docs.push(await t.doc(name));
  docs.push(`[外部へのリンク](${t.external("/img/50x40/link.png")})`, "[サイト](https://example.com/)", "![共有](//server/share/a.png)");
  const text = docs.join("\n\n");

  await t.call("ext.clear");
  for (const [name, settings] of LOOKS) {
    await t.case(name, async () => {
      const off = settings.gitHubView === "off";
      await t.draw({ source: text, settings: { theme: "light", ...settings } });
      await t.sleep(1000); // 完了の後に始まる通信も記録する
      const doc = t.fdoc();
      // diagrams.md の3つと external.md の3つの Mermaid、diagrams.md の2つと errors.md のエラー図の PlantUML、WaveDrom の1つ。
      t.equal(["mermaid", "plantuml", "wavedrom"].map((kind) => diagrams(doc, kind).length), off ? [6, 3, 1] : [6, 0, 0], "描かれた図の数");
      t.equal((await t.extRequests()).map((r) => r.path), [], "外部の画像のサーバーに届いた要求");
    });
  }

  const received = async () => (await t.cdp("network")).filter((n) => n.received && !n.url.startsWith("data:")).map((n) => n.url);
  const isOwn = (url) => url.startsWith(`${location.origin}/`);
  if (t.env === "chrome") {
    const urls = await received();
    t.ok(urls.some((url) => url.startsWith(`${location.origin}/__markview/`)), "通信の記録に、生成ライブラリの配信がある", urls.length);
    t.equal(urls.filter((url) => !isOwn(url)), [], "応答を受け取った通信は、すべて生成ライブラリと検証用の画面の配信である");
  }

  await t.case("外部の画像の許可を指定する（対照）", async () => {
    await t.draw({ source: await t.doc("external.md"), settings: { theme: "light", gitHubView: "off" }, allowExternalImages: true });
    const paths = (await t.extRequests()).map((r) => r.path);
    t.ok(paths.includes("/img/101x31/markdown.png"), "本文の画像の要求が届く", paths);
    t.ok(paths.includes("/img/107x37/label.png"), "図の中の画像の要求が届く", paths);
    if (t.env === "chrome") {
      const urls = (await received()).filter((url) => !isOwn(url));
      t.ok(urls.includes(t.external("/img/101x31/markdown.png")), "CDP の通信の記録でも見つかる", urls);
    }
  });
});

// ---- T-145 ----

check("T-145", "!include の URL", {}, async (t) => {
  const lines = ["@startuml", `!include ${t.external("/img/40x30/common.png")}`, "Alice -> Bob", "@enduml"];
  const text = `# 取り込みのある図\n\n${fence("plantuml", ...lines)}\n`; // 図は3行目から始まる
  const message = "Include directives are not supported.";
  const error = { type: "error", kind: "plantuml", line: 3, code: "render-failed", message };
  await t.call("ext.clear");

  // confirm は、図の場所の表示と通知を確かめる。
  const confirm = async (run, off) => {
    const list = blocks(t.fdoc(), "plantuml");
    t.need(list.length === 1, "図のブロックの数", list.length, 1);
    t.equal(errorText(list[0], "plantuml"), off ? message : null, "画面のエラーの文");
    t.equal(source(list[0]), lines.join("\n"), "元のコードが表示される");
    await t.expectEvents(run, off ? [error, { type: "complete" }] : [{ type: "complete" }]);
  };

  for (const allowExternalImages of [false, true]) {
    for (const gitHubView of ["off", "on"]) {
      await t.case(`許可${allowExternalImages ? "あり" : "なし"}、GitHub view ${gitHubView}`, async () => {
        const run = await t.draw({ source: text, settings: { theme: "light", gitHubView }, allowExternalImages });
        await confirm(run, gitHubView === "off");
        t.equal((await t.extRequests()).map((r) => r.path), [], "サーバーに要求が届かない");
      });
    }
  }
  await t.case("許可ありの文書に、外部の画像を加える（対照）", async () => {
    const run = await t.draw({
      source: `${text}\n![外部](${t.external("/img/41x31/beside.png")})\n`, settings: { theme: "light", gitHubView: "off" }, allowExternalImages: true,
    });
    await confirm(run, true);
    t.equal((await t.extRequests()).map((r) => r.path), ["/img/41x31/beside.png"], "加えた画像の要求だけが届く");
  });
});
