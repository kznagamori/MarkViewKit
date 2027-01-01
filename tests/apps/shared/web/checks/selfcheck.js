// selfcheck.js — テストの実行環境そのものの確認（仕様書の ID ではない）。生成ライブラリを使わない。
import { check } from "./registry.js";

check("T-00", "配信と記録", { envs: ["chrome"] }, async (t) => {
  await t.call("file.png", { path: "base/probe.png", width: 3, height: 2, seed: "1" });
  t.ok(t.info.base, "基準フォルダー", t.info.base);

  // 生成ライブラリの配信の場所では、差し替え、404、保留ができる。
  const url = "/__markview/harness-probe.js";
  await t.replace("harness-probe.js", "export const x = 1;");
  t.equal((await import(url)).x, 1, "差し替え");
  await t.call("lib.clear");
  await t.notFound("harness-probe.js");
  t.equal((await fetch(url)).status, 404, "404");
  await t.call("lib.clear");
  await t.replace("harness-probe2.js", "ok");
  const release = await t.hold("harness-probe2.js");
  let arrived = false;
  const response = fetch("/__markview/harness-probe2.js").then((r) => { arrived = true; return r; });
  await t.sleep(300);
  t.ok(!arrived, "保留の間は届かない", arrived);
  await release();
  await response;
  t.ok(arrived, "解除すると届く", arrived);
});

check("T-00", "外部の画像のサーバー", { envs: ["chrome"] }, async (t) => {
  const img = new Image();
  img.src = t.external("/img/40x30/a.png");
  await img.decode();
  t.equal([img.naturalWidth, img.naturalHeight], [40, 30], "画像の大きさ");
  t.equal((await t.extRequests()).map((r) => r.path), ["/img/40x30/a.png"], "要求の記録");
  const network = await t.cdp("network");
  t.ok(network.some((n) => n.url === img.src && n.received && n.status === 200), "CDP の通信の記録", network);
});

check("T-00", "本物の入力", { envs: ["chrome"] }, async (t) => {
  const seen = [];
  t.area.style.background = "#123456";
  t.area.addEventListener("click", (e) => seen.push(["click", e.isTrusted, e.ctrlKey]));
  document.addEventListener("keydown", (e) => seen.push(["key", e.key, e.ctrlKey]));
  await t.cdp("click", { x: 50, y: 50 });
  await t.cdp("click", { x: 50, y: 50, modifiers: 2 });
  await t.cdp("key", { key: "a", code: "KeyA", keyCode: 65, text: "a" });
  t.equal(seen, [["click", true, false], ["click", true, true], ["key", "a", false]], "届いたイベント");
  t.equal(await t.cdp("pixels", { points: [{ x: 50, y: 50 }] }), ["#123456"], "画面の色");
  t.equal(await t.cdp("eval", { text: "[1 + 1, document.title]" }), [2, document.title], "式の実行");
  t.equal((await t.cdp("targets")).length, 1, "画面の数");
  window.open("/?blank=1");
  await t.wait(async () => (await t.cdp("targets")).length === 2, "開いた画面が一覧に出る");
  await t.cdp("closeOthers");
  await t.wait(async () => (await t.cdp("targets")).length === 1, "開いた画面が閉じる");
});

// 広告を止めるソフトなどが、画面にスクリプトを加えることがある。加わると、通信の記録（T-112、T-144）や、
// window の名前の一覧（T-140）が変わり、生成ライブラリの結果と見分けられない。
check("T-00", "ほかのソフトが画面を変えない", { envs: ["chrome"] }, async (t) => {
  await t.sleep(300);
  const urls = (await t.cdp("network")).map((n) => n.url).filter((url) => !url.startsWith(location.origin) && !url.startsWith("data:"));
  t.equal(urls, [], "検証用の画面のほかへの通信");
  t.equal([...document.scripts].map((s) => s.src), [`${location.origin}/main.js`], "画面のスクリプト");
});
