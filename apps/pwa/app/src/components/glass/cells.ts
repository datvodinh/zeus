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

const seen = new Map<string, Cells>();

export function trace(c: CanvasRenderingContext2D, points: readonly Point[]) {
  for (const [i, [x, z]] of points.entries()) {
    if (i) c.lineTo(x, -z);
    else c.moveTo(x, -z);
  }
}

function inside(shape: Shape, x: number, z: number): boolean {
  let turns = 0;
  for (const [i, [ax, az]] of shape.points.entries()) {
    const [bx, bz] = shape.points[(i + 1) % shape.points.length] as Point;
    const [dx, dz] = [bx - ax, bz - az];
    const long = dx * dx + dz * dz;
    const k = long > 0 ? Math.max(0, Math.min(1, ((x - ax) * dx + (z - az) * dz) / long)) : 0;
    if ((x - ax - k * dx) ** 2 + (z - az - k * dz) ** 2 <= shape.stroke ** 2) return true;
    const side = dx * (z - az) - (x - ax) * dz;
    if (az <= z && bz > z && side > 0) turns++;
    if (az > z && bz <= z && side < 0) turns--;
  }
  return turns !== 0;
}

function gather(on: (x: number, y: number) => boolean, wide: number, top: number, bottom: number): Run[] {
  const runs: Run[] = [];
  for (let y = top; y < bottom; y++)
    for (let x = 0; x < wide; x++) {
      if (!on(x, y)) continue;
      let end = x;
      while (end + 1 < wide && on(end + 1, y)) end++;
      runs.push([x, y, end - x + 1, 1]);
      x = end;
    }
  for (let x = 0; x < wide; x++)
    for (let y = top; y < bottom; y++) {
      if (!on(x, y)) continue;
      let end = y;
      while (end + 1 < bottom && on(x, end + 1)) end++;
      if (end > y) runs.push([x, y, 1, end - y + 1]);
      y = end;
    }
  return runs;
}

export function cellsOf(shape: Shape, open: number, cell: number): Cells {
  const tall = Math.max(0.05, open);
  const key = `${cell.toFixed(4)},${shape.stroke.toFixed(3)},${tall.toFixed(2)}:${shape.points
    .map((p) => `${Math.round(p[0] * 150)},${Math.round(p[1] * 150)}`)
    .join()}`;
  const known = seen.get(key);
  if (known) return known;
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
  const at = Math.round(top);
  const runs = gather(
    (x, y) => inside(shape, (x + 0.5) / sx + x0, (drop - y - 0.5) / (sz * tall)),
    wide,
    at,
    at + high,
  );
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
