export interface Spot {
  x: number;
  y: number;
  scale: number;
  floats: boolean;
  holdX: number;
  holdY: number;
}
export type Fit = Record<"dy" | "wide" | "high", readonly [awake: number, flat: number]> & { at: number };

export const VIEW = { x: 4, y: 8, size: 440 } as const;
export const BODY = { x: 56, y: 108, size: 336 } as const;
export const FLOOR = 417.6;
export const HEAD_WIDE = 246 / VIEW.size;
export const HEAD_LOW = (FLOOR - VIEW.y) / VIEW.size;
export const ink = { dark: "#ffffff", light: "#0a0a0b" } as const;
export const shades = {
  dark: { color: "0,0,0", strength: [0.5, 0.3] },
  light: { color: "40,40,52", strength: [0.34, 0.2] },
} as const;
export const pools: Record<string, { dark: string; light: string }> = {
  clear: { dark: "190,192,200", light: "70,70,84" },
  honey: { dark: "255,162,0", light: "217,98,0" },
  coral: { dark: "255,74,34", light: "201,32,10" },
  rose: { dark: "255,47,154", light: "187,13,110" },
  grape: { dark: "143,70,255", light: "82,22,204" },
  sky: { dark: "15,139,255", light: "10,69,207" },
  mint: { dark: "0,213,150", light: "0,134,110" },
};
export const worn: Record<string, Fit> = {
  glasses: { dy: [-3, 58], wide: [1.15, 0], high: [1.2, -0.12], at: 311 },
  shades: { dy: [-93, 86], wide: [1, -0.03], high: [1, -0.1], at: 311 },
  goggles: { dy: [-13, 88], wide: [1, 0], high: [1, -0.1], at: 229 },
  headphones: { dy: [0, 88], wide: [1, 0.24], high: [1, -0.34], at: 256 },
  scarf: { dy: [2, 20], wide: [1, 0.27], high: [1, -0.3], at: 390 },
};
export const spots: Record<string, Spot> = {
  mug: { x: 378, y: 427, scale: 0.84, floats: false, holdX: 0.52, holdY: 0.919 },
  laptop: { x: 224, y: 433, scale: 0.7, floats: false, holdX: 0.5, holdY: 0.898 },
  gamepad: { x: 224, y: 433, scale: 0.68, floats: false, holdX: 0.52, holdY: 0.933 },
  books: { x: 380, y: 428, scale: 0.8, floats: false, holdX: 0.49, holdY: 0.944 },
  duck: { x: 380, y: 427, scale: 0.84, floats: false, holdX: 0.49, holdY: 0.89 },
  plant: { x: 382, y: 427, scale: 0.92, floats: false, holdX: 0.49, holdY: 0.906 },
  gift: { x: 380, y: 429, scale: 0.8, floats: false, holdX: 0.5, holdY: 0.952 },
  camera: { x: 380, y: 427, scale: 0.8, floats: false, holdX: 0.5, holdY: 0.904 },
  magnifier: { x: 384, y: 318, scale: 0.92, floats: true, holdX: 0.43, holdY: 0.45 },
  pencil: { x: 384, y: 322, scale: 0.98, floats: true, holdX: 0.52, holdY: 0.455 },
  wrench: { x: 384, y: 320, scale: 0.94, floats: true, holdX: 0.48, holdY: 0.48 },
  brush: { x: 384, y: 320, scale: 0.98, floats: true, holdX: 0.5, holdY: 0.474 },
  balloon: { x: 392, y: 236, scale: 1.18, floats: true, holdX: 0.5, holdY: 0.49 },
  bulb: { x: 388, y: 196, scale: 0.72, floats: true, holdX: 0.5, holdY: 0.44 },
};
export const madeFor: Record<string, string> = {
  magnifier: "search",
  pencil: "write",
  wrench: "work",
  brush: "write",
};
export const spins: Record<string, number> = {
  work: 17,
  ship: 21,
  done: 11,
  write: 9,
  search: 7,
  think: 6,
  sleep: 1.2,
  offline: 0,
  error: 1,
};
