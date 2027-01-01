// frame.js — iframe の中の入口。本文を組み込み、図と数式を描き、エラーと完了を知らせる（D-28〜D-34）。

import { wrapRawCode } from "./js/copy.js";
import {
  decorateAlerts, decorateHeadings, initFoldTriangle, initItemMarker, markBrokenImages, markItemHeads, markTails, wrapListPre,
} from "./js/decorate.js";
import { applyFrontMatter } from "./js/frontmatter.js";
import { applyGitHubLinks } from "./js/githublinks.js";
import { applyGitHubMath } from "./js/githubmath.js";
import { imagesSettled } from "./js/imagewait.js";
import { drawDiagrams, drawMath, startDrawing } from "./js/lazy.js";
import { initLinkRing } from "./js/linkring.js";
import { initMedia, numberImages, wrapImages } from "./js/media.js";
import { applyPictureTheme } from "./js/picturetheme.js";
import { isErrorDiagram, usesTheme } from "./js/pumlstyle.js";
import { applyScroll, holdUntil, releaseHold } from "./js/readpos.js";
import { isOwnRef, ownFrontMatter, ownSource } from "./js/refs.js";
import { state } from "./js/state.js";
import { S } from "./js/strings.js";
import { imageUnit, withoutTransitions } from "./js/util.js";

const DIAGRAMS = ["mermaid", "plantuml", "wavedrom"];
const MATH = ":is(.math-inline, .math-block):not([data-as-text])";
const MATH_ERROR_COLOR = "var(--danger-fg)"; // lazy.js が KaTeX に渡す、エラーの色
const WAIT_MS = 3000; // 数式のフォントを待つ時間と、画像の失敗を通知する時間の上限

const app = document.getElementById("app");
const viewer = document.getElementById("viewer");
const markdown = document.getElementById("markdown");

// 今の依頼 { notify, startedAt, imageLines, completed }。なければ null。違う依頼の通知は送らない。
let current = null;

// ---- 通知の列（D-32、D-33） ----

let queue = [];
let sending = false;

// enqueue は、依頼の通知を列に入れる。完了は最後に入れるので、その後のエラーは捨てる。
function enqueue(request, type, event = {}) {
  if (!request || request !== current || request.completed) return;
  request.completed = type === "complete";
  queue.push({ request, type, event });
  if (!sending) {
    sending = true;
    setTimeout(send);
  }
}

// send は、列の先頭を1件だけ送る。残りは別のタスクで送る。利用アプリの関数の中で次の依頼が来てもよい。
function send() {
  const item = queue.shift();
  sending = queue.length > 0;
  if (sending) setTimeout(send);
  if (item && item.request === current) item.request.notify(item.type, item.event);
}

const report = (request, kind, line, code, message) => enqueue(request, "error", { kind, line, code, message });

// lineOf は、Render が要素に付けた開始行番号を返す（D-23）。鍵が合わなければ 0。
function lineOf(element) {
  const [key, line] = (element.getAttribute("data-mvk-line") || "").split(":");
  return key === state.doc.refKey && /^[1-9]\d*$/.test(line) ? Number(line) : 0;
}

// inHiddenBody は、要素が、隠れている TOML の Front Matter の本文の中にあるかを返す。
function inHiddenBody(element) {
  const box = ownFrontMatter(markdown);
  const body = box && box.querySelector(":scope > .front-matter-body");
  return Boolean(body && body.hidden && body.contains(element));
}

// ---- エラーの検出（D-32） ----

// onDiagram は、終わった図にエラーがあれば知らせる。
function onDiagram(block) {
  const kind = DIAGRAMS.find((name) => isOwnRef(block, name));
  if (!kind) return;
  const shown = block.querySelector(`:scope > .${kind}-error`);
  if (shown) {
    report(current, kind, lineOf(block), diagramCode(block, kind, shown.textContent), shown.textContent);
    return;
  }
  const svg = kind === "plantuml" ? block.querySelector(".plantuml-rendered svg") : null;
  if (svg && isErrorDiagram(svg.textContent)) report(current, kind, lineOf(block), "render-failed", errorDiagramText(svg));
}

// diagramCode は、エラーの文を表示した図の code を決める。
function diagramCode(block, kind, text) {
  if (block.dataset.pumlError === "include") return "render-failed";
  if (!state.lazy[kind]) return "load-failed";
  if (kind === "mermaid") return state.mermaidRun.failure || "render-failed";
  if (kind === "plantuml" && !window.PLANTUML_THEMES && usesTheme((ownSource(block) ?? "").split("\n"))) return "load-failed";
  return kind === "plantuml" && text === S.pumlFailed ? "timeout" : "render-failed";
}

// errorDiagramText は、PlantUML のエラー図から、行番号と最後の行の文を取り出す。
function errorDiagramText(svg) {
  const texts = [...svg.querySelectorAll("text")].map((text) => text.textContent.replaceAll("\u00a0", " ").trim()).filter(Boolean);
  const line = /\(line (\d+)\)/.exec(svg.textContent.replaceAll("\u00a0", " "))[1]; // isErrorDiagram が、この形を確かめている
  return `line ${line}: ${texts.at(-1)}`;
}

// onImage は、読めなかった画像を知らせる。組み込みから3秒を過ぎたものと、隠れているものは知らせない。
function onImage(index, span) {
  if (!current || performance.now() - current.startedAt > WAIT_MS || inHiddenBody(span)) return;
  report(current, "image", current.imageLines[index], "image-unreadable", "The image could not be read.");
}

// reportFrontMatter は、Front Matter のエラーの行が表示されていれば知らせる。
function reportFrontMatter(request) {
  const box = ownFrontMatter(markdown);
  const shown = box && box.querySelector(":scope > :is(.front-matter-error, .front-matter-alias):not([hidden])");
  if (shown) report(request, "frontmatter", 1, "front-matter-unreadable", shown.textContent);
}

// collectMath は、描く前の数式と、元の式を控える。独立した数式かは、lazy.js の isDisplayMath と同じ決め方にする。
function collectMath() {
  return [...markdown.querySelectorAll(MATH)].filter((element) => !inHiddenBody(element)).map((element) => {
    const { display } = element.dataset;
    const block = display === "default" ? !state.gitHubView : display === "block" || element.classList.contains("math-block");
    return { element, tex: element.textContent, block, line: lineOf(element) };
  });
}

// reportMath は、描けなかった数式を知らせる。
function reportMath(request, formulas) {
  for (const formula of formulas) {
    const message = state.lazy.katex ? mathError(formula) : "The math renderer could not be loaded.";
    if (message) report(request, "math", formula.line, state.lazy.katex ? "render-failed" : "load-failed", message);
  }
}

// mathError は、数式のエラーの文を返す。エラーがなければ空文字。
// KaTeX は、読めない命令を例外にせず、エラーの色を指定して描く。計算後の色は GitHub view で変わるので、指定を調べる。
function mathError({ element, tex, block }) {
  const failed = element.querySelector(".katex-error");
  if (failed) return failed.title.replace(/^ParseError: /, "");
  if (!element.querySelector(".katex")) return "The math could not be rendered.";
  if (!element.querySelector(`[style*="${MATH_ERROR_COLOR}"], [mathcolor="${MATH_ERROR_COLOR}"]`)) return "";
  try {
    window.katex.renderToString(tex, { displayMode: block, throwOnError: true, errorColor: MATH_ERROR_COLOR, trust: false });
  } catch (error) {
    return error.message;
  }
  return "Unsupported or disallowed command.";
}

// ---- 本文の組み込み（D-29） ----

// applySettings は、今回の設定を #app の属性と state に書く。
function applySettings({ settings, refKey, platform }) {
  app.dataset.theme = settings.theme;
  app.dataset.platform = platform;
  if (settings.gitHubView) app.dataset.view = "github";
  else delete app.dataset.view;
  Object.assign(state, {
    doc: { kind: "markdown", refKey },
    theme: settings.theme,
    gitHubView: settings.gitHubView,
    mermaidTheme: settings.mermaidStyle,
    mermaidColor: settings.mermaidColor,
    plantumlTheme: settings.plantumlStyle,
    plantumlColor: settings.plantumlColor,
    wavedromTheme: settings.wavedromStyle,
    frontMatter: settings.frontMatter,
  });
}

// drawFormulas は、数式を描き、エラーを知らせ、フォントが届くのを3秒まで待つ。
async function drawFormulas(request, formulas) {
  await drawMath(markdown).catch(() => {});
  reportMath(request, formulas);
  void markdown.offsetHeight; // 組むとフォントの読み込みが始まる。その前に読んだ ready は、待たずに済む
  await Promise.race([document.fonts.ready, new Promise((resolve) => setTimeout(resolve, WAIT_MS))]);
}

// leave は、今の依頼を打ち切り（D-34）、見ていた位置を返す。位置は、保とうとしていたものがあれば、それを優先する。
function leave() {
  current = null;
  queue = [];
  startDrawing(); // 残りの図を描かせない
  state.mermaidRun.abort.abort(); // 描いている途中の Mermaid の図をやめる
  const held = releaseHold();
  return { scrollTop: viewer.scrollTop, ...(held && held.target) };
}

// embed は、本文を1つのタスクで組み込み、図と数式の描画を始める。順序は、同期元の renderDocument に合わせる。
function embed({ html, view }, { keepScroll, place, notify }) {
  const own = leave();
  const previous = place || own;
  const request = { notify, startedAt: performance.now(), imageLines: [], completed: false };
  current = request;
  state.mermaidRun.abort = new AbortController();
  applySettings(view);

  markdown.innerHTML = html; // Render がサニタイズした HTML
  markdown.classList.add("is-markdown");
  applyFrontMatter(markdown);
  applyGitHubLinks(markdown);
  const hasMath = applyGitHubMath(markdown) || view.needsMath;
  applyPictureTheme(markdown, state.theme);

  wrapRawCode(markdown);
  decorateAlerts(markdown);
  decorateHeadings(markdown);
  wrapListPre(markdown);
  markTails(markdown);
  markItemHeads(markdown);

  const images = numberImages(markdown);
  request.imageLines = images.map((img) => lineOf(img) || lineOf(imageUnit(img)));
  markBrokenImages(markdown);
  wrapImages(images);

  for (const { kind, line, code, message } of view.errors || []) report(request, kind, line, code, message);
  reportFrontMatter(request);

  const jobs = [drawDiagrams(markdown, view.needsMermaid)];
  if (hasMath) jobs.push(drawFormulas(request, collectMath()));
  const loading = imagesSettled(markdown);
  if (loading) jobs.push(loading);
  const done = Promise.allSettled(jobs);
  done.then(() => enqueue(request, "complete"));

  const moves = hasMath || loading || view.needsMermaid || view.needsPlantUML || view.needsWaveDrom;
  holdUntil(moves ? done : null);
  applyScroll({ mode: keepScroll ? "keep" : "top" }, previous);
}

// ---- 起動 ----

initFoldTriangle();
initItemMarker();
initLinkRing(markdown);
initMedia(markdown, { onDiagram, onImage });

// markview.js が呼ぶ関数。iframe の load の時点でこれがあれば、用意ができている。初期化に失敗した場合は置かない。
//
//   leave()   今の依頼を打ち切り、見ていた位置（中身は、ここだけが知る）を返す
//   embed(result, { keepScroll, place, notify })
//             本文を組み込む。keepScroll が真なら、place（前の iframe の leave の戻り値）か、なければ今の位置を保つ。
//             notify(type, event) は、通知のたびに別のタスクで呼ぶ。type は "error" か "complete"、event は id を除いた中身
//   focus()   #viewer にフォーカスを移す
window.markviewFrame = {
  leave,
  // 色の変化を遅らせない。「動きを減らす」設定では、同期元の CSS が、すべての変化を1フレーム遅らせるためである
  embed: (result, options) => withoutTransitions(() => embed(result, options)),
  focus: () => viewer.focus({ preventScroll: true }),
};
