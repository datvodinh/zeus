#!/usr/bin/env node
// Saves the named attachments of an Xcode result bundle (the design-review screenshots: XCTAttachment.name, e.g.
// PChat) without Xcode, so it runs on Linux. Usage: attachments.mjs <bundle.xcresult> <out-dir>
//
// A bundle's Data/ holds objects, zstd-compressed (the `zstd` command decompresses them) unless they are files that
// do not compress, such as PNGs. Test summaries are in a
// length-prefixed text format where each value reads `_vV<length>:<value>`; an ActionTestAttachment carries `name`,
// `filename` and `payloadRef.id`, the object holding the file.
import { execFileSync } from "node:child_process";
import { mkdirSync, readFileSync, readdirSync, writeFileSync } from "node:fs";
import { extname, join } from "node:path";

const [bundle, out] = process.argv.slice(2);
if (!bundle || !out) {
  console.error("usage: attachments.mjs <bundle.xcresult> <out-dir>");
  process.exit(2);
}
const data = join(bundle, "Data");
const ZSTD = Buffer.from([0x28, 0xb5, 0x2f, 0xfd]);
function read(ref) {
  const path = join(data, `data.${ref}`);
  const raw = readFileSync(path);
  if (!raw.subarray(0, 4).equals(ZSTD)) return raw;
  return execFileSync("zstd", ["-dcq", path], { maxBuffer: 1 << 30, stdio: ["ignore", "pipe", "ignore"] });
}

function valueAfter(s, from, key) {
  const k = s.indexOf(key, from);
  if (k < 0) return null;
  const m = /_vV(\d+):/g;
  m.lastIndex = k;
  const hit = m.exec(s);
  if (!hit) return null;
  const start = hit.index + hit[0].length;
  return { value: s.slice(start, start + Number(hit[1])), end: start + Number(hit[1]) };
}

mkdirSync(out, { recursive: true });
const saved = new Map();
for (const f of readdirSync(data)) {
  if (!f.startsWith("data.")) continue;
  let s;
  try {
    s = read(f.slice(5)).toString("latin1");
  } catch {
    continue;
  }
  if (!s.includes("ActionTestAttachment")) continue;
  let at = s.indexOf("ActionTestAttachment");
  while (at >= 0) {
    const next = s.indexOf("ActionTestAttachment", at + 20);
    const chunk = s.slice(at, next < 0 ? s.length : next);
    const name = valueAfter(chunk, 0, "K4:name[");
    const file = valueAfter(chunk, 0, "K8:filename[");
    const ref = (() => {
      const p = chunk.indexOf("K10:payloadRef[");
      return p < 0 ? null : valueAfter(chunk, p, "K2:id[");
    })();
    at = next;
    if (!name || !ref || !/^\w+$/.test(name.value) || name.value.startsWith("kXCT")) continue;
    const ext = extname(file?.value || "") || ".bin";
    const target = join(out, name.value + ext);
    if (saved.has(target)) continue;
    try {
      writeFileSync(target, read(ref.value));
      saved.set(target, true);
    } catch (e) {
      console.error(`skip ${name.value}: ${e.message.split("\n")[0]}`);
    }
  }
}
console.log(`${saved.size} attachments in ${out}`);
