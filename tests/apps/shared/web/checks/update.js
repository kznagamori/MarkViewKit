// update.js — 更新の組（e2e.md の「同期から取り込みまでの流れ」）。
//
// 画面の操作で update.md を描画し、画面から読んだ値を結果に書く。期待する値は版によって違うので、
// 合否は tests/apptest/flow_test.go（T-170 と T-171）が決める。値を書けなければ失敗になる。
import { check } from "./registry.js";
import { diagrams, visible } from "/dom.js";

const byId = (id) => document.getElementById(id);

// look は、文字の書式のうち、インラインコードと普通の文字で違うものを返す。
function look(element) {
  const style = element.ownerDocument.defaultView.getComputedStyle(element);
  return {
    font: style.fontFamily, size: parseFloat(style.fontSize), background: style.backgroundColor,
    padding: [style.paddingTop, style.paddingRight, style.paddingBottom, style.paddingLeft].join(" "),
  };
}

// formatOf は、<tt> で囲んだ「文字」の書式を、普通の段落「段落です。」と比べて見分ける。
function formatOf(doc) {
  const paragraphs = [...doc.querySelectorAll("#markdown p")].filter((p) => !p.closest(".code-block"));
  const normal = paragraphs.filter((p) => p.textContent.trim() === "段落です。");
  const target = paragraphs.filter((p) => p.textContent.trim() === "文字");
  if (normal.length !== 1 || target.length !== 1) throw new Error(`update.md の段落が見つからない: ${paragraphs.map((p) => p.textContent)}`);
  let inner = target[0];
  while (inner.firstElementChild) inner = inner.firstElementChild;
  const a = look(normal[0]);
  const b = look(inner);
  const clear = (c) => c === "transparent" || c === "rgba(0, 0, 0, 0)";
  const ratio = b.size / a.size;
  if (b.font === a.font && ratio === 1 && clear(b.background) && b.padding === a.padding) return "plain";
  if (b.font !== a.font && Math.abs(ratio - 0.85) < 0.02 && !clear(b.background) && b.padding !== a.padding) return "inline-code";
  return `unknown: ${JSON.stringify({ normal: a, tt: b })}`;
}

check("T-171", "更新した版の表示", { envs: ["app"], groups: ["update"], page: "app" }, async (t) => {
  const rows = () => [...document.querySelectorAll("#log .log-row")].map((row) => {
    const text = (name) => row.querySelector(`.${name}`).textContent;
    return { id: text("log-id"), kind: text("log-kind"), body: text("log-body") };
  });
  t.need(rows().length === 0 && byId("doc").value === "", "起動した直後の画面", [rows(), byId("doc").value], "未選択で、通知の記録は空");

  const select = byId("doc");
  t.need([...select.options].some((o) => o.value === "update.md"), "一覧に update.md がある", select.textContent);
  select.value = "update.md";
  select.dispatchEvent(new Event("input", { bubbles: true }));
  select.dispatchEvent(new Event("change", { bubbles: true }));
  await t.wait(() => rows().some((r) => r.kind === "完了" || r.kind === "変換の失敗"), "完了の行");
  await t.sleep(1000); // 余分な行が加わらないかを見る
  const seen = rows();
  t.need(seen.some((r) => r.kind === "完了"), "描画が完了する", seen);

  const doc = t.frame(byId("view")).contentDocument;
  const values = {
    tt: formatOf(doc),
    diagrams: Object.fromEntries(["mermaid", "plantuml", "wavedrom"].map((kind) => [kind, diagrams(doc, kind).length])),
    math: [...doc.querySelectorAll("#markdown :is(.math-inline, .math-block)")].filter((e) => visible(e.querySelector(".katex"))).length,
    rows: seen,
  };

  t.need(visible(byId("about")) && !byId("about").disabled, "「About」を押せる");
  byId("about").click();
  await t.wait(() => byId("about-dialog"), "About が開く");
  const text = (id) => byId(id).textContent;
  values.about = {
    appVersion: text("about-app").split(" ").at(-1),
    author: text("about-author"), repositoryURL: text("about-repository"), license: text("about-license"),
    version: text("about-version"), upstreamVersion: text("about-upstream"), thirdPartyLicenses: byId("about-licenses").value,
  };
  t.extra = values;
});
