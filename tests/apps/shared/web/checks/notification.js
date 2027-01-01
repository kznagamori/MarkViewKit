// notification.js — 通知の順序、打ち切り、完了の時点の確認（T-119〜T-123、T-130〜T-133）。
//
// errors.js と共通の補助も、ここに置く。図の行番号は、本文の配列の何番目に置いたかで決まる。
// 本文を変えるときは、期待する行も数え直す。
import { check } from "./registry.js";
import {
  background, blocks, diagram, diagrams, errorText, heading, images, placeholders, size, source, visible,
} from "/dom.js";

// ---- 共通の補助（errors.js でも使う） ----

// lines は、本文を1行ずつ並べて書くためのもの。
export const lines = (...list) => list.join("\n");

export const COMPLETE = { type: "complete" };
export const error = (kind, line, code) => ({ type: "error", kind, line, code });

// 図の中身。BAD は構文エラーのあるもの。
export const FLOW = ["flowchart LR", "  A --> B"];
export const BAD_FLOW = ["flowchart LR", "  A -->"];
export const SEQUENCE = ["@startuml", "Alice -> Bob : hello", "@enduml"];
export const BAD_SEQUENCE = ["@startuml", "Alice -> Bob : hello", "this line is not plantuml", "@enduml"];

// settled は、show の Promise が終わるまで待ち、{ value } か { error } を返す。
export async function settled(t, run) {
  let state = null;
  run.shown.then((value) => { state = { value }; }, (e) => { state = { error: e || new Error("show が失敗した") }; });
  return t.wait(() => state, "show の Promise の終わり");
}

// embedded は、本文が組み込まれるまで待ち、表示領域の iframe の document を返す。
export async function embedded(t, run) {
  const state = await settled(t, run);
  if (state.error) throw state.error;
  t.need(state.value === true, "show の戻り値", state.value, true);
  return t.fdoc(run.area);
}

// arrive は、通知が count 件届くまで待つ。余分がないことは、続けて expectEvents で確かめる。
export async function arrive(t, run, count) {
  let failed = null;
  run.shown.catch((e) => { failed = e || new Error("show が失敗した"); });
  await t.wait(() => {
    if (failed) throw failed;
    return run.events.length >= count;
  }, `通知が ${count} 件届く`);
}

// held は、match を含む要求が届いて保留されるまで待つ。保留の指定が当たっていることの確認でもある。
export function held(t, match) {
  return t.wait(async () => (await t.libRequests()).some((r) => r.held && r.path.includes(match)), `保留した要求が届く: ${match}`);
}

// watch は、通知を受け取った時点の画面を read で読み、seen に順に残す。
// 通知の中で起きた例外は生成ライブラリが受け取るので、ここで記録して、後の比較で見つける。
export function watch(read) {
  const seen = [];
  const onEvent = (event, run) => {
    try {
      seen.push(read(event, run));
    } catch (e) {
      seen.push(`例外: ${e}`);
    }
  };
  return { seen, onEvent };
}

// shownErrors は、画面に出ている図のエラーを、文書の順に返す。PlantUML のエラー図は "Syntax Error" とする。
export function shownErrors(doc, kind) {
  return blocks(doc, kind).map((block) => {
    const text = errorText(block, kind);
    if (text !== null) return text;
    const figure = diagram(block);
    return figure && figure.textContent.replaceAll("\u00a0", " ").includes("Syntax Error") ? "Syntax Error" : null;
  }).filter((text) => text !== null);
}

// mathDrawn は、本文に数式があり、そのすべてが KaTeX で描かれているかを返す。
export function mathDrawn(doc) {
  const list = [...doc.querySelectorAll("#markdown :is(.math-inline, .math-block)")];
  return list.length > 0 && list.every((e) => visible(e.querySelector(".katex")));
}

// shows は、表示されている本文の見出しが text であることを確かめる。表示領域の iframe が1つであることも確かめる。
function shows(t, text, label = "表示されている本文") {
  const first = t.fdoc().querySelector("#markdown h1");
  t.equal(first && visible(first) ? first.textContent.trim() : null, text, label);
}

const OFF = { gitHubView: "off" };

// ---- T-119 エラーを1件ずつ通知し、すべて終わってから完了を1回通知する ----

// 5行目から Mermaid、15行目から PlantUML が始まる文書。
const twoDiagrams = (flow, sequence, ...rest) => lines(
  "# 通知の順序", // 1
  "",
  "Mermaid の前の段落です。",
  "",
  "```mermaid", // 5
  ...flow,
  "```",
  "",
  "間の段落の1行目です。", // 10
  "2行目です。",
  "3行目です。",
  "4行目です。",
  "",
  "```plantuml", // 15
  ...sequence,
  "```",
  ...rest,
);
const MATH = ["", "数式は $a + b$ です。"];

// 通知を受け取った時点で、その箇所のエラーが画面にあるかを記録する。
const errorOnScreen = () => watch((event, run) => {
  if (event.type !== "error") return event.type;
  const doc = run.area.querySelector("iframe").contentDocument;
  return [event.kind, shownErrors(doc, event.kind).length];
});

check("T-119", "Mermaid を保留", {}, async (t) => {
  const release = await t.hold("lib/mermaid/");
  const { seen, onEvent } = errorOnScreen();
  const run = t.show(await t.render({ source: twoDiagrams(BAD_FLOW, BAD_SEQUENCE), settings: OFF }), { onEvent });
  await held(t, "lib/mermaid/");
  await arrive(t, run, 1);
  await t.expectEvents(run, [error("plantuml", 15, "render-failed")], "保留中の通知");
  await release();
  await run.complete();
  await t.expectEvents(run, [
    error("plantuml", 15, "render-failed"), error("mermaid", 5, "render-failed"), COMPLETE,
  ], "保留を解いた後の通知");
  t.equal(seen, [["plantuml", 1], ["mermaid", 1], "complete"], "通知の時点の、画面のエラー");
});

check("T-119", "数式を保留", {}, async (t) => {
  const release = await t.hold("lib/katex/");
  const errors = [error("mermaid", 5, "render-failed"), error("plantuml", 15, "render-failed")];
  const { seen, onEvent } = errorOnScreen();
  const run = t.show(await t.render({ source: twoDiagrams(BAD_FLOW, BAD_SEQUENCE, ...MATH), settings: OFF }), { onEvent });
  await held(t, "lib/katex/");
  await arrive(t, run, 2);
  await t.expectEvents(run, errors, "保留中の通知", { anyOrder: true });
  const doc = t.fdoc();
  t.equal([shownErrors(doc, "mermaid").length, shownErrors(doc, "plantuml").length], [1, 1], "保留中の、画面のエラー");
  t.ok(!mathDrawn(doc), "保留中は、数式が描かれていない", mathDrawn(doc));

  await release();
  await run.complete();
  t.ok(mathDrawn(doc), "保留を解いた後の数式", doc.querySelector("#markdown").textContent);
  await t.expectEvents(run, [...errors, COMPLETE], "保留を解いた後の通知", { anyOrder: true });
  t.equal(run.events.at(-1).type, "complete", "最後の通知");
  t.equal(seen.slice(0, 2).sort(), [["mermaid", 1], ["plantuml", 1]], "通知の時点の、画面のエラー");

  await t.case("構文を直した文書", async () => {
    const next = await t.draw({ source: twoDiagrams(FLOW, SEQUENCE, ...MATH), settings: OFF });
    await t.expectEvents(next, [COMPLETE]);
    t.equal([diagrams(doc, "mermaid").length, diagrams(doc, "plantuml").length], [1, 1], "描かれた図の数");
  });
});

check("T-119", "正しい文書で Mermaid を保留", {}, async (t) => {
  const release = await t.hold("lib/mermaid/");
  const run = t.show(await t.render({ source: twoDiagrams(FLOW, SEQUENCE, ...MATH), settings: OFF }));
  const doc = await embedded(t, run);
  await held(t, "lib/mermaid/");
  await t.wait(() => diagrams(doc, "plantuml").length === 1 && mathDrawn(doc), "PlantUML の図と数式が表示される");
  t.equal(shownErrors(doc, "plantuml"), [], "PlantUML のエラーの表示");
  await t.expectEvents(run, [], "保留中の通知");
  await release();
  await run.complete();
  await t.expectEvents(run, [COMPLETE], "保留を解いた後の通知");
  t.equal(diagrams(doc, "mermaid").length, 1, "描かれた Mermaid の図の数");
});

// ---- T-120 次の描画を依頼すると、前の依頼の通知を止める ----

// 見出しが title で、5行目から Mermaid の図が始まる文書。
const oneDiagram = (title, flow) => lines(`# ${title}`, "", "図の前の段落です。", "", "```mermaid", ...flow, "```");
const DOC_A = oneDiagram("文書 A", BAD_FLOW);

// showHeldA は、Mermaid の部品を保留して、構文エラーのある文書 A を表示する。
async function showHeldA(t) {
  const release = await t.hold("lib/mermaid/");
  const run = t.show(await t.render({ source: DOC_A, settings: { ...OFF, theme: "light" } }));
  await embedded(t, run);
  await held(t, "lib/mermaid/");
  return { run, release };
}

// replaced は、次の依頼の本文が表示されてから保留を解き、2つの依頼の通知を確かめる。
async function replaced(t, first, release, request, expected) {
  const next = t.show(await t.render(request));
  await embedded(t, next);
  await release();
  await next.complete();
  await t.expectEvents(next, expected, "次の依頼の通知");
  await t.expectEvents(first, [], "前の依頼の通知", { quiet: false });
  return next;
}

check("T-120", "別の本文", {}, async (t) => {
  const { run, release } = await showHeldA(t);
  await replaced(t, run, release, { source: oneDiagram("文書 B", FLOW), settings: { ...OFF, theme: "light" } }, [COMPLETE]);
  shows(t, "文書 B");
  t.equal(diagrams(t.fdoc(), "mermaid").length, 1, "描かれた図の数");
});

check("T-120", "テーマだけを変える", {}, async (t) => {
  const { run, release } = await showHeldA(t);
  await replaced(t, run, release, { source: DOC_A, settings: { ...OFF, theme: "dark" } },
    [error("mermaid", 5, "render-failed"), COMPLETE]);
  t.equal(background(t.fdoc()), "#0d1117", "テーマを変えた後の背景");
});

check("T-120", "外部の画像の許可だけを変える", { envs: ["chrome"] }, async (t) => {
  const { run, release } = await showHeldA(t);
  const before = t.frame();
  await replaced(t, run, release, { source: DOC_A, settings: { ...OFF, theme: "light" }, allowExternalImages: true },
    [error("mermaid", 5, "render-failed"), COMPLETE]);
  t.ok(t.frame() !== before, "iframe が入れ替わっている（対照）", "同じ iframe");
});

check("T-120", "iframe の用意を待つ間に続けて依頼", { envs: ["chrome"] }, async (t) => {
  const body = (title, path) => lines(`# ${title}`, "", `![外部の画像](${t.external(path)})`);
  // 対照: 許可があれば、同じ記録で要求を見つけられる。
  await t.draw({ source: body("短い文書", "/img/40x30/allowed.png"), allowExternalImages: true });
  t.equal((await t.extRequests()).map((r) => r.path), ["/img/40x30/allowed.png"], "許可がある場合の要求（対照）");
  await t.call("ext.clear");

  const second = await t.render({ source: body("2つ目の文書", "/img/41x31/second.png") });
  const third = await t.render({ source: body("3つ目の文書", "/img/42x32/third.png") });
  const release = await t.hold("/frame.html");
  const skipped = t.show(second);
  const last = t.show(third);
  await held(t, "/frame.html");
  t.equal([skipped.events.length, last.events.length], [0, 0], "保留中の通知の数");
  await release();
  await last.complete();
  // 許可のない外部の画像は、読み込まずに通知する（D-24）。届くのは最後の依頼の通知だけである。
  await t.expectEvents(last, [error("image", 3, "external-not-allowed"), COMPLETE], "最後の依頼の通知");
  await t.expectEvents(skipped, [], "置き換えられた依頼の通知", { quiet: false });
  t.equal(await settled(t, skipped), { value: false }, "置き換えられた show の戻り値");
  t.equal(await settled(t, last), { value: true }, "最後の show の戻り値");
  shows(t, "3つ目の文書");
  t.equal((await t.extRequests()).map((r) => r.path), [], "外部の画像のサーバーへの要求");
});

// threeShows は、先に用意した3つの結果を、待たずに続けて show に渡す。
async function threeShows(t) {
  const results = [];
  for (const title of ["1つ目", "2つ目", "3つ目"]) results.push(await t.render({ source: `# ${title}\n\n本文です。` }));
  return results.map((result) => t.show(result));
}

async function onlyLast(t, runs) {
  await runs[2].complete();
  await t.expectEvents(runs[2], [COMPLETE], "3つ目の通知");
  await t.expectEvents(runs[0], [], "1つ目の通知", { quiet: false });
  await t.expectEvents(runs[1], [], "2つ目の通知", { quiet: false });
  shows(t, "3つ目");
}

check("T-120", "待たずに続けて3回呼ぶ", { envs: ["chrome"] }, async (t) => {
  await t.case("最初の描画", async () => onlyLast(t, await threeShows(t)));
  await t.case("文書 A の描画中", async () => {
    const { run, release } = await showHeldA(t);
    const runs = await threeShows(t);
    await embedded(t, runs[2]);
    await release();
    await onlyLast(t, runs);
    await t.expectEvents(run, [], "文書 A の通知", { quiet: false });
  });
});

check("T-120", "図を描いている途中", { envs: ["chrome"] }, async (t) => {
  const settings = OFF;
  // 先に部品を読み込んでおく。
  await t.draw({ source: oneDiagram("準備", FLOW), settings, allowExternalImages: true });
  const stuck = oneDiagram("文書 A", ["flowchart LR", `  A["<img src='${t.external("/hang/t120.png")}' width='40' height='30'/> 応答しない"] --> B`]);
  const first = t.show(await t.render({ source: stuck, settings, allowExternalImages: true }));
  await embedded(t, first);
  await t.wait(async () => (await t.extRequests()).some((r) => r.path === "/hang/t120.png"), "図の中の画像の要求が届く");

  const { seen, onEvent } = watch((event, run) => diagrams(run.area.querySelector("iframe").contentDocument, "mermaid").length);
  const next = t.show(await t.render({ source: oneDiagram("文書 B", FLOW), settings, allowExternalImages: true }), { onEvent });
  const done = await next.complete();
  t.ok(done.at <= 5000, "次の依頼の完了までの時間", done.at, "5000 ミリ秒以内");
  await t.expectEvents(next, [COMPLETE], "次の依頼の通知");
  t.equal(seen, [1], "完了の時点で、描かれている図の数");
  await t.expectEvents(first, [], "前の依頼の通知", { quiet: false });
  shows(t, "文書 B");
  await t.call("ext.cut");
});

// ---- T-121 表示領域を取り除くと、通知を止める ----

check("T-121", "表示領域を取り除く", {}, async (t) => {
  const request = {
    source: lines(
      "# 2つの図", // 1
      "",
      "```mermaid", // 3
      ...BAD_FLOW,
      "```",
      "",
      "```mermaid", // 8
      ...FLOW,
      "```",
    ),
    settings: OFF,
  };
  const release = await t.hold("lib/mermaid/");
  const run = t.show(await t.render(request));
  await embedded(t, run);
  await held(t, "lib/mermaid/");
  t.area.remove();
  await release();
  await t.expectEvents(run, [], "取り除いた後の通知");

  t.area = t.newArea();
  const again = await t.draw(request);
  await t.expectEvents(again, [error("mermaid", 3, "render-failed"), COMPLETE], "新しい表示領域の通知（対照）");
  t.equal(diagrams(t.fdoc(), "mermaid").length, 1, "描かれた図の数（対照）");
});

// ---- T-122 次の変換がエラーになっても、前の描画と通知を続ける ----

check("T-122", "変換のエラー", {}, async (t) => {
  const { run, release } = await showHeldA(t);
  let message = null;
  try {
    await t.render({ source: "# 次の文書", settings: OFF, baseDir: "relative/images" });
  } catch (e) {
    message = String(e);
  }
  t.need(message !== null, "相対パスの基準フォルダーで Render がエラーを返す", message, "エラー");
  shows(t, "文書 A", "エラーの後の本文");
  t.equal(run.events.length, 0, "保留を解く前の通知の数");
  await release();
  await run.complete();
  await t.expectEvents(run, [error("mermaid", 5, "render-failed"), COMPLETE], "前の依頼の通知");
  shows(t, "文書 A", "完了の後の本文");
});

check("T-122", "iframe を用意できない", { envs: ["chrome"] }, async (t) => {
  const { run, release } = await showHeldA(t);
  const before = t.frame();
  await t.notFound("/frame.html");
  const next = t.show(await t.render({ source: "# 次の文書", settings: OFF, allowExternalImages: true }));
  const state = await settled(t, next);
  t.ok(state.error !== undefined, "show が失敗（reject）する", state.value, "reject");
  const requests = await t.libRequests();
  t.ok(requests.some((r) => r.path.endsWith("/frame.html") && r.status === 404), "frame.html を 404 にした（対照）", requests);
  t.ok(t.frame() === before, "残っている iframe", "違う iframe", "前の本文の iframe");
  shows(t, "文書 A", "失敗した後の本文");
  await release();
  await run.complete();
  await t.expectEvents(run, [error("mermaid", 5, "render-failed"), COMPLETE], "前の依頼の通知");
  await t.expectEvents(next, [], "失敗した依頼の通知", { quiet: false });
  shows(t, "文書 A", "完了の後の本文");
});

// ---- T-123 次の本文に、1回で切り替わる ----

const nextFrame = () => new Promise((resolve) => requestAnimationFrame(resolve));

// look は、画面に見えているものを読む。表示されている iframe が1つでなければ、数だけを返す。
function look(area) {
  const frames = [...area.querySelectorAll("iframe")].filter(visible);
  if (frames.length !== 1) return { frames: frames.length };
  const doc = frames[0].contentDocument;
  const first = doc && doc.querySelector("#markdown :is(h1, h2, h3, h4, h5, h6)");
  return {
    frames: 1,
    title: first ? first.textContent.trim() : null,
    background: doc && doc.getElementById("viewer") ? background(doc) : null,
    size: first ? doc.defaultView.getComputedStyle(first).fontSize : null,
  };
}

// recordSwitch は、描画の間、requestAnimationFrame のたびに画面を記録する。
// states は、続けて同じだった記録をまとめたもの。wait は、最初の状態が show を呼んでから続いた時間。
async function recordSwitch(t, request) {
  const result = await t.render(request);
  const samples = [];
  let on = true;
  const tick = () => {
    if (!on) return;
    samples.push({ at: performance.now(), state: look(t.area) });
    requestAnimationFrame(tick);
  };
  requestAnimationFrame(tick);
  await nextFrame();
  await nextFrame();
  const start = performance.now();
  const run = t.show(result);
  await run.complete();
  await nextFrame();
  await nextFrame();
  on = false;
  const states = [];
  let wait = null;
  for (const { at, state } of samples) {
    if (states.length && JSON.stringify(states.at(-1)) === JSON.stringify(state)) continue;
    states.push(state);
    if (states.length === 2) wait = at - start;
  }
  return { states, wait, final: look(t.area) };
}

for (const motion of ["no-preference", "reduce"]) check("T-123", `切り替わりの記録（動きの設定 ${motion}）`, { envs: ["chrome"] }, async (t) => {
  await t.cdp("motion", { text: motion });
  t.need(matchMedia("(prefers-reduced-motion: reduce)").matches === (motion === "reduce"), "動きの設定が当たっている（対照）", motion);
  const settings = { ...OFF, theme: "dark" };
  const a = { source: "# 文書 A\n\nA の段落です。\n\n```js\nconst a = 1;\n```", settings };
  const b = { source: "# 文書 B\n\nB の段落です。\n\n- 項目", settings };
  // 見出しの大きさは、描画した後の値と比べる（T-123 の期待する結果）。
  const expected = (title, final) => ({ frames: 1, title, background: "#0d1117", size: final.size });
  await t.delay("/frame.html", 500);

  let shownA;
  await t.case("最初の描画", async () => {
    const { states, wait, final } = await recordSwitch(t, a);
    shownA = expected("文書 A", final);
    t.equal(final, shownA, "描画後の画面");
    t.equal(states, [{ frames: 0 }, shownA], "記録した画面の移り変わり");
    t.ok(wait >= 400, "本文が出るまでの時間（frame.html を遅らせた対照）", wait, "400 ミリ秒以上");
  });
  await t.case("同じ iframe", async () => {
    const { states, final } = await recordSwitch(t, b);
    t.equal(states, [shownA, expected("文書 B", final)], "記録した画面の移り変わり");
  });
  await t.case("同じ iframe で Light に変える", async () => {
    await t.draw(a);
    const { states, final } = await recordSwitch(t, { ...b, settings: { ...settings, theme: "light" } });
    t.equal(states, [shownA, { ...expected("文書 B", final), background: "#ffffff" }], "記録した画面の移り変わり");
  });
  await t.case("iframe の入れ替え", async () => {
    await t.draw(a);
    const before = t.frame();
    const { states, wait, final } = await recordSwitch(t, { ...b, allowExternalImages: true });
    t.equal(states, [shownA, expected("文書 B", final)], "記録した画面の移り変わり");
    t.ok(wait >= 400, "前の本文が続いた時間（frame.html を遅らせた対照）", wait, "400 ミリ秒以上");
    t.ok(t.frame() !== before, "iframe が入れ替わっている（対照）", "同じ iframe");
  });
});

// ---- T-130 図、数式、画像がない文書でも、完了を1回通知する ----

check("T-130", "待つもののない文書", {}, async (t) => {
  const body = () => watch((event, run) => {
    const frame = run.area.querySelector("iframe");
    return [event.type, visible(frame), frame.contentDocument.getElementById("markdown").textContent.replace(/\s+/g, " ").trim()];
  });
  await t.case("見出しと段落", async () => {
    const { seen, onEvent } = body();
    const run = await t.draw({ source: "# 見出しです\n\n段落です。" }, { onEvent });
    await t.expectEvents(run, [COMPLETE]);
    t.equal(seen, [["complete", true, "見出しです 段落です。"]], "完了の時点の本文");
    t.ok(visible(heading(t.fdoc(), "見出しです")), "見出しが見えている", "見えていない");
  });
  await t.case("空", async () => {
    const { seen, onEvent } = body();
    const run = await t.draw({ source: "" }, { onEvent });
    await t.expectEvents(run, [COMPLETE]);
    t.equal(seen, [["complete", true, ""]], "完了の時点の本文");
  });
});

// ---- T-131 応答しない画像やフォントがあっても、3秒で完了を通知する ----

function within(t, event, from, to, label) {
  t.ok(event.at >= from && event.at <= to, label, event.at, `${from}〜${to} ミリ秒`);
}

check("T-131", "応答しない画像", {}, async (t) => {
  await t.call("file.png", { path: "base/ready.png", width: 37, height: 21, seed: "ready" });
  const draw = (source, options) => t.draw({ source, settings: OFF, allowExternalImages: true }, options);
  await draw("# 準備\n\n別の文書です。");

  const ready = () => watch((event, run) => images(run.area.querySelector("iframe").contentDocument)
    .map(size).filter((s) => s.shown && s.width === 37 && s.height === 21).length);
  const first = ready();
  const run = await draw(lines("# 画像", "", `![応答しない画像](${t.external("/hang/t131.png")})`, "", "![読める画像](ready.png)"), { onEvent: first.onEvent });
  within(t, run.events.at(-1), 3000, 4000, "完了までの時間");
  t.equal(first.seen, [1], "完了の時点で表示されている、読める画像の数");
  t.equal((await t.extRequests()).map((r) => r.path), ["/hang/t131.png"], "応答しない画像の要求（対照）");
  await t.call("ext.cut");
  const doc = t.fdoc();
  await t.wait(() => placeholders(doc).length > 0, "通信を切った画像が枠になる");
  t.equal(placeholders(doc), ["応答しない画像"], "画像の枠");
  await t.expectEvents(run, [COMPLETE], "通信を切った後までの通知");

  await t.case("応答しない画像を除く（対照）", async () => {
    const second = ready();
    const quick = await draw(lines("# 画像", "", "![読める画像](ready.png)"), { onEvent: second.onEvent });
    within(t, quick.events.at(-1), 0, 1000, "完了までの時間");
    t.equal(second.seen, [1], "完了の時点で表示されている、読める画像の数");
  });
});

check("T-131", "完了の前に、3秒を過ぎて失敗した画像", { envs: ["chrome"] }, async (t) => {
  await t.draw({ source: "# 準備\n\n別の文書です。", settings: OFF, allowExternalImages: true });
  const release = await t.hold("lib/mermaid/");
  const { seen, onEvent } = watch((event, run) => diagrams(run.area.querySelector("iframe").contentDocument, "mermaid").length);
  const source = lines("# 画像と図", "", `![応答しない画像](${t.external("/hang/t131-late.png")})`, "", "```mermaid", ...FLOW, "```");
  const run = t.show(await t.render({ source, settings: OFF, allowExternalImages: true }), { onEvent });
  const doc = await embedded(t, run);
  await held(t, "lib/mermaid/");
  const end = performance.now() + 4000; // 組み込みから4秒後（3秒の上限を過ぎた時点）まで待つ
  await t.wait(() => performance.now() >= end, "組み込みから4秒が過ぎる");
  t.equal(placeholders(doc), [], "通信を切る前の枠");
  await t.call("ext.cut");
  await t.wait(() => placeholders(doc).length > 0, "通信を切った画像が枠になる");
  t.equal(placeholders(doc), ["応答しない画像"], "画像の枠");
  t.equal(run.events, [], "保留を解く前の通知");
  await release();
  await run.complete();
  await t.expectEvents(run, [COMPLETE]);
  t.equal(seen, [1], "完了の時点で、描かれている図の数");
});

check("T-131", "応答しない数式のフォント", { envs: ["chrome"] }, async (t) => {
  const release = await t.hold("lib/katex/fonts/");
  const draw = (formula) => t.draw({ source: `# 数式\n\n数式は $${formula}$ です。`, settings: OFF });
  await draw("a + b");
  await held(t, "lib/katex/fonts/");

  const run = await draw("c + d");
  within(t, run.events.at(-1), 3000, 4000, "完了までの時間");
  const doc = t.fdoc();
  t.ok(mathDrawn(doc), "数式が描かれている", doc.getElementById("markdown").textContent);
  await t.expectEvents(run, [COMPLETE]);

  await release();
  await doc.fonts.ready;
  const quick = await draw("a + d");
  within(t, quick.events.at(-1), 0, 1000, "フォントが届いた後の、完了までの時間（対照）");
});

// ---- T-132 終わらない Mermaid の図を、10秒で打ち切る ----

check("T-132", "応答しない画像を含む図", {}, async (t) => {
  const label = (path) => `  A["<img src='${t.external(path)}' width='40' height='30'/> 画像"] --> B`;
  const twoCharts = (path) => lines(
    "# 2つの図", // 1
    "",
    "1つ目の図の前の段落です。",
    "",
    "```mermaid", // 5
    "flowchart LR",
    label(path),
    "```",
    "",
    "```mermaid", // 10
    ...FLOW,
    "```",
  );
  const draw = (path) => t.draw({ source: twoCharts(path), settings: OFF, allowExternalImages: true });

  // 対照。iframe と Mermaid の用意も兼ねる。
  const control = await draw("/img/40x30/t132.png");
  await t.expectEvents(control, [COMPLETE], "応答する画像の場合の通知（対照）", { quiet: false });
  t.equal(diagrams(t.fdoc(), "mermaid").length, 2, "描かれた図の数（対照）");

  const run = await draw("/hang/t132.png");
  await t.expectEvents(run, [error("mermaid", 5, "timeout"), COMPLETE]);
  for (const event of run.events) within(t, event, 10000, 12000, `${event.type} までの時間`);
  const [first, second] = blocks(t.fdoc(), "mermaid");
  t.equal(errorText(first, "mermaid"), "Mermaid rendering did not complete.", "1つ目の図のエラーの文");
  t.equal(run.events[0].message, "Mermaid rendering did not complete.", "通知の message");
  t.equal(source(first), lines("flowchart LR", label("/hang/t132.png")), "1つ目の図の元のコード");
  t.ok(diagram(second), "2つ目の図が描かれている", second.textContent);
  await t.call("ext.cut");
});

// ---- T-133 応答しない PlantUML の処理系を打ち切る ----

check("T-133", "何もしない処理系", { envs: ["chrome"] }, async (t) => {
  await t.replace("lib/plantuml/plantuml.js", "export function render() {}\n");
  // PlantUML の図は含めない。含めると、この描画でも打ち切りを待つ。
  await t.draw({ source: "# 準備\n\n数式は $a$ です。", settings: OFF });

  const request = {
    source: lines(
      "# 図と数式", // 1
      "",
      "図の前の段落です。",
      "",
      "```plantuml", // 5
      ...SEQUENCE,
      "```",
      "",
      "数式は $a + b$ です。",
    ),
    settings: OFF,
  };
  const run = t.show(await t.render(request));
  const doc = await embedded(t, run);
  await t.wait(() => mathDrawn(doc), "数式が表示される");
  t.equal(run.events, [], "数式が表示された時点の通知");
  const done = await run.complete();
  within(t, done, 20000, 24000, "完了までの時間");
  await t.expectEvents(run, [error("plantuml", 5, "timeout"), COMPLETE]);
  const [block] = blocks(doc, "plantuml");
  t.equal(errorText(block, "plantuml"), "PlantUML rendering did not complete.", "図のエラーの文");
  t.equal(run.events[0].message, "PlantUML rendering did not complete.", "通知の message");
  t.equal(source(block), lines(...SEQUENCE), "図の元のコード");
});
