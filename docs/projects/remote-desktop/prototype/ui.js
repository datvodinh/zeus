// Small builders the screens share: a phone, a group of cells, a switch, the drawn screen.

export const esc = (s) => String(s).replace(/[&<>"]/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" })[c]);

export function phone(title, body, { sub = "", back = true, land = false, dark = false } = {}) {
  const bar = title
    ? `<div class="bar">${back ? '<span class="back">‹</span>' : ""}<span class="title">${esc(title)}${
        sub ? `<small>${esc(sub)}</small>` : ""
      }</span></div>`
    : "";
  return `<div class="phone${land ? " land" : ""}"${dark ? ' data-theme="dark"' : ""}>${bar}<div class="body${
    dark ? " dark" : ""
  }">${body}</div></div>`;
}

export function labelled(label, html) {
  return `<div><p class="label">${esc(label)}</p>${html}</div>`;
}

export function grp(cells, { head = "", foot = "" } = {}) {
  return `${head ? `<p class="grp-head">${esc(head)}</p>` : ""}<div class="grp">${cells.join("")}</div>${
    foot ? `<p class="grp-foot">${esc(foot)}</p>` : ""
  }`;
}

export function cell(title, { sub = "", value = "", icon = "", sw = null, chev = false, off = false, end = "" } = {}) {
  return `<div class="cell${off ? " off" : ""}">${icon ? `<span class="ico">${icon}</span>` : ""}<span class="t">${esc(title)}${
    sub ? `<span class="sub">${esc(sub)}</span>` : ""
  }</span>${value ? `<span class="v">${esc(value)}</span>` : ""}${sw === null ? "" : `<span class="switch${sw ? " on" : ""}"></span>`}${end}${
    chev ? '<span class="chev">›</span>' : ""
  }</div>`;
}

export function screen({ tag = "", mid = "", flat = false, cursor = true } = {}) {
  return `<div class="screen${flat ? " flat" : ""}${mid ? " dim" : ""}" data-theme="dark">
    <div class="w1"><div class="lines"><span></span><span></span><span></span></div></div>
    <div class="w2"><div class="lines"><span></span><span></span></div></div>
    <div class="dock"></div>${cursor ? '<span class="cursor">➤</span>' : ""}
    ${tag ? `<span class="tag">${esc(tag)}</span>` : ""}${mid ? `<div class="mid">${mid}</div>` : ""}
  </div>`;
}

export const status = (text, kind = "") => `<p class="status"><span class="dot ${kind}"></span>${esc(text)}</p>`;
