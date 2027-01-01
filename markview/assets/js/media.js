// media.js — 図と画像の知らせの受け口と、画像を包む処理（D-12 の差し替え）。操作部品は付けない。

import { classifyImage, frameImage, keepScrollTop } from "./imageframe.js";
import { imageUnit } from "./util.js";

const INDEX = "data-media-index"; // 画像の番号。decorate.js が、代替テキストの枠に写す

let notices = { onDiagram() {}, onImage() {} };

// 包んだ画像。{ outer, frame, target, source, fluid }。大きさを持たない画像なら fluid が true、決まるまでは null。
let entries = [];

let waiting = 0; // 予約した判定の番号

// initMedia は、知らせを受け取る関数（onDiagram(block)、onImage(番号, 枠)）を登録し、画像の大きさの判定をやり直す時点を見張る。
export function initMedia(root, given) {
  notices = given;
  new ResizeObserver(schedule).observe(root);
  // 折りたたみの toggle は親に伝わらないので、捕捉で受ける
  root.addEventListener("toggle", schedule, true);
}

// numberImages は、本文の画像に番号を付け、番号の順に並べた画像を返す。失敗した画像を置き換える前に呼ぶ。
export function numberImages(root) {
  entries = [];
  const images = [...root.querySelectorAll("img")];
  images.forEach((img, index) => img.setAttribute(INDEX, String(index)));
  return images;
}

// wrapImages は、読み込めた画像を、同期元と同じ要素で包む。markBrokenImages の後に呼ぶ。
export function wrapImages(images) {
  for (const img of images) {
    const inPicture = imageUnit(img) !== img;
    if (img.complete) img.decode().then(() => wrap(img), () => {});
    // <picture> の画像は、選び直されるたびに load が届く
    if (inPicture || !img.complete) img.addEventListener("load", () => wrap(img), { once: !inPicture });
  }
}

// wrap は、画像を1つ包む。包んだ後に選び直された画像は、大きさだけを判定し直す。位置は、包む前に控えて戻す。
function wrap(img) {
  if (!img.isConnected) return;
  const known = entries.find((entry) => entry.target === img);
  if (known && known.source === img.currentSrc) return;

  const putBack = keepScrollTop();
  if (known) {
    known.source = img.currentSrc;
    known.fluid = null;
    known.outer.classList.remove("is-fluid"); // 付けたままでは、大きさがあるように見える
    classifyImage(known);
  } else {
    const entry = { ...frameImage(img), target: img, source: img.currentSrc, fluid: null };
    entries.push(entry);
    classifyImage(entry);
  }
  putBack();
}

// schedule は、大きさが決まっていない画像の判定を、次のフレームにまとめて行う。
function schedule() {
  if (waiting || !entries.some((entry) => entry.fluid === null)) return;
  waiting = requestAnimationFrame(() => {
    waiting = 0;
    entries.forEach(classifyImage);
  });
}

// onDiagramSettled は、図が1つ終わるたびに、成否にかかわらず呼ばれる。差し替えられた前の本文の図は知らせない。
// 描けた図の器には、同期元と同じクラスを付ける。
export function onDiagramSettled(block) {
  if (!block || !block.isConnected) return;
  block.querySelector(":scope > :is(.mermaid-rendered, .plantuml-rendered, .wavedrom-rendered)")?.classList.add("media-frame");
  notices.onDiagram(block);
}

// onAllDiagramsSettled は、すべての図が終わったときに1回呼ばれる。終わりは drawDiagrams の戻り値で待つので、何もしない。
export function onAllDiagramsSettled() {}

// onImageBroken は、読めない画像を span に置き換えた後に呼ばれる。包んだ画像が選び直しで読めなくなった場合も届く。
export function onImageBroken(span, focused) {
  entries = entries.filter((entry) => entry.outer.isConnected);
  const index = span.getAttribute(INDEX);
  if (index !== null) notices.onImage(Number(index), span);
}

// leaveExpand は、拡大画面の画像を本文に戻せたかを返す。拡大画面がないので、いつも false。
export function leaveExpand(img) {
  return false;
}
