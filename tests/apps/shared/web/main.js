// main.js — 画面の入口。自動確認なら runner.js、そうでなければ確認用アプリの画面を表示する。
//
// platform.js は、環境ごとに違う部分（Go の呼び出し）だけを持つ。
//   render(request)       Render の結果。エラーなら reject する
//   about()               About の値
//   call(method, params)  Go の Backend.Call

import * as platform from "/platform.js";

async function start() {
  const info = await platform.call("info", {});
  const query = new URLSearchParams(location.search);
  if (query.has("blank")) {
    // T-109 などで開く、もう1つのウィンドウ。開いた側から操作する。
    const { openPage } = await import("/runner.js");
    window.mvkPage = await openPage(platform, info);
    return;
  }
  if (query.has("run") || info.selftest) {
    const { run } = await import("/runner.js");
    await run(platform, info, query);
    return;
  }
  const { mount } = await import("/app.js");
  await mount(platform, info);
}

start().catch((e) => {
  const message = String((e && e.stack) || e);
  console.error(message);
  window.mvkResult = { ok: false, error: message, steps: [] };
  document.body.append(Object.assign(document.createElement("pre"), { textContent: message }));
});
