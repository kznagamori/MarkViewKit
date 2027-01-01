// perf.js — 描画時間（T-151）。開発者の Windows 11 の確認用アプリだけで測る。
//
// 測る項目ごとに部分を分ける（画面を読み直す）。同じ文書を6回描画し、1回目は記録だけにして、
// 続く5回の中央値を目標と比べる（Q-85、Q-102）。すべての値は extra に書き、tests/apptest/ が結果に残す。
import { check } from "./registry.js";
import { blocks, diagram, images, size, visible } from "/dom.js";

const KB = 1000;

const SEQUENCE = "```plantuml\n@startuml\nAlice -> Bob: こんにちは\nBob --> Alice: はい\n@enduml\n```\n";
const CLASS = "```plantuml\n@startuml\nclass Animal {\n  +name: String\n}\nclass Dog\nAnimal <|-- Dog\n@enduml\n```\n";

// 文書の、大きさ（約 10% の幅を認める）と部品の数（NF-08 の表）。標準文書と図表入り文書の数は仕様の値、
// 大規模文書の見出しとコードブロックの数は仕様に定めがないので、画像だけを文書の記載と比べる。
const STANDARD = { headings: 50, codes: 30, images: 5, mermaid: 0, plantuml: 0, math: 0 };
const DOCS = {
  "standard.md": { bytes: 100 * KB, parts: STANDARD },
  "mixed.md": { bytes: 100 * KB, parts: { ...STANDARD, mermaid: 2, plantuml: 2, math: 10 } },
  "large.md": { bytes: 1000 * KB, parts: { mermaid: 0, plantuml: 0, math: 0 } },
};

// written は、文書に書かれた部品を、行の形で数える。
function written(source) {
  const count = (pattern) => [...source.matchAll(pattern)].length;
  const fences = [...source.matchAll(/^```(\S+)$/gm)].map((m) => m[1]);
  const kind = (name) => fences.filter((f) => f === name).length;
  return {
    headings: count(/^#{1,6} /gm), images: count(/^!\[[^\]]*\]\([^)]*\)$/gm), math: count(/^\$\$$/gm) / 2,
    mermaid: kind("mermaid"), plantuml: kind("plantuml"), codes: fences.length - kind("mermaid") - kind("plantuml"),
  };
}

// shown は、画面に表示された部品を数える。
function shown(doc) {
  const drawn = (kind) => blocks(doc, kind).filter(diagram).length;
  return {
    images: images(doc).filter((img) => size(img).shown && img.naturalWidth > 0).length,
    math: [...doc.querySelectorAll("#markdown div.math-block")].filter((e) => e.querySelector(".katex") && visible(e)).length,
    mermaid: drawn("mermaid"), plantuml: drawn("plantuml"),
  };
}

// lastShown は、kind の図が count 個とも表示された時刻を返す。表示を見落とさないように、要素の変化のたびに調べる。
function lastShown(t, doc, kind, count) {
  return new Promise((resolve, reject) => {
    const view = doc.defaultView;
    const look = () => {
      if (doc.querySelectorAll(`#markdown .${kind}-rendered`).length < count) return false;
      if (blocks(doc, kind).filter(diagram).length < count) return false;
      resolve(performance.now());
      return true;
    };
    if (look()) return;
    const observer = new view.MutationObserver(() => {
      if (!look()) return;
      observer.disconnect();
      clearTimeout(timer);
    });
    const timer = setTimeout(() => {
      observer.disconnect();
      reject(new Error(`${kind} の図が表示されない: ${blocks(doc, kind).filter(diagram).length} / ${count}`));
    }, 30000);
    observer.observe(doc, { subtree: true, childList: true, attributes: true, attributeFilter: ["class", "style", "hidden"] });
  });
}

// 測る区間。どれも { value, run } を返す。
const INTERVALS = {
  // Render の開始から終了まで。Go の側で測る。
  render: async (t, request) => {
    const result = await t.render(request);
    const value = await t.platform.renderTime();
    const run = t.show(result);
    await run.complete();
    return { value, run };
  },
  // 画面側が Render を求めてから onComplete まで。
  complete: async (t, request) => {
    const start = performance.now();
    const run = t.show(await t.render(request));
    const complete = await run.complete();
    return { value: run.startedAt + complete.at - start, run };
  },
  // show の Promise が終わってから、最後の図が表示されるまで。
  diagram: (kind, count) => async (t, request) => {
    const run = t.show(await t.render(request));
    await run.shown;
    const start = performance.now();
    const end = await lastShown(t, t.fdoc(), kind, count);
    await run.complete();
    return { value: end - start, run };
  },
};

function measure(name, file, target, interval) {
  check("T-151", name, { envs: ["app"], groups: ["perf"] }, async (t) => {
    const source = DOCS[file] ? await t.doc(file) : file;
    const parts = written(source);
    if (DOCS[file]) {
      const bytes = new TextEncoder().encode(source).length;
      const { bytes: want, parts: expected } = DOCS[file];
      t.need(bytes >= want * 0.9 && bytes <= want * 1.1, "文書の大きさ（バイト）", bytes, `約 ${want}`);
      const same = t.equal(Object.fromEntries(Object.keys(expected).map((k) => [k, parts[k]])), expected, "文書の部品の数");
      t.need(same && parts.images > 0, "測れる文書である", parts);
    }
    const expected = { images: parts.images, math: parts.math, mermaid: parts.mermaid, plantuml: parts.plantuml };
    const values = [];
    for (let i = 1; i <= 6; i += 1) {
      const { value, run } = await interval(t, { source, settings: { theme: "light" } });
      await t.expectEvents(run, [{ type: "complete" }], `${i}回目の通知`);
      t.equal(shown(t.fdoc()), expected, `${i}回目の、表示された画像、数式、図の数`);
      t.need(Number.isFinite(value) && value >= 0, `${i}回目の値`, value, "0 以上");
      values.push(Math.round(value * 100) / 100);
    }
    const median = values.slice(1).sort((a, b) => a - b)[2];
    t.extra = { name, target, values, median };
    t.ok(median <= target, "2回目から6回目の中央値（ミリ秒）", `${median}（${values.join("、")}）`, `${target} 以内`);
  });
}

measure("HTML への変換", "standard.md", 50, INTERVALS.render);
measure("描画依頼から描画完了まで", "standard.md", 300, INTERVALS.complete);
measure("大規模文書の表示", "large.md", 2000, INTERVALS.complete);
measure("Mermaid 図の描画", "mixed.md", 1500, INTERVALS.diagram("mermaid", 2));
measure("PlantUML 図（Graphviz を使わない）", SEQUENCE, 100, INTERVALS.diagram("plantuml", 1));
measure("PlantUML 図（Graphviz を使う）", CLASS, 1000, INTERVALS.diagram("plantuml", 1));
