import type { Point, Shape } from "./shapes.ts";

export type Run = readonly [x: number, y: number, wide: number, high: number];
export interface Cells {
  runs: Run[];
  wide: number;
  left: number;
  right: number;
  sx: number;
  sy: number;
  drop: number;
}

const GRID = 48;
const MID = GRID / 2;
const seen = new Map<string, Cells>();
let sheet: CanvasRenderingContext2D | null = null;

function paper(): CanvasRenderingContext2D | null {
  if (!sheet) {
    const canvas = document.createElement("canvas");
    canvas.width = GRID;
    canvas.height = GRID;
    sheet = canvas.getContext("2d", { willReadFrequently: true });
  }
  return sheet;
}

export function trace(c: CanvasRenderingContext2D, points: readonly Point[]) {
  for (const [i, [x, z]] of points.entries()) {
    if (i) c.lineTo(x, -z);
    else c.moveTo(x, -z);
  }
}

function gather(ink: Uint8ClampedArray): Run[] {
  const on = (x: number, y: number) => (ink[(y * GRID + x) * 4 + 3] ?? 0) > 127;
  const runs: Run[] = [];
  for (let y = 0; y < GRID; y++)
    for (let x = 0; x < GRID; x++) {
      if (!on(x, y)) continue;
      let end = x;
      while (end + 1 < GRID && on(end + 1, y)) end++;
      runs.push([x - MID, y - MID, end - x + 1, 1]);
      x = end;
    }
  for (let x = 0; x < GRID; x++)
    for (let y = 0; y < GRID; y++) {
      if (!on(x, y)) continue;
      let end = y;
      while (end + 1 < GRID && on(x, end + 1)) end++;
      if (end > y) runs.push([x - MID, y - MID, 1, end - y + 1]);
      y = end;
    }
  return runs;
}

export function cellsOf(shape: Shape, open: number, cell: number): Cells | null {
  const tall = Math.max(0.05, open);
  const key = `${cell.toFixed(4)},${shape.stroke.toFixed(3)},${tall.toFixed(2)}:${shape.points
    .map((p) => `${Math.round(p[0] * 150)},${Math.round(p[1] * 150)}`)
    .join()}`;
  const known = seen.get(key);
  if (known) return known;
  const c = paper();
  if (!c) return null;
  const xs = shape.points.map((p) => p[0]);
  const zs = shape.points.map((p) => p[1]);
  const x0 = Math.min(...xs) - shape.stroke;
  const x1 = Math.max(...xs) + shape.stroke;
  const z0 = (Math.min(...zs) - shape.stroke) * tall;
  const z1 = (Math.max(...zs) + shape.stroke) * tall;
  const wide = Math.max(1, Math.round((x1 - x0) / cell));
  const high = Math.max(1, Math.round((z1 - z0) / cell));
  const sx = wide / (x1 - x0);
  const sz = high / (z1 - z0);
  const top = -z1 * sz;
  const drop = Math.round(top) - top;
  c.setTransform(1, 0, 0, 1, 0, 0);
  c.clearRect(0, 0, GRID, GRID);
  c.translate(MID - x0 * sx, MID + drop);
  c.scale(sx, sz * tall);
  c.lineJoin = "round";
  c.lineCap = "round";
  c.beginPath();
  trace(c, shape.points);
  c.closePath();
  c.lineWidth = shape.stroke * 2;
  c.fill();
  c.stroke();
  const runs = gather(c.getImageData(0, 0, GRID, GRID).data);
  const cells: Cells = {
    runs: runs.length ? runs : [[0, 0, wide, 1]],
    wide,
    left: x0 * sx,
    right: x1 * sx,
    sx,
    sy: sz * tall,
    drop,
  };
  if (seen.size > 600) seen.clear();
  seen.set(key, cells);
  return cells;
}
