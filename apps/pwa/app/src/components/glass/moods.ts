import { blinks, held, mix, pulse, wave } from "./math.ts";
import { closedLid, heart, type Lids, lids, line, type Shape } from "./shapes.ts";

interface Eye extends Shape {
  x: number;
  z: number;
  open: number;
  gaze: readonly [number, number];
  looks: boolean;
  plain?: "shut" | "line";
}
export interface Body {
  sy: number;
  lean: number;
  roll: number;
  ears: number;
  lift: number;
  dim: number;
}
export interface Pose {
  eyes: [Eye, Eye];
  body: Partial<Body>;
}

type Side = -1 | 1;
const SPREAD = 0.315;

const both = (f: (side: Side) => Eye): [Eye, Eye] => [f(-1), f(1)];
const place = (side: Side, shape: Shape, more: Partial<Eye> = {}): Eye => ({
  x: side * SPREAD,
  z: 1.02,
  open: 1,
  gaze: [0, 0],
  looks: false,
  ...shape,
  ...more,
});
const eye = (side: Side, lid: Lids = {}, more: Partial<Eye> = {}) =>
  place(side, lids(lid), { looks: true, ...more });
const happy = (side: Side, up = 0, more: Partial<Eye> = {}) =>
  place(side, lids({ rx: 0.235, rz: 0.235 + 0.05 * up, cheek: 0.68 }), { z: 1.05, ...more });

export const moods = {
  ready(t: number, toward?: readonly [number, number]): Pose {
    const gaze =
      toward ??
      held(t, 7.2, [
        [0, [0, 0.05]],
        [1.9, [0.42, 0.12]],
        [3.1, [0.3, -0.1]],
        [4, [-0.42, 0.12]],
        [5.6, [0, 0.05]],
      ] as const);
    return {
      eyes: both((s) => eye(s, {}, { gaze, open: blinks(t, 7.2, [1.75, 5.45, 5.75]) })),
      body: { sy: 0.012 * wave(t, 0.3), lean: gaze[0] * 0.02, ears: 0.12 * pulse(t, 7.2, 3, 0.12) },
    };
  },
  hello(t: number): Pose {
    const wide = { rx: 0.21, rz: 0.265 };
    const winks = t % 2.8 > 0.6;
    return {
      eyes: [eye(-1, wide, { z: 1.04 }), winks ? happy(1, 0, { z: 1.03 }) : eye(1, wide, { z: 1.04 })],
      body: { roll: 0.07 * wave(t, 0.72), sy: 0.02 * wave(t, 1.44), ears: 0.15 * wave(t, 1.44) },
    };
  },
  think(t: number): Pose {
    const right = held(t, 4.4, [
      [0, 1],
      [2.2, 0],
    ]);
    const g = right ? 0.44 : -0.44;
    return {
      eyes: both((s) => {
        const w = s < 0 ? right : 1 - right;
        return eye(
          s,
          { rz: 0.255 - 0.065 * w, top: 0.98 - 0.44 * w, slant: 0.1 * s },
          {
            x: s * SPREAD + g * 0.13,
            z: 1.1,
            gaze: [g, 0.44 - 0.18 * w],
            open: blinks(t, 4.4, [2.12, 4.32]),
          },
        );
      }),
      body: { roll: g * 0.09, sy: 0.01 * wave(t, 0.5) },
    };
  },
  work(t: number): Pose {
    const g = 0.48 * wave(t, 1.15);
    return {
      eyes: both((s) =>
        eye(
          s,
          { rx: 0.205, top: 0.36, slant: 0.03 * s },
          { z: 1, gaze: [g, -0.06], open: blinks(t, 5.1, [4.4]) },
        ),
      ),
      body: { sy: 0.03 * wave(t, 1.7), lean: g * 0.02 },
    };
  },
  write(t: number): Pose {
    const c = (t % 1.5) / 1.5;
    const g = c < 0.82 ? mix(-0.5, 0.5, c / 0.82) : mix(0.5, -0.5, (c - 0.82) / 0.18);
    return {
      eyes: both((s) =>
        eye(
          s,
          { rx: 0.195, rz: 0.225, top: 0.12 },
          { z: 0.92, gaze: [g, -0.36], open: blinks(t, 4.5, [2.75]) },
        ),
      ),
      body: { sy: -0.015 + 0.008 * wave(t, 2), lean: g * 0.02 },
    };
  },
  read(t: number): Pose {
    const p = ((t % 4.2) + 4.2) % 4.2;
    const row = Math.floor(p / 1.4);
    const q = (p % 1.4) / 1.4;
    const stops = [-0.5, -0.17, 0.16, 0.48];
    const g =
      q < 0.84 ? (stops[Math.min(3, Math.floor(q / 0.21))] as number) : mix(0.48, -0.5, (q - 0.84) / 0.16);
    return {
      eyes: both((s) =>
        eye(
          s,
          { rx: 0.19, rz: 0.225, top: 0.74 },
          { z: 1, gaze: [g, 0.02 - 0.16 * row], open: blinks(t, 4.2, [4.08]) },
        ),
      ),
      body: { lean: g * 0.035, sy: -0.008 * row + 0.008 * wave(t, 0.5) },
    };
  },
  screen(t: number): Pose {
    const gaze = held(t, 3.6, [
      [0, [-0.44, 0.22]],
      [0.9, [0.42, 0.3]],
      [1.8, [0.3, -0.22]],
      [2.7, [-0.32, -0.14]],
    ] as const);
    return {
      eyes: both((s) => eye(s, { rx: 0.19, rz: 0.235 }, { z: 1.04, gaze, open: blinks(t, 3.6, [2.62]) })),
      body: { lean: gaze[0] * 0.05, roll: gaze[0] * 0.05, sy: -0.055 * pulse(t, 0.9, 0.42, 0.1) },
    };
  },
  search(t: number): Pose {
    const g = 0.46 * wave(t, 0.3);
    const q = g / 0.92 + 0.5;
    return {
      eyes: both((s) => {
        const w = s > 0 ? q : 1 - q;
        return eye(
          s,
          { rx: 0.15 + 0.085 * w, rz: 0.15 + 0.14 * w },
          { x: s * SPREAD + g * 0.13, z: 1.04, gaze: [g * 0.85, 0] },
        );
      }),
      body: { lean: g * 0.09, roll: g * 0.05 },
    };
  },
  listen(t: number): Pose {
    const a = Math.abs(wave(t, 0.65)) * 0.6 + 0.4 * Math.abs(wave(t, 1.15, 0.11));
    return {
      eyes: both((s) =>
        eye(
          s,
          { rx: 0.195 + 0.025 * a, rz: 0.25 + 0.065 * a },
          { z: 1.06, gaze: [0, 0.16], open: blinks(t, 4.3, [3.6]) },
        ),
      ),
      body: { sy: 0.035 * a, ears: 0.22 * a },
    };
  },
  queue(t: number): Pose {
    const g = held(t, 6, [
      [0, -0.44],
      [2.9, 0.44],
    ]);
    return {
      eyes: both((s) =>
        eye(
          s,
          { rx: 0.21, rz: 0.22, top: 0.1, slant: -0.12 * s },
          { z: 0.99, gaze: [g, -0.34], open: blinks(t, 6, [2.5, 5.6], 0.3) },
        ),
      ),
      body: { sy: -0.03 + 0.018 * wave(t, 0.28) },
    };
  },
  ask(t: number): Pose {
    const c = t % 2.6;
    const j = c < 1 ? Math.max(0, wave(c, 1)) : 0;
    return {
      eyes: both((s) =>
        eye(
          s,
          { rx: 0.245, rz: 0.3 + 0.02 * j },
          { z: 1.07, gaze: [0.06, 0.36], open: blinks(t, 5.2, [4.5]) },
        ),
      ),
      body: { lift: 0.15 * j, sy: 0.05 * j - 0.05 * pulse(t, 2.6, 0.5, 0.12), ears: 0.2 * j },
    };
  },
  done(t: number): Pose {
    const c = t % 1.7;
    const j = c < 0.62 ? Math.sin((Math.PI * c) / 0.62) : 0;
    return {
      eyes: both((s) => happy(s, j)),
      body: {
        lift: 0.2 * j,
        sy: (j > 0 ? 0.09 : 0) - 0.1 * pulse(t, 1.7, 0.62, 0.14),
        roll: 0.05 * wave(t, 0.294),
        ears: -0.3 * j,
      },
    };
  },
  thanks(t: number): Pose {
    const p = Math.max(0, wave(t, 1.05)) ** 2;
    return {
      eyes: both((s) => place(s, heart(1 + 0.13 * p), { z: 1.03 })),
      body: { sy: 0.04 * p, roll: 0.03 * wave(t, 0.52) },
    };
  },
  ship(t: number): Pose {
    return {
      eyes: both((s) =>
        eye(s, { rx: 0.215, rz: 0.27 }, { z: 1.12, gaze: [0, 0.46], open: blinks(t, 3.7, [3.1]) }),
      ),
      body: {
        lift: 0.16 + 0.05 * wave(t, 0.55),
        sy: 0.055 + 0.012 * wave(t, 0.55, 0.25),
        ears: -0.28 - 0.06 * wave(t, 0.55),
      },
    };
  },
  error(t: number): Pose {
    return {
      eyes: both((s) =>
        eye(
          s,
          { rx: 0.225, rz: 0.26, top: 0.22, slant: -0.78 * s },
          { z: 0.97 + 0.01 * wave(t, 0.35), gaze: [-0.05, -0.36], open: blinks(t, 4.6, [3.2], 0.14) },
        ),
      ),
      body: { roll: 0.1, sy: -0.045 + 0.01 * wave(t, 0.35), ears: 0.5 },
    };
  },
  offline(): Pose {
    return { eyes: both((s) => place(s, line(0.12), { plain: "line" })), body: { sy: -0.03, dim: 1 } };
  },
  sleep(t: number): Pose {
    return {
      eyes: both((s) => place(s, closedLid(), { plain: "shut", z: 0.92 + 0.012 * wave(t, 0.24) })),
      body: { sy: 0.03 * wave(t, 0.24) - 0.05, ears: 0.42 },
    };
  },
} satisfies Record<string, (t: number, toward?: readonly [number, number]) => Pose>;

export type Mood = keyof typeof moods;
