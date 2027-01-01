// app.js — 確認用アプリの画面（U-15、U-16）。Wails v3 と v2 で同じものを使う。
//
// E2E の確認は、ここで付ける id と class だけを使って、画面を操作する。

const OMIT = ["", "省略"];
const COLORS = [["none", "指定なし"], ["indigo", "Indigo"], ["emerald", "Emerald"], ["rose", "Rose"], ["amber", "Amber"], ["midnight", "Midnight"]];

// 表示設定の部品。[id, 名前, Go の項目名, 選択肢, 不正な値]
const SETTINGS = [
  ["theme", "テーマ", "Theme", [["light", "Light"], ["dark", "Dark"]], "blue"],
  ["github-view", "GitHub view", "GitHubView", [["on", "オン"], ["off", "オフ"]], "invalid"],
  ["mermaid-style", "Mermaid", "MermaidStyle", [["default", "Default"], ["mono", "Mono"], ["classic", "Classic"], ["github", "GitHub"]], "invalid"],
  ["mermaid-color", "", "MermaidColor", COLORS, "invalid"],
  ["plantuml-style", "PlantUML", "PlantUMLStyle", [["default", "Default"], ["mono", "Mono"], ["classic", "Classic"]], "invalid"],
  ["plantuml-color", "", "PlantUMLColor", COLORS, "invalid"],
  ["wavedrom-style", "WaveDrom", "WaveDromStyle", [["default", "Default"], ["mono", "Mono"]], "classic"],
  ["front-matter", "Front Matter", "FrontMatter", [["hidden", "非表示"], ["table", "表"], ["source", "原文"]], "invalid"],
];

// About の項目。[id, 名前, 値の名前]
const ABOUT = [
  ["about-author", "著者", "author"],
  ["about-repository", "リポジトリ URL", "repositoryURL"],
  ["about-license", "ライセンス", "license"],
  ["about-version", "バージョン", "version"],
  ["about-upstream", "go_MarkView バージョン", "upstreamVersion"],
];

// el は、要素を作る。
function el(name, props = {}, ...children) {
  const e = Object.assign(document.createElement(name), props);
  e.append(...children);
  return e;
}

const select = (id, label, options) => {
  const e = el("select", { id }, ...options.map(([value, text]) => el("option", { value, textContent: text })));
  e.setAttribute("aria-label", label);
  return e;
};

const checkbox = (id, text) => el("label", { className: "check" }, el("input", { type: "checkbox", id }), ` ${text}`);

export async function mount(platform, info) {
  const title = `MarkViewKit 確認用アプリ（${info.kind === "chrome" ? "ブラウザ" : `Wails ${info.kind}`}）`;
  document.title = title;
  document.body.className = "mvk-app";

  const docs = await platform.call("docs");
  const doc = select("doc", "文書", [["", "未選択"], ...docs.map((name) => [name, name])]);
  const base = el("input", { id: "base-dir", type: "text", value: info.base, spellcheck: false });
  const draw = el("button", { id: "draw", type: "button", textContent: "描画", disabled: true });
  const aboutButton = el("button", { id: "about", type: "button", textContent: "About" });

  // 色の選択は、見た目の選択と同じ行に並べる。
  const settings = new Map();
  const rows = [];
  for (const [id, label, name, options, invalid] of SETTINGS) {
    const input = select(id, label || `${rows.at(-1).firstChild.textContent} の色`, [OMIT, ...options, [invalid, "不正な値"]]);
    settings.set(name, input);
    if (label) rows.push(el("div", { className: "setting" }, el("span", { textContent: label }), input));
    else rows.at(-1).append(input);
  }

  const view = el("div", { id: "view" });
  const log = el("ol", { id: "log" });
  const clear = el("button", { id: "log-clear", type: "button", textContent: "消去" });

  document.body.replaceChildren(
    el("header", {}, el("label", {}, "文書 ", doc), el("label", { className: "grow" }, "基準フォルダー ", base), draw, aboutButton),
    el("aside", {},
      el("h2", { textContent: "表示設定" }), ...rows,
      el("h2", { textContent: "許可" }),
      checkbox("allow-external", "外部の画像"), checkbox("allow-outside", "基準フォルダーの外の画像"),
      el("hr"), checkbox("keep-scroll", "位置を保つ")),
    view,
    el("section", { id: "log-panel" }, el("div", { className: "log-head" }, el("h2", { textContent: "通知の記録" }), clear), log),
  );
  const checked = (id) => document.getElementById(id).checked;

  // record は、通知の記録に1行を加える。
  const record = (kind, id, body) => {
    const time = new Date().toLocaleTimeString("ja-JP", { hour12: false });
    log.append(el("li", { className: "log-row" },
      el("span", { className: "log-time", textContent: time }), " ",
      el("span", { className: "log-id", textContent: (id || "").slice(0, 4) }), " ",
      el("span", { className: "log-kind", textContent: kind }), " ",
      el("span", { className: "log-body", textContent: body })));
    log.scrollTop = log.scrollHeight;
  };
  clear.addEventListener("click", () => log.replaceChildren());

  // 描画。続けて依頼した場合は、最後の依頼の結果と失敗だけを使う（D-27）。
  let last = 0;
  const request = async () => {
    if (!doc.value) return;
    const mine = ++last;
    const keepScroll = checked("keep-scroll");
    const options = {
      baseDir: base.value, allowExternalImages: checked("allow-external"), allowOutsideImages: checked("allow-outside"),
      settings: Object.fromEntries([...settings].map(([name, input]) => [name, input.value])),
    };
    try {
      const source = await platform.call("doc", { name: doc.value });
      if (mine !== last) return;
      const result = await platform.render({ source, ...options });
      if (mine !== last) return;
      const { show } = await import("/__markview/markview.js");
      if (mine !== last) return;
      await show(view, result, {
        keepScroll,
        onError: (e) => record("エラー", e.id, `${e.kind} ${e.line}行 ${e.code} ${e.message}`),
        onComplete: (e) => record("完了", e.id, ""),
        onLink: (e) => record("リンク", e.id, e.href),
        onMissingAnchor: (e) => record("移動先なし", e.id, e.href),
      });
    } catch (e) {
      if (mine === last) record("変換の失敗", "", String((e && e.message) || e));
    }
  };
  doc.addEventListener("change", () => {
    draw.disabled = !doc.value;
    request();
  });
  draw.addEventListener("click", request);
  for (const input of settings.values()) input.addEventListener("change", request);
  for (const id of ["allow-external", "allow-outside"]) document.getElementById(id).addEventListener("change", request);

  // 本文から伝わったキーだけを記録する。本文にフォーカスがあるときは、iframe が選ばれている。
  document.addEventListener("keydown", (e) => {
    if (!view.contains(document.activeElement)) return;
    const modifiers = [e.ctrlKey && "Ctrl", e.altKey && "Alt", e.shiftKey && "Shift", e.metaKey && "Meta"].filter(Boolean);
    record("キー", "", [...modifiers, e.key].join("+"));
  });

  aboutButton.addEventListener("click", () => openAbout(platform, aboutButton));
}

// openAbout は、About を画面の中央に重ねて表示する（U-16）。
async function openAbout(platform, opener) {
  if (document.getElementById("about-dialog")) return;
  const about = await platform.about();
  if (document.getElementById("about-dialog")) return;

  const close = el("button", { id: "about-close", type: "button", textContent: "閉じる" });
  const licenses = el("textarea", { id: "about-licenses", readOnly: true, wrap: "off", value: about.thirdPartyLicenses, spellcheck: false });
  const list = el("dl", {}, ...ABOUT.flatMap(([id, label, name]) => [
    el("dt", { textContent: label }), el("dd", { id, textContent: about[name] }),
  ]));
  const panel = el("div", { id: "about-dialog" },
    el("div", { className: "about-title" }, el("img", { src: "/icon.png", alt: "", width: 48, height: 48 }),
      el("h1", { id: "about-app", textContent: `MarkViewKit 確認用アプリ ${about.appVersion}` })),
    list, el("label", { htmlFor: "about-licenses", textContent: "Third-party licenses" }), licenses,
    el("div", { className: "about-foot" }, close));
  panel.setAttribute("role", "dialog");
  panel.setAttribute("aria-modal", "true");
  panel.setAttribute("aria-labelledby", "about-app");
  const overlay = el("div", { id: "about-overlay" }, panel);

  const end = () => {
    overlay.remove();
    opener.focus();
  };
  close.addEventListener("click", end);
  overlay.addEventListener("keydown", (e) => {
    if (e.key === "Escape") end();
  });
  document.body.append(overlay);
  close.focus();
}
