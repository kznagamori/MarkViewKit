// host.js — 利用アプリの画面への影響（T-140〜T-142）と、表示領域の変更など（T-160〜T-162）の確認。
// 仕様は system-interaction.md の「利用アプリの画面への影響」と「表示領域の変更と、そのほかの操作」。
import { check } from "./registry.js";
import { background, color, diagrams, link, scrollTop } from "../dom.js";
import { ENTER, fence, paragraphs, pointOf, pressOn, textHolder, until, watchPages } from "./links.js";

const DOWN = { key: "ArrowDown", code: "ArrowDown", keyCode: 40 };
const KEY_A = { key: "a", code: "KeyA", keyCode: 65, text: "a" };

// el は、検証用の画面に置く部品を作る。
const el = (name, props = {}, ...children) => {
  const e = Object.assign(document.createElement(name), props);
  e.append(...children);
  return e;
};

// iframes は、利用アプリの画面にある iframe を返す。
const iframes = () => [...document.querySelectorAll("iframe")];

// ---- T-140 ----

// looks は、部品とその中の要素の、すべての計算後の書式、位置、大きさを読む。
function looks(parts) {
  const all = {};
  for (const part of parts) {
    for (const [i, e] of [part, ...part.querySelectorAll("*")].entries()) {
      const style = getComputedStyle(e);
      const box = e.getBoundingClientRect();
      const values = { "位置と大きさ": [box.left, box.top, box.width, box.height].join(" ") };
      for (const name of style) values[name] = style.getPropertyValue(name);
      all[`${part.localName} ${i} ${e.localName}`] = values;
    }
  }
  return all;
}

// changes は、looks の2つの結果の違いを、[要素, 書式, 前, 後] の一覧にする。
function changes(before, after) {
  const list = [];
  for (const key of new Set([...Object.keys(before), ...Object.keys(after)])) {
    const [a, b] = [before[key] || {}, after[key] || {}];
    for (const name of new Set([...Object.keys(a), ...Object.keys(b)])) if (a[name] !== b[name]) list.push([key, name, a[name], b[name]]);
  }
  return list;
}

const pageState = () => ({
  title: document.title, url: location.href, scroll: [window.scrollX, window.scrollY],
  sheets: document.styleSheets.length, adopted: (document.adoptedStyleSheets || []).length,
});
// 番号の名前は、iframe があるとブラウザが加えるので除く。
const windowNames = () => Object.getOwnPropertyNames(window).filter((name) => !/^\d+$/.test(name)).sort();

check("T-140", "表示領域の外の部品", {}, async (t) => {
  let pressed = 0;
  const button = el("button", { type: "button", textContent: "利用アプリのボタン" });
  button.addEventListener("click", () => { pressed += 1; });
  const input = el("input", { type: "text" });
  const table = el("table", {},
    el("thead", {}, el("tr", {}, el("th", { textContent: "名前" }), el("th", { textContent: "値" }))),
    el("tbody", {}, el("tr", {}, el("td", { textContent: "りんご" }), el("td", { textContent: "100" }))));
  const parts = [
    el("h1", { textContent: "利用アプリの見出し" }), button, el("a", { href: "https://example.com/", textContent: "利用アプリのリンク" }), table, input,
  ];
  t.area.before(...parts);
  t.area.after(el("div", { style: "height:2000px" })); // 画面をスクロールできるようにする
  window.scrollTo(0, 30);

  // 変換だけを先に済ませる。markview.js は、最初の show まで読み込まれない。
  const results = [];
  for (const name of ["diagrams.md", "math.md", "gfm.md"]) {
    for (const gitHubView of ["on", "off"]) {
      results.push([`${name} ${gitHubView}`, await t.render({ source: await t.doc(name), settings: { theme: "dark", gitHubView } })]);
    }
  }
  t.need((await t.libRequests()).length === 0, "比べる前に、markview.js を読み込んでいない", (await t.libRequests()).length, 0);
  const before = { looks: looks(parts), page: pageState(), names: windowNames() };
  t.need(before.page.scroll[1] === 30, "画面がスクロールしている", before.page.scroll, [0, 30]);
  t.need(Object.values(before.looks).every((v) => Object.keys(v).length > 100), "すべての書式を読めている", Object.keys(before.looks).length);

  for (const [i, [name, result]] of results.entries()) {
    const last = i === results.length - 1;
    if (last) input.focus({ preventScroll: true });
    const run = t.show(result);
    await run.complete();
    t.equal(run.errors(), [], `${name}: エラーの通知`);
    t.equal(background(t.fdoc()), "#0d1117", `${name}: 表示領域は Dark で描かれている`);
    if (last) {
      t.ok(document.activeElement === input, "描画しても、フォーカスが入力欄に残る", document.activeElement && document.activeElement.localName);
      input.blur();
    }
  }
  await t.sleep(300); // 完了の後に加えられるものも見つける

  t.equal(changes(before.looks, looks(parts)), [], "部品の計算後の書式、位置、大きさが変わらない");
  t.equal(pageState(), before.page, "タイトル、URL、スクロールの位置、スタイルシートの数が変わらない");
  const names = windowNames();
  t.equal({ added: names.filter((n) => !before.names.includes(n)), removed: before.names.filter((n) => !names.includes(n)) },
    { added: [], removed: [] }, "window にある名前が変わらない");

  await pressOn(t, button);
  await until(t, () => pressed > 0);
  t.equal(pressed, 1, "ボタンの処理が1回呼ばれる");
  if (t.env === "chrome") {
    await pressOn(t, input);
    await t.cdp("key", KEY_A);
  } else {
    input.focus();
    document.execCommand("insertText", false, "a");
  }
  await until(t, () => input.value !== "");
  t.equal(input.value, "a", "入力欄に文字が入る");
  input.blur();
  input.value = "";

  // 対照: 同じ比べ方で、加えた書式が見つかる。
  const style = el("style", { textContent: "h1 { color: red }" });
  document.head.append(style);
  const found = changes(before.looks, looks(parts));
  t.ok(found.some(([key, name, , value]) => key === "h1 0 h1" && name === "color" && value === "rgb(255, 0, 0)"), "加えた書式の違いが見つかる（対照）", found);
  t.equal(pageState().sheets, before.page.sheets + 1, "加えたスタイルシートが数に入る（対照）");
  style.remove();
  window.mvkProbe = 1;
  t.ok(windowNames().includes("mvkProbe") && !before.names.includes("mvkProbe"), "加えたグローバル変数が見つかる（対照）", windowNames().length);
  delete window.mvkProbe;
});

// ---- T-141 ----

check("T-141", "Light の画面の中の Dark", {}, async (t) => {
  Object.assign(t.area.style, { margin: "40px", width: "600px", height: "400px" });
  const note = el("p", { textContent: "利用アプリの文章です。" });
  t.area.after(note);
  const box = t.area.getBoundingClientRect();
  const corners = (d) => [[box.left + d, box.top + d], [box.right - d, box.top + d], [box.left + d, box.bottom - d], [box.right - d, box.bottom - d]]
    .map(([x, y]) => ({ x: Math.floor(x), y: Math.floor(y) }));
  const inside = corners(3);
  const outside = corners(-5);
  const outer = () => ({ html: color(document.documentElement, "backgroundColor"), body: color(document.body, "backgroundColor"), text: color(note) });
  const chrome = t.env === "chrome";
  const pixels = (points) => t.cdp("pixels", { points });

  const before = outer();
  t.need(before.body === "#ffffff", "利用アプリの画面は Light である", before.body, "#ffffff");
  const white = ["#ffffff", "#ffffff", "#ffffff", "#ffffff"];
  if (chrome) {
    t.equal(await pixels(inside), white, "描く前の、表示領域の内側の色（対照）");
    t.equal(await pixels(outside), white, "描く前の、表示領域の外側の色");
  }

  const run = await t.draw({ source: "短い本文です。\n", settings: { theme: "dark" } });
  const doc = t.fdoc();
  const viewer = doc.getElementById("viewer");
  t.need(viewer.scrollHeight <= viewer.clientHeight, "本文は、表示領域より短い", [viewer.scrollHeight, viewer.clientHeight]);
  if (chrome) {
    const dark = ["#0d1117", "#0d1117", "#0d1117", "#0d1117"];
    t.equal(await pixels(inside), dark, "表示領域の四隅の内側の色");
    t.equal(await pixels(outside), white, "表示領域の外の色は元のままである");
  } else {
    t.equal(background(doc), "#0d1117", "表示領域の計算後の背景の色");
    const rect = (r) => [r.left, r.top, r.width, r.height].map(Math.round);
    t.equal(rect(t.frame().getBoundingClientRect()), rect(box), "iframe の位置と大きさが、表示領域と一致する");
    const inner = viewer.getBoundingClientRect();
    t.equal(rect(inner), [0, 0, Math.round(box.width), Math.round(box.height)], "背景を塗る要素が、iframe いっぱいに広がる");
  }
  t.equal(outer(), before, "利用アプリの画面の、計算後の色は変わらない");
  t.equal(run.errors(), [], "エラーの通知");
});

// ---- T-142 ----

// listenKeys は、利用アプリの document に届いたキーのイベントを記録する。prevent を真にすると、keydown の既定の動作を止める。
function listenKeys() {
  const keys = { seen: [], prevent: false };
  const record = (e) => {
    keys.seen.push({ type: e.type, key: e.key, code: e.code, ctrlKey: e.ctrlKey });
    if (keys.prevent && e.type === "keydown") e.preventDefault();
  };
  document.addEventListener("keydown", record);
  document.addEventListener("keyup", record);
  return keys;
}

// both は、キーを1回押して離したときに届くはずの記録を返す。
const both = (key, code, ctrlKey = false) => ["keydown", "keyup"].map((type) => ({ type, key, code, ctrlKey }));

const KEYS_DOC = `本文の最初の段落です。\n\n[サイト](https://example.com)\n\n${paragraphs("本文", 40)}\n`;

check("T-142", "本物のキー", { envs: ["chrome"] }, async (t) => {
  const input = el("input", { type: "text" });
  t.area.before(input);
  const run = await t.draw({ source: KEYS_DOC, settings: { theme: "light" } });
  const doc = t.fdoc();
  const keys = listenKeys();
  const type = async (key, prevent) => {
    Object.assign(keys, { seen: [], prevent });
    await t.cdp("key", key);
    await until(t, () => keys.seen.some((e) => e.type === "keyup"));
  };
  await pressOn(t, textHolder(doc, "本文の最初の段落です。"));
  t.need(document.activeElement === t.frame(), "本文を押すと、本文にフォーカスが移る", document.activeElement.localName, "iframe");

  await t.case("Ctrl+S", async () => {
    // ブラウザの保存の画面を開かないように、ショートカットを持つ利用アプリと同じく、既定の動作を止める。
    await type({ key: "s", code: "KeyS", keyCode: 83, modifiers: 2 }, true);
    t.equal(keys.seen, both("s", "KeyS", true), "keydown と keyup が1回ずつ届く");
  });
  await t.case("下矢印。preventDefault() を呼ぶ", async () => {
    const before = scrollTop(doc);
    await type(DOWN, true);
    await t.sleep(1000); // スクロールする場合（次の行）に動き始める時間を過ぎるまで待つ
    t.equal(keys.seen, both("ArrowDown", "ArrowDown"), "keydown が1回届く");
    t.equal(scrollTop(doc), before, "スクロールの位置が変わらない");
  });
  await t.case("下矢印。既定の動作を止めない", async () => {
    const before = scrollTop(doc);
    await type(DOWN, false);
    await until(t, () => scrollTop(doc) > before);
    t.equal(keys.seen, both("ArrowDown", "ArrowDown"), "keydown が1回届く");
    t.ok(scrollTop(doc) > before, "本文が下にスクロールする", [before, scrollTop(doc)]);
  });
  await t.case("リンクにフォーカスがあるときの Enter", async () => {
    const target = link(doc, "サイト");
    target.focus();
    t.need(doc.activeElement === target && document.activeElement === t.frame(), "リンクにフォーカスがある", doc.activeElement.localName);
    await type(ENTER, true);
    t.equal(keys.seen, both("Enter", "Enter"), "keydown が1回届く");
    await t.expectEvents(run, [{ type: "complete" }], "preventDefault() を呼ぶと、onLink は呼ばれない");
    await type(ENTER, false);
    await until(t, () => run.events.length > 1);
    await t.expectEvents(run, [{ type: "complete" }, { type: "link", href: "https://example.com" }], "止めなければ、onLink が呼ばれる（対照）");
  });
  await t.case("表示領域の外の入力欄", async () => {
    await pressOn(t, input);
    await type(KEY_A, false);
    await t.sleep(300);
    t.equal(keys.seen, both("a", "KeyA"), "keydown が1回だけ届く");
    t.equal(input.value, "a", "入力欄に文字が入る");
  });
});

check("T-142", "作ったキーのイベント", { envs: ["app"] }, async (t) => {
  const input = el("input", { type: "text" });
  t.area.before(input);
  const run = await t.draw({ source: KEYS_DOC, settings: { theme: "light" } });
  const doc = t.fdoc();
  const keys = listenKeys();
  // send は、target でキーのイベントを作って送り、keydown の defaultPrevented を返す。
  const send = (target, key, prevent) => {
    Object.assign(keys, { seen: [], prevent });
    const view = target.ownerDocument.defaultView;
    const [down, up] = ["keydown", "keyup"].map((type) => new view.KeyboardEvent(type, { ...key, view, bubbles: true, cancelable: true }));
    target.dispatchEvent(down);
    target.dispatchEvent(up);
    return down.defaultPrevented;
  };
  const text = textHolder(doc, "本文の最初の段落です。");
  const anchor = link(doc, "サイト");
  const rows = [
    ["Ctrl+S", text, { key: "s", code: "KeyS", keyCode: 83, ctrlKey: true }, false, both("s", "KeyS", true)],
    ["下矢印。既定の動作を止めない", text, DOWN, false, both("ArrowDown", "ArrowDown")],
    ["下矢印。preventDefault() を呼ぶ", text, DOWN, true, both("ArrowDown", "ArrowDown")],
    ["リンクでの Enter。preventDefault() を呼ぶ", anchor, { key: "Enter", code: "Enter", keyCode: 13 }, true, both("Enter", "Enter")],
    ["表示領域の外の入力欄", input, { key: "a", code: "KeyA", keyCode: 65 }, false, both("a", "KeyA")],
  ];
  for (const [name, target, key, prevent, want] of rows) {
    await t.case(name, async () => {
      if (target !== text) target.focus();
      const prevented = send(target, key, prevent);
      await until(t, () => keys.seen.length >= 2);
      await t.sleep(100); // 2回目が遅れて届く場合も見つける
      t.equal(keys.seen, want, "document に1回ずつ届く");
      t.equal(prevented, prevent, "送ったイベントの defaultPrevented は、利用アプリが止めた場合だけ true になる");
    });
  }
  await t.expectEvents(run, [{ type: "complete" }], "onLink は呼ばれない");
});

// ---- T-160 ----

check("T-160", "別の表示領域に描画する", { envs: ["chrome"] }, async (t) => {
  const a = t.area;
  a.style.height = "350px";
  const b = t.newArea({ height: 350 });
  const first = { source: `最初の文書です。\n\n途中の段落です。\n\n${fence("mermaid", "flowchart TD", "  A[開始 --> B")}\n`, settings: { theme: "light" } };
  const errorAt5 = [{ type: "error", kind: "mermaid", line: 5, code: "render-failed" }, { type: "complete" }];
  const onlyIn = (area, text) => {
    t.equal(iframes().map((f) => area.contains(f)), [true], "画面の中の iframe は、この表示領域の1つだけである");
    t.ok(t.fdoc(area).getElementById("markdown").textContent.includes(text), "本文が表示される", t.fdoc(area).body.textContent.slice(0, 200), text);
  };

  const release = await t.hold("/lib/mermaid/");
  const runA = t.show(await t.render(first), { area: a });
  t.equal(await runA.shown, true, "A の show の戻り値");
  onlyIn(a, "最初の文書です。");
  await t.wait(async () => (await t.libRequests()).some((r) => r.held), "Mermaid の部品の要求が保留される");

  await t.case("別の表示領域 B に描画する", async () => {
    const run = t.show(await t.render({
      source: `次の文書です。\n\n${fence("mermaid", "flowchart TD", "  C[開始] --> D[終わり]")}\n`, settings: { theme: "light" },
    }), { area: b });
    t.equal(await run.shown, true, "B の show の戻り値");
    onlyIn(b, "次の文書です。");
    await release();
    await run.complete();
    await t.expectEvents(run, [{ type: "complete" }], "B の通知");
    t.equal(runA.events, [], "A の id の通知");
    t.equal(diagrams(t.fdoc(b), "mermaid").length, 1, "B の図の数");
  });
  await t.case("A に、もう一度描画する", async () => {
    const run = await t.draw(first, { area: a });
    onlyIn(a, "最初の文書です。");
    await t.expectEvents(run, errorAt5);
  });
  await t.case("A を外して元の場所に戻し、同じ文書を描画する", async () => {
    a.remove();
    t.equal(iframes().length, 0, "外した後の、画面の中の iframe の数");
    b.before(a);
    const run = await t.draw(first, { area: a });
    onlyIn(a, "最初の文書です。");
    await t.expectEvents(run, errorAt5);
  });
  t.equal(runA.events, [], "最初の依頼の通知は、最後まで届かない");
});

// ---- T-161 ----

check("T-161", "描画し直した後のフォーカス", { envs: ["chrome"] }, async (t) => {
  const input = el("input", { type: "text" });
  t.area.before(input);
  const keys = listenKeys();
  const request = (allowExternalImages) => ({ source: `押す段落です。\n\n${paragraphs("本文", 40)}\n`, settings: { theme: "light" }, allowExternalImages });
  const keydowns = () => keys.seen.filter((e) => e.type === "keydown").map((e) => e.key);

  for (const swap of [false, true]) {
    for (const place of ["本文", "入力欄"]) {
      await t.case(`${swap ? "iframe が入れ替わる" : "同じ iframe"} / ${place}`, async () => {
        input.blur();
        await t.draw(request(false));
        const old = t.frame();
        await pressOn(t, place === "本文" ? textHolder(t.fdoc(), "押す段落です。") : input);
        t.need(document.activeElement === (place === "本文" ? old : input), "押した場所にフォーカスがある", document.activeElement.localName);

        await t.draw(request(swap));
        const frame = t.frame();
        const doc = t.fdoc();
        t.equal(frame === old, !swap, "iframe が同じか");
        t.need(scrollTop(doc) === 0, "描画し直した直後は、先頭にある", scrollTop(doc), 0);
        keys.seen = [];
        await t.cdp("key", DOWN);
        if (place === "本文") {
          await until(t, () => scrollTop(doc) > 0);
          t.ok(scrollTop(doc) > 0, "本文が下にスクロールする", scrollTop(doc));
          await t.sleep(300);
          t.equal(keydowns(), ["ArrowDown"], "利用アプリの document に keydown が1回届く");
        } else {
          t.ok(document.activeElement === input, "フォーカスが入力欄に残る", document.activeElement.localName);
          await t.sleep(1000);
          t.equal(scrollTop(doc), 0, "本文はスクロールしない");
          t.equal(keydowns(), ["ArrowDown"], "キーは入力欄に届いている（対照）");
        }
      });
    }
  }
});

// ---- T-162 ----

// listenDrop は、view に届いた dragover と drop を記録する。defaultPrevented は、伝わり終わった後に読む。
function listenDrop(view) {
  const events = [];
  for (const type of ["dragover", "drop"]) view.addEventListener(type, (e) => events.push(e), true);
  return events;
}

check("T-162", "ファイルのドロップ", { envs: ["chrome"] }, async (t) => {
  t.area.style.height = "300px";
  const run = await t.draw({ source: "ドロップする本文です。\n\n次の段落です。\n", settings: { theme: "light" } });
  const doc = t.fdoc();
  const pages = watchPages(t);
  const body = doc.getElementById("markdown").innerHTML;
  const path = "base/images/a.png";

  const events = listenDrop(doc.defaultView);
  await t.cdp("drop", { ...pointOf(t, textHolder(doc, "ドロップする本文です。")), path });
  await until(t, () => events.some((e) => e.type === "drop"));
  await t.expectEvents(run, [{ type: "complete" }], "onLink は呼ばれない");
  const of = (list, type) => list.filter((e) => e.type === type).map((e) => e.defaultPrevented);
  t.ok(of(events, "dragover").length > 0 && of(events, "dragover").every(Boolean), "dragover が届き、defaultPrevented が true である", of(events, "dragover"));
  t.equal(of(events, "drop"), [true], "drop が届き、defaultPrevented が true である");
  await pages("ドロップの後");
  t.equal(doc.getElementById("markdown").innerHTML, body, "本文の表示が変わらない");

  // 対照: 生成ライブラリを使わない iframe では、画像が新しいページで開く。最後に行う。
  const plain = el("iframe", { srcdoc: "<p>生成ライブラリを使わない iframe です。</p>", style: "display:block;width:800px;height:200px;border:0" });
  const loaded = new Promise((resolve) => plain.addEventListener("load", resolve, { once: true }));
  t.area.after(plain);
  await loaded;
  const others = listenDrop(plain.contentWindow);
  const box = plain.getBoundingClientRect();
  await t.cdp("drop", { x: box.left + 100, y: box.top + 100, path });
  // 開いた直後は URL が空のことがあるため、画像の URL になるまで待つ。
  const opened = await until(t, async () => (await t.cdp("targets")).some((url) => url.endsWith("/a.png")), 10000);
  const targets = await t.cdp("targets");
  t.ok(opened && targets.length === 2, "対照では、画像が新しいページで開く", targets);
  t.ok(of(others, "dragover").length > 0 && of(others, "dragover").every((v) => v === false), "対照では、dragover の defaultPrevented が false である", of(others, "dragover"));
  t.equal(of(others, "drop"), [], "対照では、drop は届かない");
  await t.cdp("closeOthers");
  await t.wait(async () => (await t.cdp("targets")).length === 1, "開いたページが閉じる");
});
