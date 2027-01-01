// runner.js — 確認を実行し、結果を記録する。
//
// Chrome:  /?run=<番号> を開くと、その番号の確認を1つ実行し、結果を window.mvkResult に置く。
//          /?run=list を開くと、一覧を window.mvkResult に置く。
// アプリ:  組の確認を、画面を読み直しながら順に実行し、Go に結果を渡す。

import { select } from "/checks/registry.js";
import "/checks/all.js";
import { describe, equal } from "/equal.js";

// 1回の描画を待つ時間の上限（system.md の「テストを作るときの決まり」）。
const RENDER_TIMEOUT = 30000;
// 「届かない」ことを確かめるために、記録を続ける時間。
const QUIET = 1000;

export const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

class CheckError extends Error {}

// Context は、確認に渡す t。
export class Context {
  constructor(platform, info) {
    this.platform = platform;
    this.info = info;
    this.env = info.kind === "chrome" ? "chrome" : "app";
    this.os = info.os;
    this.steps = [];
    this.failed = 0;
    this.names = [];
    this.runs = [];
    this.area = null;
    this.extra = undefined;
  }

  // ---- 結果の記録 ----

  // case は、表の1行などのまとまりを実行する。失敗しても、次のまとまりに進む。
  async case(name, run) {
    this.names.push(name);
    const before = this.failed;
    try {
      await run();
    } catch (e) {
      if (!(e instanceof CheckError)) this.#record(false, "例外", String((e && e.stack) || e), "例外が起きない");
    } finally {
      this.names.pop();
    }
    return this.failed === before;
  }

  #record(ok, label, actual, expected) {
    const step = { ok, name: [...this.names, label].join(" / ") };
    if (!ok) Object.assign(step, { actual: describe(actual), expected: describe(expected) });
    this.steps.push(step);
    if (!ok) this.failed += 1;
    return ok;
  }

  // equal は、値を構造で比べる。失敗しても続ける。
  equal(actual, expected, label) {
    return this.#record(equal(actual, expected), label, actual, expected);
  }

  // ok は、条件を確かめる。actual には、失敗したときに表示する実際の値を渡す。
  ok(condition, label, actual, expected = "条件を満たす") {
    return this.#record(Boolean(condition), label, actual, expected);
  }

  // need は、満たさなければ、そのまとまりを止める条件に使う（準備と対照）。
  need(condition, label, actual, expected = "条件を満たす") {
    if (!this.#record(Boolean(condition), label, actual, expected)) throw new CheckError(label);
  }

  fail(label, actual = "", expected = "") {
    this.#record(false, label, actual, expected);
    throw new CheckError(label);
  }

  // ---- 待つ ----

  sleep(ms) {
    return sleep(ms);
  }

  // wait は、get が真の値を返すまで待ち、その値を返す。上限を過ぎたら失敗にする。
  async wait(get, label, timeout = RENDER_TIMEOUT) {
    const end = performance.now() + timeout;
    for (;;) {
      const value = await get();
      if (value) return value;
      if (performance.now() > end) this.fail(`待ち時間の上限: ${label}`, value, `${timeout} ミリ秒以内`);
      await sleep(20);
    }
  }

  // ---- 文書と描画 ----

  call(method, params = {}) {
    return this.platform.call(method, params);
  }

  // doc は、検証用の文書を、{{external}} などを置き換えて返す。
  doc(name) {
    return this.call("doc", { name });
  }

  // render は、利用アプリと同じ方法で Go の Render を呼ぶ。エラーなら reject する。
  // 基準フォルダーを省略すると、検証用の文書のフォルダーにする。なしにするときは "" を渡す。
  render(request) {
    const { source, settings = {}, baseDir = this.info.base, allowOutsideImages = false, allowExternalImages = false, ...rest } = request;
    if (Object.keys(rest).length || typeof source !== "string") throw new Error(`依頼の指定が正しくない: ${Object.keys(rest)}`);
    return this.platform.render({ source, settings: settingsOf(settings), baseDir, allowOutsideImages, allowExternalImages });
  }

  // newArea は、表示領域を作って画面に加える。
  newArea({ width = 800, height = 600, parent = document.body } = {}) {
    const area = document.createElement("div");
    area.className = "mvk-test-area";
    area.style.cssText = `position:relative;width:${width}px;height:${height}px;`;
    parent.append(area);
    return area;
  }

  // show は、用意した結果を show に渡し、通知を記録する Run を返す。
  // options: area（既定は t.area）、keepScroll、onEvent(event)（通知の中で行う処理）
  show(result, { area = this.area, keepScroll, onEvent } = {}) {
    const run = new Run(this, result, area);
    this.runs.push(run);
    run.start({ keepScroll, onEvent });
    return run;
  }

  // draw は、変換して表示し、完了の通知まで待つ。
  async draw(request, options = {}) {
    const run = this.show(await this.render(request), options);
    await run.complete();
    return run;
  }

  // frame は、表示領域の iframe を返す。1つでなければ失敗にする。
  frame(area = this.area) {
    const frames = area.querySelectorAll("iframe");
    this.need(frames.length === 1, "表示領域の iframe の数", frames.length, 1);
    return frames[0];
  }

  // fdoc は、表示領域の iframe の document を返す。
  fdoc(area = this.area) {
    return this.frame(area).contentDocument;
  }

  // expectEvents は、通知の件数、順序、内容と、id を比べる。expected の各項目は、書いたキーだけを比べる。
  //   { type: "error", kind, line, code, message }、{ type: "complete" }、{ type: "link", href }、{ type: "missing", href }
  // 余分な通知がないことは、1秒待ってから確かめる（quiet: false なら待たない）。
  async expectEvents(run, expected, label = "通知", { quiet = true, anyOrder = false } = {}) {
    if (quiet) await sleep(QUIET);
    const actual = run.events.map(({ at, ...rest }) => rest);
    this.equal(run.events.map((e) => e.id), run.events.map(() => run.result.id), `${label}の id`);
    const key = (e) => JSON.stringify([e.type, e.kind, e.line, e.code, e.href]);
    const sort = (list) => (anyOrder ? [...list].sort((a, b) => (key(a) < key(b) ? -1 : 1)) : list);
    const want = sort(expected);
    const got = sort(actual).map((e, i) => Object.fromEntries(Object.keys(want[i] || e).map((k) => [k, e[k]])));
    return this.equal(got, want, label);
  }

  // ---- 生成ライブラリの配信 ----

  // hold は、URL のパスに match を含む応答を止める。戻り値の関数を呼ぶと送る。
  async hold(match) {
    const id = `hold-${match}-${this.steps.length}-${performance.now()}`;
    await this.call("lib.add", { id, match, action: "hold" });
    return () => this.call("lib.release", { name: id });
  }

  notFound(match) {
    return this.#rule(match, { action: "notfound" });
  }

  delay(match, delayMs) {
    return this.#rule(match, { action: "delay", delayMs });
  }

  replace(match, body, contentType = "text/javascript; charset=utf-8") {
    return this.#rule(match, { action: "replace", body, contentType });
  }

  async #rule(match, rule) {
    const id = `${rule.action}-${match}`;
    await this.call("lib.add", { id, match, ...rule });
    return () => this.call("lib.release", { name: id });
  }

  // libRequests は、生成ライブラリの配信に届いた要求を返す。[{path, query, status, held}]
  libRequests() {
    return this.call("lib.requests");
  }

  // ---- 外部の画像のサーバー ----

  // external は、文書に書く URL を返す。例: t.external("/img/40x30/a.png")
  external(path) {
    return this.info.external + path;
  }

  // extRequests は、外部の画像のサーバーに届いた要求のうち、文書に書いたホスト名のものを返す。
  // [{time, host, path}]。t.call("ext.clear") で記録を消し、t.call("ext.cut") で応答しない通信を切る。
  extRequests() {
    return this.call("ext.requests");
  }

  // ---- 本物の入力（Chrome だけ） ----

  // cdp は、chromedp で本物のマウスとキーの操作などを行う。action は tests/browser/cdp.go を参照する。
  cdp(action, params = {}) {
    return this.call("cdp", { action, ...params });
  }
}

// settingsOf は、画面側の小文字の名前を、Go の Settings の項目名に直す。
export function settingsOf(s) {
  const names = {
    theme: "Theme", gitHubView: "GitHubView", mermaidStyle: "MermaidStyle", mermaidColor: "MermaidColor",
    plantumlStyle: "PlantUMLStyle", plantumlColor: "PlantUMLColor", wavedromStyle: "WaveDromStyle", frontMatter: "FrontMatter",
  };
  return Object.fromEntries(Object.entries(s).map(([k, v]) => {
    if (!names[k]) throw new Error(`知らない設定: ${k}`);
    return [names[k], v];
  }));
}

// loadMarkview は、最初の show のときに markview.js を読み込む。待ちを1つにまとめ、頼んだ順に show を呼ばせる。
// 読み込む間に import() を何度も呼ぶと、待ちが逆の順に終わることがある。
let markview = null;
const loadMarkview = () => (markview ??= import("/__markview/markview.js"));

// Run は、show の1回の呼び出しと、届いた通知の記録。
export class Run {
  constructor(t, result, area) {
    this.t = t;
    this.result = result;
    this.area = area;
    this.events = []; // { type, at（show を呼ぶ直前からのミリ秒）, id, … } を届いた順に持つ
    this.shown = null; // show の戻り値の Promise
  }

  start({ keepScroll, onEvent }) {
    const receive = (type) => (e) => {
      const event = { type, at: performance.now() - this.startedAt, ...e };
      this.events.push(event);
      if (onEvent) onEvent(event, this);
    };
    const options = {
      onError: receive("error"), onComplete: receive("complete"), onLink: receive("link"), onMissingAnchor: receive("missing"),
    };
    if (keepScroll !== undefined) options.keepScroll = keepScroll;
    this.shown = (async () => {
      const { show } = await loadMarkview();
      this.startedAt = performance.now();
      return show(this.area, this.result, options);
    })();
    // 結果を見ない場合に、画面のエラーにしない。見る側には、同じ Promise で失敗が伝わる。
    this.shown.catch(() => {});
  }

  // complete は、完了の通知を待ち、その通知を返す。show が失敗した場合は、すぐに失敗にする。
  async complete(timeout = RENDER_TIMEOUT) {
    let error = null;
    this.shown.catch((e) => { error = e || new Error("show が失敗した"); });
    return this.t.wait(() => {
      if (error) throw error;
      return this.events.find((e) => e.type === "complete");
    }, "完了の通知", timeout);
  }

  errors() {
    return this.events.filter((e) => e.type === "error");
  }
}

// openPage は、表示領域が1つある検証用の画面を作る。
export async function openPage(platform, info) {
  document.body.className = "mvk-test";
  const t = new Context(platform, info);
  t.area = t.newArea();
  return t;
}

async function runCheck(platform, info, c) {
  let t;
  if (c.page === "app") {
    const { mount } = await import("/app.js");
    t = new Context(platform, info);
    await mount(platform, info);
  } else {
    t = await openPage(platform, info);
  }
  await platform.call("lib.clear");
  const start = performance.now();
  await t.case(`${c.id} ${c.part}`, () => c.run(t));
  await platform.call("lib.clear");
  if (!t.steps.length) t.steps.push({ ok: false, name: "確かめたことが1つもない", actual: "0", expected: "1 以上" });
  return {
    id: c.id, part: c.part, ok: t.steps.every((s) => s.ok), ms: Math.round(performance.now() - start), steps: t.steps, extra: t.extra,
  };
}

export async function run(platform, info, query) {
  const list = select(info);
  if (info.kind === "chrome") {
    const which = query.get("run");
    if (which === "list") {
      window.mvkResult = { ok: true, list: list.map(({ id, part }) => ({ id, part })) };
      return;
    }
    window.mvkResult = await runCheck(platform, info, list[Number(which)]);
    return;
  }

  // アプリ: 1つ実行するごとに画面を読み直す。
  const index = await platform.call("selftest.index");
  if (index < list.length) {
    let result;
    try {
      result = await runCheck(platform, info, list[index]);
    } catch (e) {
      const c = list[index];
      result = { id: c.id, part: c.part, ok: false, steps: [{ ok: false, name: "準備", actual: String((e && e.stack) || e), expected: "例外が起きない" }] };
    }
    if (!result.ok) sessionStorage.setItem("mvk-failed", "1");
    if (result.extra !== undefined) sessionStorage.setItem("mvk-extra", JSON.stringify(result.extra));
    await platform.call("selftest.report", result);
    location.reload();
    return;
  }
  const extra = sessionStorage.getItem("mvk-extra");
  // 更新の組は値を書くだけで、合否は tests/ のプログラムが決める（Q-109）。
  const ok = list.length > 0 && (info.group === "update" ? extra !== null : sessionStorage.getItem("mvk-failed") === null);
  await platform.call("selftest.finish", { ok, webview: navigator.userAgent, extra: extra === null ? undefined : JSON.parse(extra) });
}
