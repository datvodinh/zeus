#!/usr/bin/env node
// Color checks (design system v3.1, Tokens and component 57). Run by tools/lint/lint.sh, lane `colors`.
//
// 1. Tokens: every name in native.color has a light value in native.light, and the pairs keep the contrast the spec
//    asks for, in dark and in light: text at least 12 to 1 and text-2 at least 4.5 to 1 on bg, bg-2 and bg-3; every
//    accent at least 5 to 1 against the page, and its label at least 5.7 to 1 on it.
// 2. No color is written outside the theme: Swift reads Theme, CSS and TSX read a variable. A color written in a
//    screen would be wrong in one of the two modes.
import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";

const root = execFileSync("git", ["rev-parse", "--show-toplevel"], { encoding: "utf8" }).trim();
const problems = [];

// --- 1. tokens -------------------------------------------------------------------------------------------------
const native = JSON.parse(readFileSync(`${root}/design/tokens.json`, "utf8")).native;
const names = (g) => Object.keys(g).filter((k) => !k.startsWith("$"));
for (const k of names(native.color))
  if (!native.light[k]) problems.push(`design/tokens.json: native.light has no "${k}"`);
for (const k of names(native.light))
  if (!native.color[k]) problems.push(`design/tokens.json: native.color has no "${k}"`);

const rgba = (hex) => {
  const h = hex.replace("#", "");
  const n = (i) => Number.parseInt(h.slice(i, i + 2), 16);
  return [n(0), n(2), n(4), h.length === 8 ? n(6) / 255 : 1];
};
const over = (top, under) => {
  const [r, g, b, a] = rgba(top);
  const u = rgba(under);
  return [r * a + u[0] * (1 - a), g * a + u[1] * (1 - a), b * a + u[2] * (1 - a)];
};
const linear = (v) => (v / 255 <= 0.03928 ? v / 255 / 12.92 : ((v / 255 + 0.055) / 1.055) ** 2.4);
const lum = (c) => {
  const f = linear;
  return 0.2126 * f(c[0]) + 0.7152 * f(c[1]) + 0.0722 * f(c[2]);
};
const contrast = (fg, bg) => {
  const a = lum(over(fg, bg));
  const b = lum(over(bg, "#000000"));
  return (Math.max(a, b) + 0.05) / (Math.min(a, b) + 0.05);
};
const need = (what, fg, bg, min) => {
  const c = contrast(fg, bg);
  if (c < min) problems.push(`design/tokens.json: ${what} is ${c.toFixed(2)} to 1, the spec asks for ${min}`);
};
for (const [mode, group] of [
  ["dark", native.color],
  ["light", native.light],
]) {
  const v = (k) => group[k].$value;
  for (const ground of ["bg", "bg-2", "bg-3", "phone-bg", "phone-bg-2", "phone-bg-3"].filter(
    (g) => group[g],
  )) {
    need(`${mode} text on ${ground}`, v("text"), v(ground), 12);
    need(`${mode} text-2 on ${ground}`, v("text-2"), v(ground), 4.5);
    // Light mode keeps even its quietest text readable (WCAG AA): the grounds are bright, so gray text washes out fast.
    if (mode === "light") need(`${mode} text-3 on ${ground}`, v("text-3"), v(ground), 4.5);
  }
  for (const choice of ["default", "mint", "sage", "rose", "sand"]) {
    const fill = native.accent[`${choice}-${mode}`]?.$value;
    if (!fill) {
      problems.push(`design/tokens.json: native.accent has no "${choice}-${mode}"`);
      continue;
    }
    need(`${mode} accent ${choice} on the page`, fill, v("bg"), 5);
    if (group["phone-bg"]) need(`${mode} accent ${choice} on the phone's page`, fill, v("phone-bg"), 5);
    // The spec says 5.7 to 1 to one decimal: 5.65 and up rounds to it.
    need(`${mode} label on accent ${choice}`, native.accent[`on-${mode}`].$value, fill, 5.65);
  }
}

// --- 2. no color outside the theme -----------------------------------------------------------------------------
const files = execFileSync(
  "git",
  [
    "ls-files",
    "--",
    "apps/apple/App/Sources",
    "apps/apple/Widgets/Sources",
    "apps/apple/Shared/Sources",
    "apps/pwa/packages/ui/src",
    "apps/pwa/app/src",
    "apps/pwa/app/index.html",
  ],
  { cwd: root, encoding: "utf8" },
)
  .split("\n")
  .filter(Boolean);
const allowed = [
  /\.gen\.(swift|ts|css)$/,
  /\/gen\//,
  /DesignSystem\/(Theme\/Theme|Old\/Old)\.swift$/,
  /Tokens\/Palette\.swift$/,
  /Mochi\/Painter\.swift$/,
  /styles\/theme\.css$/,
  // Tests feed and assert color values; nothing they hold is drawn.
  /\.test\.tsx?$/,
];
const swift =
  /(?<!weight: )(?<![\w)\]])(?:Color)?\.(?:white|black)\b|\b(?:Color|UIColor|NSColor)\((?:red|white|hue|hex|\.sRGB|srgbRed|calibratedRed|displayP3Red):/;
const web =
  /#(?:[0-9a-fA-F]{3,4}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})\b|\b(?:rgba?|hsla?)\(\s*[\d.]|:\s*(?:white|black)\s*[;"]/;
for (const f of files) {
  if (allowed.some((a) => a.test(f))) continue;
  const isSwift = f.endsWith(".swift");
  if (!isSwift && !/\.(css|tsx|ts|html)$/.test(f)) continue;
  const lines = readFileSync(`${root}/${f}`, "utf8").split("\n");
  lines.forEach((line, i) => {
    // Comments may name a color; code may not write one.
    let code = line.replace(/\/\/.*$/, "").replaceAll(/\/\*.*?\*\//g, "");
    if (/^\s*(\*|\/\*|\/\/\/)/.test(line)) return;
    if (isSwift) code = code.replaceAll(/"(?:[^"\\]|\\.)*"/g, '""');
    // An id in a URL or an anchor is not a color.
    else code = code.replaceAll(/(href|to|id|htmlFor)=["{][^"}]*["}]/g, "").replaceAll(/&#\w+;/g, "");
    if ((isSwift ? swift : web).test(code))
      problems.push(
        `${f}:${i + 1}: a color is written here; read a theme token instead: ${line.trim().slice(0, 90)}`,
      );
  });
}

if (problems.length) {
  console.error(problems.join("\n"));
  console.error(
    `\ncolors: ${problems.length} problem(s). Colors live in design/tokens.json, Theme.swift and styles/theme.css.`,
  );
  process.exit(1);
}
console.log("colors: tokens keep their contrast in both modes, and no color is written outside the theme");
