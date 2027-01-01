// e2e.js — 文書を読む人の流れ（docs/specs/testing/e2e-auto.md の T-163〜T-169）。
//
// 画面の部品（app.js の id と class）と本文のリンクだけを操作し、表示領域と「通知の記録」を読む。
// Render や show は直接呼ばない。手順は、前の手順の状態を引き継ぐ。
import { check } from "./registry.js";
import {
  background, blocks, color, diagram, diagramColors, frontMatter, heading, link, press, scrollTop, source, topOf, visible,
} from "/dom.js";

const KINDS = ["mermaid", "plantuml", "wavedrom"];
const LIGHT = "#ffffff";
const DARK = "#0d1117";
const SETTINGS = ["theme", "github-view", "mermaid-style", "mermaid-color", "plantuml-style", "plantuml-color", "wavedrom-style", "front-matter"];

// 文書ごとの、題名と、最後の段落の始まり。
const DOCS = {
  "gfm.md": ["GFM の見本", "最後の段落です。"],
  "diagrams.md": ["図の見本", "最後の段落です。"],
  "all.md": ["すべての記法", "最後の段落です。"],
  "links.md": ["リンクの見本", "概要の40番目の段落です。"],
  "images.md": ["画像の見本", "最後の段落です。"],
  "errors.md": ["エラーの見本", "取り込みの後の段落です。"],
  "large.md": ["大規模文書", "段落 499-"],
};

const byId = (id) => document.getElementById(id);
const sized = (e) => {
  const box = e.getBoundingClientRect();
  return visible(e) && box.width > 0 && box.height > 0;
};

// App は、確認用アプリの画面を、利用者と同じ入口から操作する。
class App {
  constructor(t) {
    this.t = t;
    this.seen = 0; // 確かめ終えた行の数
    this.id = null; // 表示中の本文の識別子（先頭の4文字）
  }

  // ---- 操作 ----

  // part は、押すか変えられる部品を返す。見えないか disabled なら失敗にする。
  part(id) {
    const e = byId(id);
    this.t.need(e && sized(e) && !e.disabled, `部品を操作できる: ${id}`, e ? `disabled=${e.disabled}、見える=${sized(e)}` : "ない");
    return e;
  }

  #change(e, value) {
    e.value = value;
    e.dispatchEvent(new Event("input", { bubbles: true }));
    e.dispatchEvent(new Event("change", { bubbles: true }));
  }

  // choose は、一覧から、画面に見える名前で選ぶ。
  choose(id, label) {
    const e = this.part(id);
    const option = [...e.options].find((o) => o.textContent === label);
    this.t.need(option && !option.disabled, `選択肢がある: ${id} の ${label}`, e.textContent);
    this.t.need(e.value !== option.value, `今と違うものを選ぶ: ${id} の ${label}`, e.value);
    this.#change(e, option.value);
  }

  press(id) {
    this.part(id).click();
  }

  // check は、チェックボックスを押し、オンかオフにする。
  check(id, on) {
    const e = this.part(id);
    this.t.need(e.checked !== on, `押す前は逆の状態: ${id}`, e.checked, !on);
    e.click();
    this.t.need(e.checked === on, `押した後の状態: ${id}`, e.checked, on);
  }

  setBase(value) {
    this.#change(this.part("base-dir"), value);
  }

  // pressLink は、本文のリンクを押す。スクロールで画面の外に出ているだけなら、そのまま押す。
  pressLink(element) {
    this.t.need(element && sized(element), "リンクが見える", element && element.outerHTML);
    press(element);
  }

  clear() {
    this.press("log-clear");
    this.seen = 0;
    this.t.equal(this.rows(), [], "消去した後の通知の記録");
  }

  // ---- 通知の記録 ----

  rows() {
    return [...document.querySelectorAll("#log .log-row")].map((row) => {
      const text = (name) => row.querySelector(`.${name}`).textContent;
      const kind = text("log-kind");
      const body = text("log-body");
      // エラーの行は、種類、行番号、コードを比べる。詳細の文は、空でないことだけを確かめる。
      const error = /^(\S+ \d+行 \S+) \S/.exec(body);
      let brief = `${kind} ${body}`.trim();
      if (kind === "エラー") brief = error ? `${kind} ${error[1]}` : `正しくない${brief}`;
      if (kind === "変換の失敗") brief = body ? kind : `${kind}（内容がない）`;
      return { id: text("log-id"), kind, brief };
    });
  }

  // added は、新しく加わった行を返し、確かめ終えたことにする。
  #added() {
    const all = this.rows();
    this.t.need(all.length >= this.seen, "行が勝手に消えない", all.length, `${this.seen} 以上`);
    const added = all.slice(this.seen);
    this.seen = all.length;
    return added;
  }

  #arrived(kinds) {
    return this.t.wait(() => this.rows().slice(this.seen).some((r) => kinds.includes(r.kind)), `行が加わる: ${kinds.join("、")}`);
  }

  // drawn は、完了の行を待ち、加わった行がエラー（順序は問わない）と完了1行だけであることを確かめる。
  // ignore に合うエラーの行は比べない。
  async drawn(errors = [], ignore = null) {
    await this.#arrived(["完了", "変換の失敗"]);
    const added = this.#added();
    const briefs = added.map((r) => r.brief);
    const last = briefs.pop();
    const compared = briefs.filter((b) => !(ignore && ignore.test(b)));
    this.t.equal([...compared.sort(), last], [...errors.map((e) => `エラー ${e}`).sort(), "完了"], "加わった行");
    const ids = [...new Set(added.map((r) => r.id))];
    // 違う依頼の先頭の4文字が偶然同じになるのは、65536回に1回である。
    this.t.need(ids.length === 1 && /^[0-9a-f]{4}$/.test(ids[0]) && ids[0] !== this.id,
      "識別子がどの行も同じで、前の依頼と違う", ids, `${this.id} ではない1つの値`);
    this.id = ids[0];
  }

  // told は、リンクなどの行が1つだけ加わり、識別子が表示中の本文のものであることを確かめる。
  async told(kind, body) {
    await this.#arrived([kind]);
    this.t.equal(this.#added().map((r) => [r.id, r.brief]), [[this.id, `${kind} ${body}`]], "加わった行");
  }

  async failed() {
    await this.#arrived(["変換の失敗", "完了"]);
    this.t.equal(this.#added().map((r) => [r.id, r.brief]), [["", "変換の失敗"]], "加わった行");
  }

  // quiet は、待っても行が加わらないことを確かめる。
  async quiet(ms = 1000) {
    await this.t.sleep(ms);
    this.t.equal(this.#added().map((r) => r.brief), [], "加わった行");
  }

  // ---- 表示領域 ----

  doc() {
    const frame = this.t.frame(byId("view"));
    this.t.need(sized(frame), "表示領域の iframe が見える");
    return frame.contentDocument;
  }

  empty() {
    this.t.equal(byId("view").childNodes.length, 0, "表示領域に何もない");
    this.t.equal(this.rows(), [], "通知の記録が空である");
  }

  // shows は、その文書だけが、決めた背景で表示されていることを確かめる。
  shows(name, back) {
    const doc = this.doc();
    const [title, end] = DOCS[name];
    this.t.equal([...doc.querySelectorAll("#markdown h1")].filter(visible).map((h) => h.textContent.trim()), [title], "本文の題名");
    const paragraphs = [...doc.querySelectorAll("#markdown p")].filter((p) => visible(p) && !p.closest(".code-block"));
    this.t.ok(paragraphs.some((p) => p.textContent.startsWith(end)), "本文の最後の段落", paragraphs.slice(-3).map((p) => p.textContent), end);
    this.t.equal(background(doc), back, "本文の背景");
    return doc;
  }

  // top は、文書の先頭が見えていることを確かめる。
  top() {
    const doc = this.doc();
    this.t.equal(scrollTop(doc), 0, "スクロールの位置");
    const y = topOf(doc.querySelector("#markdown h1"));
    this.t.ok(y >= 0 && y < doc.getElementById("viewer").clientHeight, "題名が見える位置", y);
  }

  // atHeading は、リンクの移動先の見出しが、上端に来ていることを確かめる。
  atHeading() {
    const y = topOf(heading(this.doc(), "概要"));
    this.t.ok(Math.abs(y) <= 2, "移動先の見出しの位置", y, "上端から 2 px 以内");
  }

  // still は、変わらないことを比べるための、本文、スクロールの位置、画面の URL を返す。
  still() {
    const doc = this.doc();
    return { top: location.href, frame: doc.URL, scroll: scrollTop(doc), text: doc.getElementById("markdown").textContent };
  }
}

// flow は、手順を順に行う。1つでも失敗したら、残りを行わない（Q-106）。最後に、余分な行がないことを確かめる。
// finish は、途中で失敗しても必ず行う後始末。
function flow(id, title, prepare, steps, finish = null) {
  check(id, title, { envs: ["app"], groups: ["e2e"], page: "app" }, async (t) => {
    const app = new App(t);
    const all = [
      ["準備", async () => {
        initial(app);
        if (prepare) await prepare(app, t);
      }],
      ...steps.map((run, i) => [`手順${i + 1}`, () => run(app, t)]),
      ["終わり", () => app.quiet()],
    ];
    try {
      for (const [name, run] of all) {
        if (!(await t.case(name, run))) return;
      }
    } finally {
      if (finish) await finish(t);
    }
  });
}

// initial は、起動した直後（読み直した直後）の画面であることを確かめる。
function initial(app) {
  const { t } = app;
  const select = byId("doc");
  t.equal(select.selectedOptions[0].textContent, "未選択", "文書");
  t.equal(byId("draw").disabled, true, "「描画」が押せない");
  t.equal(SETTINGS.map((id) => byId(id).selectedOptions[0].textContent), SETTINGS.map(() => "省略"), "表示設定の初期値");
  t.equal(["allow-external", "allow-outside", "keep-scroll"].map((id) => byId(id).checked), [false, false, false], "許可と「位置を保つ」");
  t.ok(t.info.base, "基準フォルダーの初期値がある", t.info.base);
  t.equal(byId("base-dir").value, t.info.base, "基準フォルダーの初期値");
  app.empty();
}

const settings = () => SETTINGS.map((id) => byId(id).value);

// outer は、表示領域の外の背景と文字の色を返す。
const outer = () => [document.body, ...document.querySelectorAll("header, aside, #log-panel, #log, #view")]
  .map((e) => `${color(e, "backgroundColor")} ${color(e)}`);

// look は、見た目を比べるための、背景、Front Matter、図の種類ごとの表示と色、数式の数、段落を返す。
// 図の色の url() は、描画のたびに変わる名前を含むので、中を除く。
function look(doc) {
  const shown = (e) => (diagram(e) ? "図" : source(e) !== null ? "元のコード" : "なし");
  const figures = {};
  const colors = {};
  for (const kind of KINDS) {
    figures[kind] = blocks(doc, kind).map(shown);
    colors[kind] = figures[kind].includes("図")
      ? diagramColors(doc, kind).map((list) => list.map((c) => c.replace(/url\([^)]*\)/g, "url()"))) : [];
  }
  const text = (selector) => [...doc.querySelectorAll(`#markdown ${selector}`)].filter((e) => visible(e) && !e.closest(".code-block")).map((e) => e.textContent);
  return {
    background: background(doc), front: frontMatter(doc), frontText: text(".front-matter-table :is(th, td)"),
    figures, colors, math: text(":is(.math-inline, .math-block) .katex").length, paragraphs: text("p"),
  };
}

const DRAWN = { mermaid: ["図", "図", "図"], plantuml: ["図", "図"], wavedrom: ["図"] };
const DRAWN_ALL = { mermaid: ["図"], plantuml: ["図"], wavedrom: ["図"] };
const NO_FRONT = { table: false, source: false };
const TABLE = { table: true, source: false };

// errorsOf は、本文に見えているエラーの文を返す。
const errorsOf = (doc) => [...doc.querySelectorAll("#markdown :is(.mermaid-error, .plantuml-error, .wavedrom-error, .katex-error, .front-matter-error, .front-matter-alias, .img-broken)")]
  .filter(visible).map((e) => e.textContent);

// showsAll は、all.md の3種類の図と、2つの数式が、エラーなしで表示されていることを確かめる。
function showsAll(app, back) {
  const doc = app.shows("all.md", back);
  const now = look(doc);
  app.t.equal(now.figures, DRAWN_ALL, "3種類の図");
  app.t.equal(now.math, 2, "数式の数");
  app.t.equal(errorsOf(doc), [], "本文のエラーの文");
  const drawn = KINDS.flatMap((kind) => blocks(doc, kind)).map((e) => e.textContent).join(" ");
  app.t.ok(!/Syntax Error/.test(drawn), "エラー図ではない", drawn);
  return now;
}

const SITE = "https://example.com/site";

flow("T-163", "文書を読み進めて、別の文書に移る", null, [
  async (app) => {
    await app.quiet(); // 起動した後に、描画を始めない
    initial(app);
  },
  async (app) => {
    app.choose("theme", "Light");
    app.choose("doc", "links.md");
    await app.drawn();
    app.shows("links.md", LIGHT);
    app.top();
  },
  async (app, t) => {
    const before = topOf(heading(app.doc(), "概要"));
    t.need(before > 2, "押す前は、見出しが上端にない", before); // 対照
    app.pressLink(link(app.doc(), "概要"));
    await app.quiet();
    app.atHeading();
  },
  async (app, t) => {
    const before = app.still();
    app.pressLink(link(app.doc(), "サイト"));
    await app.told("リンク", SITE);
    t.equal(app.still(), before, "本文、位置、画面");
  },
  async (app, t) => {
    const before = app.still();
    app.pressLink(link(app.doc(), "不明"));
    await app.told("移動先なし", "#不明");
    t.equal(app.still(), before, "本文、位置、画面");
  },
  async (app) => {
    app.check("keep-scroll", true);
    app.pressLink(link(app.doc(), "概要"));
    app.choose("theme", "Dark");
    await app.drawn();
    app.shows("links.md", DARK);
    app.atHeading();
  },
  async (app, t) => {
    app.check("keep-scroll", false);
    app.choose("doc", "gfm.md");
    await app.drawn();
    const doc = app.shows("gfm.md", DARK);
    app.top();
    t.ok(!/リンクの見本|概要の\d+番目/.test(doc.getElementById("markdown").textContent), "links.md の本文が残らない");
  },
  async (app, t) => {
    app.choose("doc", "links.md");
    await app.drawn();
    const doc = app.shows("links.md", DARK);
    app.top();
    const url = "https://example.com/node";
    const found = blocks(doc, "mermaid").flatMap((e) => [...e.querySelectorAll("svg a")])
      .filter((a) => [a.getAttribute("href"), a.getAttribute("xlink:href")].includes(url));
    t.need(found.length === 1, "図の中のリンクの数", found.length, 1);
    const before = app.still();
    app.pressLink([...found[0].querySelectorAll("*")].find(sized)); // 利用者が押す、ノードの図形か文字
    await app.told("リンク", url);
    t.equal(app.still(), before, "本文、位置、画面");
  },
]);

{
  const at = {}; // 手順ごとの表示
  let outside; // 手順 1 の、表示領域の外の色
  // see は、完了を待ち、表示を読む。どの手順でも、表示領域の外の色は変わらない。
  const see = async (app, name, back) => {
    await app.drawn();
    app.t.equal(outer(), outside, "表示領域の外の色");
    return look(app.shows(name, back));
  };

  flow("T-164", "表示設定を続けて切り替え、元に戻す", async (app) => {
    app.choose("theme", "Light");
    app.choose("doc", "diagrams.md");
    await app.drawn();
  }, [
    async (app, t) => {
      outside = outer();
      at[1] = look(app.shows("diagrams.md", LIGHT));
      t.equal([at[1].front, at[1].figures], [NO_FRONT, DRAWN], "Front Matter と図");
    },
    async (app, t) => {
      app.choose("theme", "Dark");
      at[2] = await see(app, "diagrams.md", DARK);
      t.equal([at[2].front, at[2].figures, at[2].paragraphs], [NO_FRONT, DRAWN, at[1].paragraphs], "手順 1 と同じ構成");
    },
    async (app, t) => {
      app.choose("front-matter", "表");
      at[3] = await see(app, "diagrams.md", DARK);
      t.equal(at[3].front, TABLE, "Front Matter");
      t.ok(["title", "図の見本", "author", "山田"].every((s) => at[3].frontText.includes(s)), "表の項目名と値", at[3].frontText);
      const doc = app.doc();
      const [table, title] = [".front-matter-table", "h1"].map((s) => topOf(doc.querySelector(`#markdown ${s}`)));
      t.ok(table < title, "表が先頭にある", [table, title]);
      t.equal([at[3].figures, at[3].colors], [DRAWN, at[2].colors], "図と色が手順 2 と同じ");
    },
    async (app, t) => {
      app.choose("mermaid-style", "Mono");
      at[4] = await see(app, "diagrams.md", DARK);
      const { mermaid, ...others } = at[4].colors;
      const { mermaid: before, ...othersBefore } = at[3].colors;
      t.ok(JSON.stringify(mermaid) !== JSON.stringify(before), "Mermaid の図の色が変わる", mermaid);
      t.equal({ ...at[4], colors: others }, { ...at[3], colors: othersBefore }, "ほかは手順 3 と同じ");
    },
    async (app, t) => {
      app.choose("github-view", "オン");
      at[5] = await see(app, "diagrams.md", DARK);
      t.equal(at[5].front, TABLE, "Front Matter");
      t.equal(at[5].figures, { mermaid: DRAWN.mermaid, plantuml: ["元のコード", "元のコード"], wavedrom: ["元のコード"] }, "図と元のコード");
      const codes = ["plantuml", "wavedrom"].flatMap((kind) => blocks(app.doc(), kind).map(source));
      t.ok(codes[0].includes("Alice -> Bob: こんにちは") && codes[1].includes("Animal <|-- Dog") && codes[2].includes('wave: "x.345x"'), "元のコードの内容", codes);
      t.ok(JSON.stringify(at[5].colors.mermaid) !== JSON.stringify(at[4].colors.mermaid), "Mermaid の図の色が変わる", at[5].colors.mermaid);
    },
    async (app, t) => {
      const before = settings();
      app.choose("doc", "all.md");
      const now = await see(app, "all.md", DARK);
      t.equal(now.figures, { mermaid: ["図"], plantuml: ["元のコード"], wavedrom: ["元のコード"] }, "図と元のコード");
      t.equal(settings(), before, "表示設定の部品の値");
    },
    async (app, t) => {
      app.choose("doc", "diagrams.md");
      await see(app, "diagrams.md", DARK);
      app.choose("github-view", "オフ");
      t.equal(await see(app, "diagrams.md", DARK), at[4], "手順 4 と一致する");
    },
    async (app, t) => {
      app.choose("mermaid-style", "不正な値");
      t.equal(await see(app, "diagrams.md", DARK), at[3], "手順 3 と一致する");
    },
    async (app, t) => {
      for (const id of ["github-view", "mermaid-style", "front-matter"]) {
        app.choose(id, "省略");
        await see(app, "diagrams.md", DARK);
      }
      t.equal(settings(), ["dark", "", "", "", "", "", "", ""], "テーマのほかは「省略」");
      app.choose("theme", "Light");
      t.equal(await see(app, "diagrams.md", LIGHT), at[1], "手順 1 と一致する");
    },
    async (app, t) => {
      const theme = await t.call("os.theme");
      t.need(theme === "light" || theme === "dark", "OS の設定のテーマ", theme);
      app.choose("theme", "省略");
      await see(app, "diagrams.md", theme === "dark" ? DARK : LIGHT);
    },
  ]);
}

{
  // errors.md の中の行（開始フェンス、または $$ のある行）。
  const ERRORS = [
    "mermaid 5行 render-failed", "plantuml 14行 render-failed", "wavedrom 25行 render-failed",
    "math 33行 render-failed", "plantuml 41行 render-failed",
  ];
  const PARAGRAPHS = ["Mermaid", "PlantUML", "WaveDrom", "数式", "取り込み"]
    .flatMap((name) => (/^[A-Z]/.test(name) ? [`${name} の前の段落です。`, `${name} の後の段落です。`] : [`${name}の前の段落です。`, `${name}の後の段落です。`]));
  let good; // 手順 3 の表示

  const showsErrors = (app) => {
    const doc = app.shows("errors.md", LIGHT);
    const seen = [...doc.querySelectorAll("#markdown p")].filter((p) => sized(p) && !p.closest(".code-block")).map((p) => p.textContent.trim());
    app.t.equal(seen.filter((s) => s.endsWith("段落です。")), PARAGRAPHS, "エラーの前後の段落");
  };

  flow("T-165", "エラーのある文書から正しい文書に移る", async (app) => {
    app.choose("theme", "Light");
    app.choose("github-view", "オフ");
  }, [
    async (app) => {
      await app.quiet();
      app.empty();
    },
    async (app) => {
      app.choose("doc", "errors.md");
      await app.drawn(ERRORS);
      showsErrors(app);
    },
    async (app) => {
      app.choose("doc", "all.md");
      await app.drawn();
      good = showsAll(app, LIGHT);
    },
    async (app) => {
      app.choose("doc", "errors.md");
      await app.drawn(ERRORS);
      app.choose("github-view", "オン");
      await app.drawn(["mermaid 5行 render-failed"], /^エラー math /);
    },
    async (app) => {
      app.choose("github-view", "オフ");
      await app.drawn(ERRORS);
      showsErrors(app);
    },
    async (app, t) => {
      app.clear();
      app.choose("doc", "all.md");
      await app.drawn();
      t.equal(showsAll(app, LIGHT), good, "手順 3 と一致する");
      await app.quiet();
      t.equal(app.rows().map((r) => r.brief), ["完了"], "通知の記録の全体");
    },
  ]);
}

{
  // images.md の画像。[代替テキスト, 場所, 元の大きさ, エラーの行番号]。順序は本文のとおり。
  // 大きさの指定のない SVG は、元の大きさの値が WebView で違うので、表示されていることだけを確かめる。
  const IMAGES = [
    ["中の画像", "inside", "40x30", 5], ["中の画像2", "inside", "46x34", 7],
    ["外の画像1", "outside-relative", "52x41", 11], ["外の画像2", "outside-absolute", "54x43", 13],
    ["外部の画像1", "external", "80x40", 17], ["外部の画像2", "external", "82x42", 19],
    ["埋め込みの画像", "data", "12x14", 23], ["テーマで変わる画像", "inside", "theme", 27],
    ["左寄せ", "inside", "70x35", 34], ["右寄せ", "inside", "72x36", 40], ["幅の指定", "inside", "300x100", 46],
    ["大きさの指定のない SVG", "inside", "svg", 48], ["ない画像", "missing", "66x22", 52],
  ];
  const CODES = {
    "outside-relative": "outside-not-allowed", "outside-absolute": "outside-not-allowed",
    external: "external-not-allowed", missing: "image-unreadable",
  };
  let themeSize; // <picture> で選ばれる画像の大きさ

  // seen は、本文の画像と枠を、本文の順に返す。
  const seen = (doc) => [...doc.querySelectorAll("#markdown :is(img, span.img-broken)")].filter((e) => !e.closest(".code-block")).map((e) => {
    if (e.localName !== "img") return visible(e) ? `枠 ${e.textContent.trim()}` : "見えない枠";
    if (!e.complete || !e.naturalWidth || !sized(e)) return `表示されない画像 ${e.alt}`;
    return `画像 ${e.alt}${e.alt.endsWith("SVG") ? "" : ` ${e.naturalWidth}x${e.naturalHeight}`}`;
  });

  // expect は、broken（枠になる場所と、エラーのコード）から、表示とエラーの行を作って比べる。
  const expect = async (app, broken) => {
    await app.drawn(IMAGES.filter(([, place]) => broken[place]).map(([, place, , line]) => `image ${line}行 ${broken[place]}`));
    const doc = app.doc();
    app.t.equal(seen(doc), IMAGES.map(([alt, place, size]) => {
      if (broken[place]) return `枠 ${alt}`;
      return size === "svg" ? `画像 ${alt}` : `画像 ${alt} ${size === "theme" ? themeSize : size}`;
    }), "画像と枠");
    app.t.equal([...doc.querySelectorAll("#markdown h1")].map((h) => h.textContent.trim()), [DOCS["images.md"][0]], "本文の題名");
  };
  const only = (...places) => Object.fromEntries(places.map((p) => [p, CODES[p]]));

  let count = 0; // サーバーに届いた要求のうち、数え終えたもの
  // requests は、前に読んだ後に届いた要求のパスを返す。
  const requests = async (app) => {
    const all = await app.t.call("ext.requests");
    const added = all.slice(count).map((r) => r.path);
    count = all.length;
    return added;
  };
  // noRequests は、1秒待っても、行も要求も加わらないことを確かめる。
  const noRequests = async (app) => {
    await app.quiet();
    app.t.equal(await requests(app), [], "サーバーへの要求");
  };

  flow("T-166", "通知を見て許可を切り替える", async (app, t) => {
    count = (await t.call("ext.requests")).length;
    themeSize = (await t.call("os.theme")) === "dark" ? "64x26" : "60x24";
  }, [
    async (app) => {
      app.choose("doc", "images.md");
      await expect(app, CODES);
      await noRequests(app);
    },
    async (app) => {
      app.check("allow-outside", true);
      await expect(app, only("external", "missing"));
      await noRequests(app);
    },
    async (app, t) => {
      app.check("allow-external", true);
      await expect(app, only("missing"));
      t.equal([...new Set(await requests(app))].sort(), ["/img/80x40/images-1.png", "/img/82x42/images-2.png"], "サーバーへの要求");
    },
    async (app, t) => {
      await t.call("file.png", { path: "base/images/none.png", width: 66, height: 22, seed: "none" });
      app.press("draw");
      await expect(app, {});
    },
    async (app) => {
      app.check("allow-outside", false);
      await expect(app, only("outside-relative", "outside-absolute"));
      await requests(app); // ここまでの要求は数え終えたことにする
      app.check("allow-external", false);
      await expect(app, only("outside-relative", "outside-absolute", "external"));
      await noRequests(app);
    },
    async (app) => {
      // 基準フォルダーがないと、相対パスは読めない画像、絶対パスは外の画像になる（D-24）。
      app.setBase("");
      app.press("draw");
      await expect(app, {
        inside: "image-unreadable", missing: "image-unreadable", "outside-relative": "image-unreadable",
        "outside-absolute": "outside-not-allowed", external: "external-not-allowed",
      });
      await noRequests(app);
    },
  ], (t) => t.call("file.reset")); // 置いた画像を除き、次の流れのために元に戻す
}

{
  let wait = 0; // 前の依頼の結果が届くはずの時間
  const calm = async (app) => {
    await app.quiet(wait);
    app.shows("links.md", DARK);
  };

  flow("T-167", "待たずに操作を続ける", async (app, t) => {
    const start = performance.now();
    app.choose("doc", "large.md");
    await app.drawn();
    wait = performance.now() - start + 1000;
    app.shows("large.md", (await t.call("os.theme")) === "dark" ? DARK : LIGHT);
    app.choose("doc", "gfm.md");
    await app.drawn();
    app.clear();
  }, [
    async (app) => {
      app.choose("doc", "large.md");
      app.choose("theme", "Dark");
      app.choose("doc", "links.md");
      await app.drawn();
      app.shows("links.md", DARK);
    },
    async (app, t) => {
      await calm(app);
      t.equal(app.rows().map((r) => r.brief), ["完了"], "通知の記録の全体");
    },
    async (app) => {
      for (let i = 0; i < 5; i++) app.press("draw");
      await app.drawn();
      await calm(app);
    },
    async (app, t) => {
      app.setBase("docs");
      app.press("draw");
      app.setBase(t.info.base);
      app.press("draw");
      await app.drawn();
      await calm(app);
    },
    async (app) => {
      app.choose("doc", "all.md");
      await app.drawn();
      showsAll(app, DARK);
    },
  ]);
}

{
  let reading; // 準備の後の、読んでいる場所

  flow("T-168", "変換に失敗しても前の文書を読み続ける", async (app, t) => {
    app.choose("theme", "Light");
    app.choose("doc", "links.md");
    await app.drawn();
    app.pressLink(link(app.doc(), "概要"));
    await app.quiet();
    app.atHeading();
    reading = app.still();
    t.need(reading.scroll > 0, "途中まで移っている", reading.scroll);
    app.clear();
  }, [
    async (app, t) => {
      app.setBase("docs");
      await app.quiet();
      t.equal(app.still(), reading, "本文、位置、画面");
    },
    async (app, t) => {
      app.press("draw");
      await app.failed();
      t.equal(app.still(), reading, "本文、位置、画面");
    },
    async (app, t) => {
      app.pressLink(link(app.doc(), "サイト"));
      await app.told("リンク", SITE);
      t.equal(app.still(), reading, "本文、位置、画面");
    },
    async (app, t) => {
      app.choose("doc", "gfm.md");
      await app.failed();
      await app.quiet();
      t.equal(app.still(), reading, "本文、位置、画面");
    },
    async (app, t) => {
      app.setBase(t.info.base);
      app.press("draw");
      await app.drawn();
      app.shows("gfm.md", LIGHT);
      app.top();
    },
  ]);
}

{
  let about; // 手順 1 の、画面の6項目
  let reading;

  // open は、About を開き、画面の6項目を返す。
  const open = async (app) => {
    app.press("about");
    await app.t.wait(() => byId("about-dialog"), "About が開く");
    app.t.ok(sized(byId("about-dialog")), "About が見える");
    const text = (id) => {
      app.t.ok(sized(byId(id)), `見える: ${id}`);
      return byId(id).textContent;
    };
    return {
      author: text("about-author"), repositoryURL: text("about-repository"), license: text("about-license"),
      version: text("about-version"), upstreamVersion: text("about-upstream"), thirdPartyLicenses: byId("about-licenses").value,
    };
  };

  flow("T-169", "About を開いて閉じる", null, [
    async (app, t) => {
      about = await open(app);
      const { upstreamVersion, thirdPartyLicenses, ...fixed } = about;
      t.equal(fixed, {
        author: "kznagamori", repositoryURL: "https://github.com/kznagamori/MarkViewKit", license: "MIT License", version: "dev",
      }, "著者、リポジトリ URL、ライセンス、バージョン");
      t.ok(/^v\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$/.test(upstreamVersion), "go_MarkView バージョンの形", upstreamVersion);
      t.ok(thirdPartyLicenses.startsWith("MarkViewKit Third-Party Licenses\n") && thirdPartyLicenses.includes(`\ngo_MarkView\nVersion: ${upstreamVersion}\n`)
        && !thirdPartyLicenses.includes("\uFFFD"), "Third-party licenses の内容", thirdPartyLicenses.slice(0, 500));
      // リポジトリのファイルとの一致は、アプリからは調べられないので、結果に書いて tests/ のプログラムに渡す。
      t.extra = { about };
    },
    async (app, t) => {
      app.press("about-close");
      t.equal(byId("about-dialog"), null, "About が閉じる");
      await app.quiet();
      app.empty();
    },
    async (app, t) => {
      app.choose("theme", "Dark");
      app.choose("doc", "links.md");
      await app.drawn();
      app.pressLink(link(app.doc(), "概要"));
      await app.quiet();
      app.shows("links.md", DARK);
      app.atHeading();
      reading = app.still();
      t.need(reading.scroll > 0, "途中まで移っている", reading.scroll);
    },
    async (app, t) => {
      t.equal(await open(app), about, "手順 1 と同じ6項目");
      t.equal(color(byId("about-dialog"), "backgroundColor"), LIGHT, "About の背景");
    },
    async (app, t) => {
      // 利用者が押したときにフォーカスのある要素に送る。開いている間は、About の中にある（U-16）。
      const focused = document.activeElement;
      t.need(byId("about-dialog").contains(focused), "フォーカスが About の中にある", focused && focused.outerHTML.slice(0, 200));
      const key = { key: "Escape", code: "Escape", bubbles: true, cancelable: true };
      focused.dispatchEvent(new KeyboardEvent("keydown", key));
      document.activeElement.dispatchEvent(new KeyboardEvent("keyup", key));
      t.equal(byId("about-dialog"), null, "About が閉じる");
      await app.quiet();
      app.shows("links.md", DARK);
      t.equal(app.still(), reading, "本文、位置、画面");
    },
    async (app) => {
      app.pressLink(link(app.doc(), "サイト"));
      await app.told("リンク", SITE);
    },
  ]);
}
