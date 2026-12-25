export type Point = readonly [number, number];
export interface Shape {
  points: Point[];
  stroke: number;
}
export interface Lids {
  rx?: number;
  rz?: number;
  top?: number;
  slant?: number;
  cheek?: number;
}

const HALF = 20;
const EDGE = 0.036;
const ROUND = 2.25;

const thereAndBack = (points: Point[], stroke: number): Shape => ({
  points: [...points, ...points.toReversed()],
  stroke,
});

function along(corners: readonly Point[]): Point[] {
  const [a, b] = [corners[0] as Point, corners[1] as Point];
  const points: Point[] = [];
  for (let i = 0; i < HALF; i++)
    points.push([a[0] + ((b[0] - a[0]) * i) / HALF, a[1] + ((b[1] - a[1]) * i) / HALF]);
  return [...points, b];
}

export function closedLid(): Shape {
  const points: Point[] = [];
  for (let i = 0; i <= HALF; i++) {
    const u = (i / HALF) * 2 - 1;
    points.push([0.165 * u, 0.045 - 0.11 * (1 - Math.abs(u) ** 2.6)]);
  }
  return thereAndBack(points, EDGE);
}

export const line = (reach: number): Shape =>
  thereAndBack(
    along([
      [-reach, 0],
      [reach, 0],
    ]),
    0.045,
  );

export function heart(size: number): Shape {
  const last = 2 * HALF + 1;
  const points: Point[] = [];
  for (let i = 0; i <= last; i++) {
    const u = (i / last) * 2 - 1;
    const a = Math.PI * u;
    const k = 0.0122 * size;
    const x = k * 16 * Math.sin(a) ** 3;
    const z = k * (13 * Math.cos(a) - 5 * Math.cos(2 * a) - 2 * Math.cos(3 * a) - Math.cos(4 * a) + 2.5);
    points.push([x * 1.06, z * 1.04 - 0.085 * Math.exp(-((a / 0.42) ** 2))]);
  }
  return { points, stroke: 0.012 };
}

export function lids({ rx = 0.2, rz = 0.245, top = 1.2, slant = 0, cheek = 2.2 }: Lids): Shape {
  const a = rx - EDGE;
  const b = rz - EDGE;
  const soft = 0.06;
  const upper: [number, number][] = [];
  const lower: [number, number][] = [];
  for (let i = 0; i <= HALF; i++) {
    const u = -a * Math.cos((Math.PI * i) / HALF);
    const h = b * Math.max(0, 1 - Math.abs(u / a) ** ROUND) ** (1 / ROUND);
    const lid = top * b + slant * u - (top < 1 ? EDGE * 0.3 : 0);
    const near = Math.max(soft - Math.abs(h - lid), 0) / soft;
    const under = 1 - (u / (rx * 1.02)) ** 2;
    upper.push([u, top < 1.1 ? Math.min(h, lid) - near * near * soft * 0.25 : h]);
    lower.push([
      u,
      cheek < 2.1 ? Math.max(-h, -cheek * b + b * Math.sqrt(Math.max(0, under)) + EDGE * 0.9) : -h,
    ]);
  }
  const open = upper.map((p, i) => p[1] >= (lower[i] as [number, number])[1]);
  const first = open.indexOf(true);
  const last = open.lastIndexOf(true);
  for (let i = 0; i <= HALF; i++) {
    if (open[i]) continue;
    const j = i < first ? first : i > last ? last : i;
    const [x, z] = upper[j] as [number, number];
    const corner: [number, number] = [x, (z + (lower[j] as [number, number])[1]) / 2];
    upper[i] = corner;
    lower[i] = [...corner];
  }
  return { points: [...upper, ...lower.toReversed()], stroke: EDGE };
}
