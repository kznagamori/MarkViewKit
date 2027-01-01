// application.js — アプリだけで行う確認（T-105、T-146、T-147、T-148）。
//
// 同期元のタグと THIRD-PARTY-LICENSES.txt の全文は、画面からは読めない。画面では extra に実際の値を書き、
// tests/apptest/ のプログラムが、リポジトリのファイルと比べる。
import * as platform from "/platform.js";
import { check, checks } from "./registry.js";
import { background, blocks, diagram, diagramColors, diagrams, frontMatter, visible } from "/dom.js";

const KINDS = ["mermaid", "plantuml", "wavedrom"];
const BACKGROUND = { light: "#ffffff", dark: "#0d1117" };

// allDrawn は、3種類の図の数と、数式の数を確かめる。
function allDrawn(t, doc, counts, math, label) {
  for (const kind of KINDS) {
    const list = blocks(doc, kind);
    t.equal([list.length, list.filter(diagram).length], [counts[kind], counts[kind]], `${label}: ${kind} のブロックの数と、描かれた図の数`);
  }
  const formulas = (selector) => [...doc.querySelectorAll(`#markdown ${selector}`)].filter((e) => e.querySelector(".katex") && visible(e)).length;
  t.equal([formulas("span.math-inline"), formulas("div.math-block")], math, `${label}: 描かれた行内の数式と、別行の数式の数`);
  t.equal(doc.querySelectorAll("#markdown .katex-error").length, 0, `${label}: 数式のエラーの数`);
}

// aboutValues は、About API の6項目を取り出す。
const aboutValues = ({ author, repositoryURL, license, version, upstreamVersion, thirdPartyLicenses }) => (
  { author, repositoryURL, license, version, upstreamVersion, thirdPartyLicenses });

// aboutItems は、6項目のうち、画面で分かることを確かめる。
function aboutItems(t, about, version) {
  t.equal([about.author, about.repositoryURL, about.license],
    ["kznagamori", "https://github.com/kznagamori/MarkViewKit", "MIT License"], "著者、リポジトリ URL、ライセンス");
  t.equal(about.version, version, "バージョン");
  t.ok(/^v\d+\.\d+\.\d+/.test(about.upstreamVersion), "go_MarkView バージョンの形", about.upstreamVersion, "v で始まるタグ");
  t.ok(about.thirdPartyLicenses.length > 0 && !about.thirdPartyLicenses.includes("\uFFFD"),
    "Third-party licenses が空ではなく、U+FFFD を含まない", about.thirdPartyLicenses.slice(0, 200));
}

// openAbout は、一度も描画していない確認用アプリの画面で、6項目を取得し、About を開いて比べる。
async function openAbout(t, version) {
  const view = document.getElementById("view");
  t.need(view && !view.querySelector("iframe"), "描画を一度も行っていない（表示領域に iframe がない）", view && view.innerHTML);
  const about = aboutValues(await t.platform.about());
  t.extra = { about };
  aboutItems(t, about, version);

  document.getElementById("about").click();
  const dialog = await t.wait(() => document.getElementById("about-dialog"), "About が開く", 5000);
  t.ok(visible(dialog), "About が見える", dialog.outerHTML.slice(0, 200));
  const text = (id) => document.getElementById(id).textContent;
  t.equal({
    author: text("about-author"), repositoryURL: text("about-repository"), license: text("about-license"),
    version: text("about-version"), upstreamVersion: text("about-upstream"),
  }, {
    author: about.author, repositoryURL: about.repositoryURL, license: about.license,
    version: about.version, upstreamVersion: about.upstreamVersion,
  }, "About の画面の5項目");
  const box = document.getElementById("about-licenses");
  t.ok(box.localName === "textarea" && box.readOnly && visible(box), "読み取り専用の TextBox が見える", box.outerHTML.slice(0, 200));
  t.ok(!box.value.includes("\uFFFD"), "TextBox の値が U+FFFD を含まない", box.value.slice(0, 200));
  // TextBox の値と、ファイルの全文の一致は、tests/apptest/ のプログラムが確かめる。
  t.extra = { about, textBox: box.value };
  t.ok(!view.querySelector("iframe"), "About を開いた後も、描画を行っていない", view.innerHTML);
}

// ---- T-105 ----

// 2つのアプリを同時に起動した回かどうか。tests/apptest/ のプログラムが、起動する前に合図を出しておく。
// 受け入れ条件の組の全部を2つ同時に動かすと、時間の条件を測る確認が遅れて失敗するので、
// この回では T-105 だけを行い、ほかの回では T-105 を行わない。組の種類は増やさない（D-06）。
async function pairedRun() {
  const info = await platform.call("info");
  if (info.kind === "chrome" || info.group !== "accept" || !info.external) return false;
  try {
    await platform.call("ext.wait", { name: "T-105-pair", timeoutMs: 1 });
    return true;
  } catch {
    return false; // 合図がない
  }
}

const paired = await pairedRun();
if (paired) {
  checks.length = 0;
  check("T-105", "2つのアプリの設定が、互いに影響しない", { envs: ["app"] }, async (t) => {
    const set = (name) => t.call("ext.set", { name });
    // 相手のアプリの起動も待つので、描画の上限より長くする。
    const wait = (name) => t.call("ext.wait", { name, timeoutMs: 45000 });
    const draw = async (theme, label) => {
      const run = await t.draw({ source: `# ${label}\n\n本文です。\n`, settings: { theme } });
      await t.expectEvents(run, [{ type: "complete" }], `${label}の通知`, { quiet: false });
      t.equal(background(t.fdoc()), BACKGROUND[theme], `${label}の背景`);
    };
    // 描画に失敗しても合図は出す。相手の確認を、待ち時間の上限まで止めないためである。
    const step = async (signal, theme, label) => {
      try {
        await t.case(label, () => draw(theme, label));
      } finally {
        await set(signal);
      }
    };
    t.need(["v3", "v2"].includes(t.info.kind), "アプリの種類", t.info.kind);
    if (t.info.kind === "v3") {
      await set("T-105-v3-ready");
      await wait("T-105-v2-ready");
      await step("T-105-v3-first", "light", "v3 の1回目の Light");
      await wait("T-105-v2-drawn");
      t.equal(t.area.querySelector("iframe") && background(t.fdoc()), BACKGROUND.light, "v2 の描画の後の、v3 の背景");
      await step("T-105-v3-second", "light", "v3 の2回目の Light");
      await wait("T-105-v2-done"); // v2 が確かめ終えるまで、起動したままにする
      return;
    }
    await set("T-105-v2-ready");
    await wait("T-105-v3-first");
    await step("T-105-v2-drawn", "dark", "v2 の Dark");
    await wait("T-105-v3-second");
    try {
      await t.sleep(1000); // 遅れて変わらないことも確かめる
      t.equal(t.area.querySelector("iframe") && background(t.fdoc()), BACKGROUND.dark, "v3 の2回目の描画の後の、v2 の背景");
    } finally {
      await set("T-105-v2-done");
    }
  });
}

// 2つのアプリを同時に起動した回では、T-105 のほかを登録しない。
const register = paired ? () => {} : check;

// ---- T-146 ----

register("T-146", "一度も描画せずに、6項目を取得して表示する", { envs: ["app"], page: "app" }, (t) => openAbout(t, "dev"));

// ---- T-147（アプリ（取り込み）） ----

// 取り込んだタグは、ビルドのときにアプリの版として埋め込む。タグが v0.1.0-rc.1 と v0.1.0 であることは、
// tests/apptest/ のプログラムが、extra の値で確かめる。
register("T-147", "6項目を取得して表示する", { envs: ["app"], groups: ["module"], page: "app" }, async (t) => {
  t.need(/^v\d/.test(t.info.version), "アプリに埋め込んだタグ", t.info.version, "v で始まる");
  await openAbout(t, t.info.version);
});

register("T-147", "3種類の図と数式を描く", { envs: ["app"], groups: ["module"] }, async (t) => {
  const run = await t.draw({ source: await t.doc("all.md") });
  await t.expectEvents(run, [{ type: "complete" }], "all.md の通知");
  allDrawn(t, t.fdoc(), { mermaid: 1, plantuml: 1, wavedrom: 1 }, [1, 1], "all.md");
});

// ---- T-148 ----

// 設定ファイル（テーマは OS の逆、GitHub view はオン、図は Mono、Front Matter は原文）は、
// tests/apptest/ のプログラムが置く。ここでは、その値がどれも現れないことを確かめる。
register("T-148", "設定ファイルの値が現れず、描画と About を使える", { envs: ["app"] }, async (t) => {
  const source = await t.doc("diagrams.md");
  const counts = { mermaid: 3, plantuml: 2, wavedrom: 1 };
  const view = async (settings, label) => {
    const run = await t.draw({ source, settings });
    await t.expectEvents(run, [{ type: "complete" }], `${label}の通知`, { quiet: false });
    const doc = t.fdoc();
    t.equal(Object.fromEntries(KINDS.map((kind) => [kind, diagrams(doc, kind).length])), counts, `${label}の図の数`);
    return {
      background: background(doc), frontMatter: frontMatter(doc),
      colors: Object.fromEntries(KINDS.map((kind) => [kind, diagramColors(doc, kind)])),
    };
  };
  const styles = (style) => ({ mermaidStyle: style, plantumlStyle: style, wavedromStyle: style });
  const differs = (a, b, label) => t.ok(JSON.stringify(a) !== JSON.stringify(b), label, a, "違う色");
  const shared = { gitHubView: "off", frontMatter: "hidden" };

  let plain;
  let mono;
  await t.case("対照: Light の Default と Mono", async () => {
    plain = await view({ ...shared, theme: "light", ...styles("default") }, "Default の明示");
    mono = await view({ ...shared, theme: "light", ...styles("mono") }, "Mono の明示");
    for (const kind of KINDS) differs(plain.colors[kind], mono.colors[kind], `${kind} の Default と Mono の色が違う`);
  });

  await t.case("4項目を指定する", async () => {
    const got = await view({
      theme: "light", gitHubView: "off", mermaidStyle: "classic", plantumlStyle: "classic", wavedromStyle: "default", frontMatter: "table",
    }, "指定した設定");
    t.equal(got.background, BACKGROUND.light, "背景");
    t.equal(got.frontMatter, { table: true, source: false }, "Front Matter");
    t.need(plain && mono, "比べる色がある", [plain, mono]);
    for (const kind of ["mermaid", "plantuml"]) {
      differs(got.colors[kind], plain.colors[kind], `${kind} の色が Default と違う`);
      differs(got.colors[kind], mono.colors[kind], `${kind} の色が Mono と違う`);
    }
    t.equal(got.colors.wavedrom, plain.colors.wavedrom, "wavedrom の色が Default と同じ");
  });

  await t.case("4項目をすべて省略する", async () => {
    const theme = await t.call("os.theme");
    t.need(["light", "dark"].includes(theme), "OS の設定のテーマ", theme);
    const got = await view({}, "すべて省略");
    t.equal(got.background, BACKGROUND[theme], `背景（OS の設定は ${theme}）`);
    t.equal(got.frontMatter, { table: false, source: false }, "Front Matter");
    const want = await view({ ...shared, theme, ...styles("default") }, "OS のテーマと Default の明示");
    for (const kind of KINDS) t.equal(got.colors[kind], want.colors[kind], `${kind} の色が、Default の明示と同じ`);
  });

  await t.case("all.md と6項目", async () => {
    const run = await t.draw({ source: await t.doc("all.md") });
    await t.expectEvents(run, [{ type: "complete" }], "all.md の通知");
    allDrawn(t, t.fdoc(), { mermaid: 1, plantuml: 1, wavedrom: 1 }, [1, 1], "all.md");
  });
  await t.case("6項目", async () => {
    const about = aboutValues(await t.platform.about());
    t.extra = { about };
    aboutItems(t, about, "dev");
  });
});
