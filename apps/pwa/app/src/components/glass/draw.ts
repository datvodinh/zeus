import { cellsOf, trace } from "./cells.ts";
import type { Head } from "./head.ts";
import { clamp, mix } from "./math.ts";
import { BODY, type Fit, FLOOR, ink, pools, shades, spots, VIEW, worn } from "./places.gen.ts";

type Pen = CanvasRenderingContext2D;
type Picture = ImageBitmap | HTMLImageElement;

const MIDDLE = 224;
const EYE_WIDE = 128;
const EYE_TALL = 134;
const CELL = 0.036;

export function draw(head: Head): boolean {
  const c = head.canvas.getContext("2d");
  const { body, asleep, hat, item } = head.pictures;
  if (!c || !body?.image) return false;
  const pixels = head.canvas.width;
  const k = pixels / VIEW.size;
  const { sy, lean, roll } = head.body;
  const tall = 1 + sy.value;
  const wide = 1 - sy.value * 0.55;
  const flat = head.flat;
  c.setTransform(1, 0, 0, 1, 0, 0);
  c.clearRect(0, 0, pixels, pixels);
  c.setTransform(k, 0, 0, k, -(VIEW.x + head.aside) * k, -VIEW.y * k);
  pool(c, head, wide);
  c.save();
  c.translate(MIDDLE, FLOOR - head.lift * 116);
  c.rotate(roll.value * (1 - flat));
  c.transform(1, 0, -lean.value, 1, 0, 0);
  c.scale(wide, tall);
  c.translate(-MIDDLE, -FLOOR);
  if (flat < 1) {
    c.save();
    c.translate(MIDDLE, FLOOR);
    c.scale(1 + 0.28 * flat, 1 - 0.42 * flat);
    c.translate(-MIDDLE, -FLOOR);
    glass(c, head, body.image, (1 - 0.5 * head.dim) * (1 - flat) ** 0.6, k);
    c.restore();
  }
  if (flat > 0 && asleep?.image) {
    c.save();
    c.translate(MIDDLE, FLOOR);
    c.scale(1 - 0.2 * (1 - flat), 1 + 0.6 * (1 - flat));
    c.translate(-MIDDLE, -FLOOR - 6.4);
    c.globalAlpha = flat ** 0.6;
    c.drawImage(asleep.image, BODY.x, BODY.y, BODY.size, BODY.size);
    c.restore();
  }
  eyes(c, head, k);
  const fit = worn[head.look.hat];
  if (hat?.image && fit) wear(c, head, hat.image, fit);
  c.restore();
  if (hat?.image && !fit) top(c, head, hat.image, tall);
  if (head.leaving?.picture.image)
    hold(c, head, head.leaving.item, head.leaving.picture.image, head.leaving.grown, head.leaving);
  if (item?.image) hold(c, head, head.look.item, item.image, head.tool.grown.value, head.tool);
  return true;
}

function shade(c: Pen, reach: number, stops: readonly (readonly [number, string])[]) {
  const glow = c.createRadialGradient(0, 0, 0, 0, 0, reach);
  for (const [at, color] of stops) glow.addColorStop(at, color);
  c.fillStyle = glow;
  c.fillRect(-reach, -reach, reach * 2, reach * 2);
}

function pool(c: Pen, head: Head, wide: number) {
  const high = 1 - Math.min(0.55, head.lift * 1.5);
  const reach = mix(104, 138, head.flat) * wide * (0.72 + 0.28 * high);
  const dark = head.look.theme === "dark";
  const color = (pools[head.look.color] ?? pools.clear)?.[head.look.theme] ?? shades.dark.color;
  const strong = (dark ? 0.3 : 0.34) * high * (1 - 0.5 * head.dim);
  c.save();
  c.translate(MIDDLE, FLOOR + 1);
  c.scale(1, 0.085);
  shade(c, reach, [
    [0, `rgba(${color},${strong})`],
    [0.62, `rgba(${color},${strong * 0.55})`],
    [1, `rgba(${color},0)`],
  ]);
  c.restore();
}

let sheet: HTMLCanvasElement | null = null;

function glass(c: Pen, head: Head, image: Picture, strength: number, k: number) {
  const ears = head.body.ears.value;
  c.globalAlpha = strength;
  if (Math.abs(ears) < 0.004) {
    c.drawImage(image, BODY.x, BODY.y, BODY.size, BODY.size);
    return;
  }
  const size = Math.round(BODY.size * k);
  sheet ??= document.createElement("canvas");
  if (sheet.width !== size) {
    sheet.width = size;
    sheet.height = size;
  }
  const pen = sheet.getContext("2d");
  if (!pen) return;
  const scale = size / BODY.size;
  const ratio = image.width / size;
  const low = Math.round((194 - BODY.y) * scale);
  const from = Math.round((156 - BODY.y) * scale);
  pen.clearRect(0, 0, size, size);
  pen.drawImage(image, 0, low * ratio, image.width, (size - low) * ratio, 0, low, size, size - low);
  for (let y = from; y < low; y++) {
    const up = (low - y) / (low - from);
    const out = ears * up * up * 22 * scale;
    pen.drawImage(image, 0, y * ratio, image.width / 2, ratio, -out, y, size / 2, 1);
    pen.drawImage(image, image.width / 2, y * ratio, image.width / 2, ratio, size / 2 + out, y, size / 2, 1);
  }
  c.drawImage(sheet, BODY.x, BODY.y, BODY.size, BODY.size);
}

function eyes(c: Pen, head: Head, k: number) {
  const close = clamp((170 - head.wide) / 66, 0, 1);
  const gap = 0.94 * mix(1, 1.06, close) * mix(1.02, 1.1, close);
  const smaller = (head.look.hat === "glasses" ? 0.86 : 1) * mix(1, 1.24, close);
  c.fillStyle = ink[head.look.theme];
  c.lineJoin = "round";
  c.lineCap = "round";
  for (const [i, e] of head.pose.eyes.entries()) {
    const side = i ? 1 : -1;
    const size = (e.plain ? mix(0.76, 1, 0.3) : 0.76) * smaller;
    const dots = Math.max(head.canvas.width / head.wide, Math.round(CELL * EYE_TALL * size * k));
    const cell = dots / k;
    const cells = cellsOf(e, head.open[i as 0 | 1], cell / (EYE_TALL * size));
    if (!cells) continue;
    const looks = e.looks ? 1 : 0;
    const x = Math.round(((e.x - side * 0.315 + 0.13 * e.gaze[0] * looks) * EYE_WIDE) / cell);
    const y = Math.round(((e.z - 1.02 + 0.09 * e.gaze[1] * looks) * 125) / cell);
    const out = (0.315 * EYE_WIDE * gap) / cell;
    const start =
      side > 0
        ? Math.max(1, Math.round(out + cells.left))
        : -Math.max(1, Math.round(out - cells.right)) - cells.wide;
    c.save();
    c.globalAlpha = 1 - 0.35 * head.dim;
    c.translate(MIDDLE + start * cell + head.body.lean.value * 30, 303 + (e.plain === "shut" ? 0 : 5));
    const at = c.getTransform();
    const upright = Math.abs(at.b) < 0.004 && Math.abs(at.c) < 0.004;
    if (upright) c.setTransform(k, 0, 0, k, Math.round(at.e), Math.round(at.f));
    for (const [cx, cy, w, h] of cells.runs) c.fillRect((cx + x) * cell, (cy - y) * cell, w * cell, h * cell);
    if (!upright) {
      c.translate((x - cells.left) * cell, (cells.drop - y) * cell);
      c.scale(cells.sx * cell * 0.93, cells.sy * cell * 0.93);
      c.beginPath();
      trace(c, e.points);
      c.fill();
    }
    c.restore();
  }
}

function wear(c: Pen, head: Head, image: Picture, fit: Fit) {
  const on = head.hat.on.value;
  const now = ([awake, flat]: readonly [number, number]) => awake + flat * head.flat;
  c.globalAlpha = (1 - 0.35 * head.dim) * clamp(on * 1.6, 0, 1);
  c.translate(MIDDLE, fit.at + now(fit.dy) - 46 * (1 - on));
  c.scale(now(fit.wide), now(fit.high));
  c.translate(-MIDDLE, -fit.at);
  c.drawImage(image, 0, 0, 448, 448);
}

function top(c: Pen, head: Head, image: Picture, tall: number) {
  const { hat, flat, lift } = head;
  const { roll, lean, sy } = head.body;
  const on = hat.on.value;
  const high = mix(222.6 * tall, 117, flat);
  const tilt = roll.value * (1 - flat);
  const hovers = head.look.hat === "halo" ? 3 * Math.sin(head.t * 2.1) : 0;
  c.save();
  c.globalAlpha = (1 - 0.35 * head.dim) * clamp(on * 1.6, 0, 1);
  c.translate(
    MIDDLE + high * (Math.sin(tilt) + lean.value) + (head.look.hat === "flower" ? 26 * flat : 0),
    FLOOR -
      52 * (1 - on) -
      lift * 116 -
      high * Math.cos(tilt) -
      clamp((hat.y.value - lift - sy.value * 0.8) * 70, -3, 16) +
      hovers,
  );
  c.rotate(hat.roll + lean.value * 0.6);
  c.translate(-MIDDLE, -195);
  if (head.look.hat === "propeller") {
    const frame = Math.floor(hat.spin) % 12;
    const side = image.width / 4;
    c.drawImage(image, (frame % 4) * side, Math.floor(frame / 4) * side, side, side, 0, 0, 448, 448);
  } else c.drawImage(image, 0, 0, 448, 448);
  c.restore();
}

function hold(
  c: Pen,
  head: Head,
  name: string,
  image: Picture,
  grown: number,
  at: { y: number; roll: number },
) {
  const place = spots[name];
  if (!place || grown < 0.01) return;
  const { color, strength } = shades[head.look.theme];
  const size = 176 * place.scale * grown;
  const x = place.x + (place.x > 300 ? 16 : 146) * head.flat;
  const y = place.y + (place.floats ? at.y + (name === "balloon" ? 34 : 48) * head.flat : 0);
  c.save();
  c.globalAlpha = (1 - 0.35 * head.dim) * Math.min(1, grown * 1.5);
  if (!place.floats) {
    c.save();
    c.translate(x, place.y - 3);
    c.scale(1, 0.12);
    shade(c, size * 0.44, [
      [0, `rgba(${color},${strength[0]})`],
      [0.6, `rgba(${color},${strength[1]})`],
      [1, `rgba(${shades.dark.color},0)`],
    ]);
    c.restore();
  }
  c.translate(x, y);
  if (place.floats) c.rotate(at.roll);
  c.drawImage(image, -place.holdX * size, -place.holdY * size, size, size);
  c.restore();
}
