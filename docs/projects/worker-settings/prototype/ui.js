// Small builders the screens share, on the app's own classes (mgrp, mcell, tg, popup, mbtn).

export const esc = (s) => String(s).replace(/[&<>"]/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" })[c]);

export const grp = (head, cells) =>
  `<div>${head ? `<div class="mh">${esc(head)}</div>` : ""}<div class="mgrp">${cells.filter(Boolean).join("")}</div></div>`;

/** A row: a label, a line under it when it has one, and what stands at its end. */
export function cell(label, { sub = "", bad = false, value = "", end = "", act = "", mono = false } = {}) {
  const text = sub
    ? `<span class="two"><span>${esc(label)}</span><small class="${bad ? "bad" : "l2"}${mono ? " mono" : ""}">${esc(sub)}</small></span>`
    : `<span>${esc(label)}</span>`;
  const right = end || (value ? `<span class="v">${esc(value)}</span>` : "");
  if (act) return `<button type="button" class="mcell press" data-act="${esc(act)}">${text}${right}</button>`;
  return `<div class="mcell">${text}${right}</div>`;
}

export const toggle = (label, on, act = "", off = false) =>
  `<button type="button" class="tg${on ? " on" : ""}" role="switch" aria-checked="${on}" aria-label="${esc(label)}"${
    act ? ` data-act="${esc(act)}"` : ""
  }${off ? " disabled" : ""}></button>`;

/** The app's pop-up menu: options are [value, words]. */
export const pick = (label, value, options, set = "") =>
  `<span class="popup end"><select aria-label="${esc(label)}"${set ? ` data-set="${esc(set)}"` : ""}>${options
    .map(([v, words]) => `<option value="${esc(v)}"${v === value ? " selected" : ""}>${esc(words)}</option>`)
    .join("")}</select><span class="l2" aria-hidden="true">⌄</span></span>`;

export const dots = '<span class="v dots" aria-label="Applying"><i></i><i></i><i></i></span>';
export const chev = '<span class="v l3" aria-hidden="true">›</span>';
export const button = (words, act = "", kind = "") =>
  `<button type="button" class="mbtn ${kind}"${act ? ` data-act="${esc(act)}"` : ""}>${esc(words)}</button>`;

export const command = (text) =>
  `<div class="cmdbox"><code>${esc(text)}</code>${button("Copy", "copy")}</div>`;

export const sheet = (title, body, buttons) =>
  `<div class="psheet" role="dialog" aria-label="${esc(title)}"><b>${esc(title)}</b>${body}<div class="btns">${buttons.join("")}</div></div>`;

export const frame = (label, html, cls = "") =>
  `<figure class="${cls}"><figcaption>${esc(label)}</figcaption>${html}</figure>`;

export const phone = (title, body, over = "") =>
  `<div class="phone"><div class="bar"><span aria-hidden="true">‹</span><b>${esc(title)}</b></div><div class="pbody">${body}</div>${over}</div>`;
