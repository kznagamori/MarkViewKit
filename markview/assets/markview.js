// markview.js — 利用アプリの画面が読み込むモジュール（D-27）。iframe の用意と入れ替え（D-28）と、通知の受け渡し（D-34）を行う。

// 通知の種類ごとの、利用アプリの関数の名前。
const HANDLERS = { error: "onError", complete: "onComplete" };

const WATCH_INTERVAL = 100; // 用意を待つ間に、表示領域が画面にあるかを確かめる間隔（ミリ秒）

// iframe の記録は { area, box, frame, allow, win }。box は area の中の入れ物、allow は外部の画像の許可、
// win は本文を組み込んだときの contentWindow。用意中は、win の代わりに request と timer を持つ。
let current = null; // 表示中の iframe
let pending = null; // 用意中の iframe。request は、待っている最後の依頼

// show は、Render の結果を表示領域に表示する。組み込んだら true、その前に次の show に置き換えられるか、
// area が画面から除かれたら false になる。area が画面にない場合と、iframe を用意できない場合は失敗（reject）する。
export async function show(area, result, options) {
  if (!area?.isConnected) throw new Error("MarkViewKit: 表示領域が画面にありません");
  const allow = Boolean(result.view.allowExternalImages);
  const request = { result, options: options ?? {} };
  const matches = (slot) => slot?.area === area && slot.allow === allow;

  pending?.request.resolve(false);
  if (matches(current) && usable(current)) {
    dropPending();
    embed(current, request);
    return true;
  }
  return new Promise((resolve, reject) => {
    Object.assign(request, { resolve, reject });
    if (matches(pending) && area.contains(pending.frame)) {
      pending.request = request;
      return;
    }
    dropPending();
    prepare(area, allow, request);
  });
}

// prepare は、隠した iframe を area に置き、用意ができるのを待つ。
function prepare(area, allow, request) {
  const box = boxOf(area);
  const frame = area.ownerDocument.createElement("iframe");
  const slot = { area, box, frame, allow, request };
  frame.setAttribute("sandbox", "allow-same-origin allow-scripts");
  frame.style.cssText = "position:absolute; inset:0; width:100%; height:100%; border:0; visibility:hidden";
  frame.src = request.result.view.frameURL;
  frame.addEventListener("load", () => {
    if (pending === slot) loaded(slot);
  }, { once: true });
  // area か iframe が画面から除かれると load は来ないので、定期的に確かめる。
  slot.timer = setInterval(() => {
    if (area.contains(frame) && area.isConnected) return;
    dropPending();
    if (area.isConnected) slot.request.reject(new Error("MarkViewKit: 用意の途中で iframe が取り除かれました"));
    else slot.request.resolve(false);
  }, WATCH_INTERVAL);
  pending = slot;
  box.append(frame);
}

// boxOf は、area の中の、iframe を重ねて置く入れ物を返す。残っていれば使い回し、なければ作る。
function boxOf(area) {
  if (current?.area === area && current.box.parentNode === area) return current.box;
  const box = area.ownerDocument.createElement("div");
  box.style.cssText = "position:relative; width:100%; height:100%";
  area.append(box);
  return box;
}

// loaded は、読み込みが終わった iframe に、待っている依頼の本文を組み込む。用意ができていなければ失敗にする。
function loaded(slot) {
  const { request } = slot;
  try {
    if (!frameAPI(slot.frame)) throw new Error("MarkViewKit: iframe を用意できません");
    swap(slot, request);
    request.resolve(true);
  } catch (e) {
    if (pending === slot) dropPending();
    request.reject(e);
  }
}

// swap は、用意した iframe に本文を組み込み、表示中の iframe と入れ替える。1つのタスクの中で行う。
function swap(slot, request) {
  const old = current;
  const focused = old !== null && hasFocus(old.frame);
  const place = usable(old) ? frameAPI(old.frame).leave() : undefined;
  slot.win = slot.frame.contentWindow;
  send(slot, request, place);
  slot.frame.style.visibility = "";
  clearInterval(slot.timer);
  current = slot;
  pending = null;
  if (old) remove(old);
  if (focused) frameAPI(slot.frame).focus();
}

// embed は、表示中の iframe の本文を差し替える。
function embed(slot, request) {
  const focused = hasFocus(slot.frame);
  send(slot, request);
  if (focused) frameAPI(slot.frame).focus();
}

// send は、iframe の中の処理に、本文と通知の送り先を渡す。place は、前の iframe で見ていた位置。
function send(slot, { result, options }, place) {
  const { frame, win } = slot;
  const notify = (type, event) => {
    // 取り除いた iframe の中の処理が続いていても、利用アプリには伝えない（D-34）。
    if (!frame.isConnected || frame.contentWindow !== win) return;
    try {
      options[HANDLERS[type]]?.({ id: result.id, ...event });
    } catch (e) {
      console.error(e);
    }
  };
  frameAPI(frame).embed(result, { keepScroll: Boolean(options.keepScroll), place, notify });
}

// frameAPI は、iframe の中の frame.js が置いた関数を返す。用意ができていなければ undefined を返す。
// 読み込みに失敗した画面は別のオリジンになり、中を読むと例外になるので、先に contentDocument で確かめる。
function frameAPI(frame) {
  return frame.contentDocument ? frame.contentWindow.markviewFrame : undefined;
}

// usable は、本文を組み込んだ iframe が、そのまま画面に残っているかを返す。
function usable(slot) {
  return Boolean(slot?.frame.isConnected && slot.frame.contentWindow === slot.win && frameAPI(slot.frame));
}

// hasFocus は、iframe の中にフォーカスがあるかを返す。
function hasFocus(frame) {
  return frame.getRootNode().activeElement === frame;
}

// dropPending は、用意中の iframe をやめて取り除く。待っている依頼の結果は、呼び出し側が決める。
function dropPending() {
  if (!pending) return;
  const slot = pending;
  pending = null;
  clearInterval(slot.timer);
  remove(slot);
}

// remove は、iframe と、ほかに使っていない入れ物を取り除く。
function remove(slot) {
  slot.frame.remove();
  if (current?.box !== slot.box) slot.box.remove();
}
