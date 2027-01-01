// mermaidlimit.js — lazy.js に渡す Mermaid。1枚の図を10秒で打ち切り、次の依頼が来たら途中でもやめる（D-30、D-34）。

import mermaid from "../lib/mermaid/mermaid-max.esm.min.mjs";
import { state } from "./state.js";

const LIMIT_MS = 10000;

// 描いている図 { end, signal }。end は期限、signal は図を始めたときの依頼の、打ち切りの合図。
let figure = null;
// 次の render が、今の図の続きか。parse の後と、同期元が同じ図を2回目に描くときに真になる。
let continues = false;

function begin() {
  figure = { end: performance.now() + LIMIT_MS, signal: state.mermaidRun.abort.signal };
  state.mermaidRun.failure = "";
}

// isLoadFailure は、例外が、分割ファイルの import() の失敗によるものかを返す。Mermaid は、元の例外を cause に入れる。
// 例外の文はブラウザごとに違う。どれも TypeError で、module と、読み込みを表す語を含む。
function isLoadFailure(error) {
  const cause = error && error.cause ? error.cause : error;
  return cause instanceof TypeError && /\bmodule\b/i.test(cause.message) && /import|load|fetch/i.test(cause.message);
}

// limited は、run を、今の図の期限と打ち切りの合図のどちらかまで待つ。その後に届いた結果は使わない。
function limited(run) {
  const { end, signal } = figure;
  let timer = 0;
  let stop = null;
  return new Promise((resolve, reject) => {
    stop = () => reject(new Error("Mermaid rendering was canceled."));
    if (signal.aborted) {
      stop();
      return;
    }
    signal.addEventListener("abort", stop);
    timer = setTimeout(() => {
      state.mermaidRun.failure = "timeout";
      reject(new Error("Mermaid rendering did not complete."));
    }, Math.max(0, end - performance.now()));
    run().then(resolve, reject);
  }).finally(() => {
    clearTimeout(timer);
    signal.removeEventListener("abort", stop);
  });
}

// lazy.js が使う3つの関数だけを持つ。
export default {
  async parse(source, options) {
    continues = false;
    begin();
    const parsed = await limited(() => mermaid.parse(source, options));
    continues = true;
    return parsed;
  },

  initialize(config) {
    // 同期元は、GitHub の見た目の一部の図を、グラデーションを使わない設定でもう一度描く。
    if (config.themeVariables && config.themeVariables.useGradient === false) continues = true;
    mermaid.initialize(config);
  },

  async render(id, source) {
    if (!continues) begin();
    continues = false;
    try {
      return await limited(() => mermaid.render(id, source));
    } catch (error) {
      if (!state.mermaidRun.failure && isLoadFailure(error)) state.mermaidRun.failure = "load-failed";
      throw error;
    }
  },
};
