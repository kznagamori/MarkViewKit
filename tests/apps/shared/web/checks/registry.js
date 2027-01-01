// registry.js — 確認の一覧。Chrome（tests/browser）と、確認用アプリの自動確認の両方で使う。
//
// 1つの ID を、いくつかの部分（part）に分けて登録できる。部分ごとに画面を読み直してから実行するので、
// 描画部品の保留や 404 のように、読み込む前の状態が必要な条件は、部分を分ける。

const ENVS = ["chrome", "app"];
const GROUPS = ["accept", "module", "compare", "perf", "e2e", "update"];

/** @type {Array<{id:string, part:string, envs:string[], groups:string[], os:string[]|null, page:string, run:Function}>} */
export const checks = [];

// check は、確認を1つ登録する。
//   id      仕様書の ID（"T-112"）
//   part    部分の名前（日本語でよい）
//   options envs:   実行する環境（既定は両方）
//           groups: アプリで実行する組（既定は accept）
//           os:     アプリで実行する OS（["windows"] など。既定はすべて）
//           page:   "test"（既定。表示領域だけの検証用の画面）か "app"（確認用アプリの画面）
//   run     async (t) => {}。t は runner.js の Context
export function check(id, part, options, run) {
  const { envs = ENVS, groups = ["accept"], os = null, page = "test", ...rest } = options;
  const wrong = [
    !/^T-\d{2,3}$/.test(id) && "id", !part && "part", typeof run !== "function" && "run",
    envs.some((e) => !ENVS.includes(e)) && "envs", groups.some((g) => !GROUPS.includes(g)) && "groups",
    !["test", "app"].includes(page) && "page", Object.keys(rest).length > 0 && Object.keys(rest).join(),
    checks.some((c) => c.id === id && c.part === part) && "重複",
  ].filter(Boolean);
  if (wrong.length) throw new Error(`確認の登録が正しくない: ${id} ${part}: ${wrong.join(", ")}`);
  checks.push({ id, part, envs, groups, os, page, run });
}

// select は、環境に合う確認を、登録した順に返す。
export function select({ kind, os, group }) {
  const env = kind === "chrome" ? "chrome" : "app";
  return checks.filter((c) => c.envs.includes(env)
    && (env === "chrome" || (c.groups.includes(group) && (!c.os || c.os.includes(os)))));
}
