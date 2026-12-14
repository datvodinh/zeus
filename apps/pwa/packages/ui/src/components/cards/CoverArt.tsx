/** One shape of the art: a path, a gray (0–3) or the accent (-1), and a stroke width when it is a line. */
export interface ArtShape {
  d: string;
  tone: number;
  alpha?: number;
  stroke?: number;
}

/** FNV-1a over the id's UTF-16 units, as the Apple apps' `ArtShapes.hash`. */
export function artHash(s: string): number {
  let h = 2166136261;
  for (let i = 0; i < s.length; i++) h = Math.imul(h ^ s.charCodeAt(i), 16777619) >>> 0;
  return h;
}

const rect = (x: number, y: number, w: number, h: number, r: number) =>
  `M${x + r} ${y}h${w - 2 * r}a${r} ${r} 0 0 1 ${r} ${r}v${h - 2 * r}a${r} ${r} 0 0 1 ${-r} ${r}h${-(w - 2 * r)}a${r} ${r} 0 0 1 ${-r} ${-r}v${-(h - 2 * r)}a${r} ${r} 0 0 1 ${r} ${-r}z`;
const circle = (cx: number, cy: number, r: number) =>
  `M${cx - r} ${cy}a${r} ${r} 0 1 0 ${2 * r} 0a${r} ${r} 0 1 0 ${-2 * r} 0z`;

/** The shapes of one id's art, in a 175 × 132 box: the same composition and places as `ArtShapes.build` in
 * `apps/apple/App/Sources/Common/Covers.swift`, so a thing has one picture on every app. */
export function artShapes(seed: string): ArtShape[] {
  let h = artHash(seed);
  const kind = h % 6;
  const r = (n: number) => {
    h = Math.imul((h ^ (h >>> 15)) >>> 0, 2246822507) >>> 0;
    return h % n;
  };
  const out: ArtShape[] = [];
  switch (kind) {
    case 0: {
      const cx = 120 + r(30);
      const cy = 96 + r(20);
      out.push({ d: circle(cx, cy, 92), tone: 0 }, { d: circle(cx, cy, 64), tone: 1 });
      out.push({ d: circle(cx, cy, 36), tone: 2 });
      const dx = 28 + r(20);
      const dy = 28 + r(12);
      out.push({ d: circle(dx, dy, 5), tone: -1, alpha: 0.85 });
      break;
    }
    case 1:
      out.push({ d: rect(18, 40, 96, 70, 14), tone: 0 }, { d: rect(40, 28, 104, 76, 14), tone: 1 });
      out.push(
        { d: rect(64, 16, 96, 70, 14), tone: 2 },
        { d: rect(78, 32, 44, 5, 2.5), tone: -1, alpha: 0.7 },
      );
      out.push({ d: rect(78, 44, 64, 5, 2.5), tone: 3 }, { d: rect(78, 56, 52, 5, 2.5), tone: 3 });
      break;
    case 2: {
      const hi = r(8);
      for (let i = 0; i < 8; i++) {
        const bh = 24 + r(70);
        const d = rect(18 + i * 18.5, 118 - bh, 10, bh, 5);
        out.push(i === hi ? { d, tone: -1, alpha: 0.85 } : { d, tone: 1 + (i % 2) });
      }
      break;
    }
    case 3: {
      const cx = 2 + r(4);
      const cy = 1 + r(2);
      for (let y = 0; y < 5; y++)
        for (let x = 0; x < 8; x++) {
          const on = x >= cx && x < cx + 2 && y >= cy && y < cy + 2;
          const d = circle(20 + x * 19.5, 22 + y * 23, on ? 4.5 : 3);
          out.push(on ? { d, tone: -1, alpha: 0.85 } : { d, tone: 2 });
        }
      break;
    }
    case 4: {
      const left = r(2) !== 0;
      for (let q = 0; q < 4; q++)
        out.push({ d: rect(left ? -20 : 25 + q * 34, -20, 170 - q * 34, 150 - q * 34, 30 - q * 5), tone: q });
      out.push({ d: circle(left ? 150 : 28, 110, 5), tone: -1, alpha: 0.85 });
      break;
    }
    default:
      for (let j = 0; j < 7; j++) {
        const y = 24 + j * 14;
        const a = 6 + r(10);
        const d = `M-4 ${y}C40 ${y - a} 80 ${y + a} 120 ${y}C160 ${y - a} 170 ${y - a} 180 ${y}`;
        out.push(j === 3 ? { d, tone: -1, alpha: 0.8, stroke: 2.2 } : { d, tone: 2, stroke: 2 });
      }
  }
  return out;
}

/** The generated cover (design system, Covers): one of six monochrome compositions picked by a hash of the id, in
 * four grays with one light accent, filling its box. Never a letter or a symbol. */
export function CoverArt({ seed }: { seed: string }) {
  return (
    <svg
      className="cover-art"
      viewBox="0 0 175 132"
      preserveAspectRatio="xMidYMid slice"
      aria-hidden
      data-testid="cover-art"
    >
      {artShapes(seed).map((s, i) => {
        const color = s.tone < 0 ? "var(--l1)" : `var(--art${s.tone + 1})`;
        return s.stroke ? (
          // biome-ignore lint/suspicious/noArrayIndexKey: the shapes of one seed never change order
          <path
            key={i}
            d={s.d}
            fill="none"
            stroke={color}
            strokeWidth={s.stroke}
            strokeLinecap="round"
            opacity={s.alpha}
          />
        ) : (
          // biome-ignore lint/suspicious/noArrayIndexKey: the shapes of one seed never change order
          <path key={i} d={s.d} fill={color} opacity={s.alpha} />
        );
      })}
    </svg>
  );
}
