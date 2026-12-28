const DRAWN = ".says, .plainsay, .me, .brief, .told, .passed, .askcard, .fboxes";
const ASIDE = "-9999px";

interface Size {
  wide: number;
  high: number;
}

interface Way {
  of: HTMLElement;
  to: PropertyIndexedKeyframes;
  adds?: boolean;
  /** How much less room than its height a bubble takes at the start. */
  less?: number;
}

/** What the messages of a chat are drawn on. When their lines break anew it goes to its new size in one movement, and the
 *  words in it stand where they will be from the start. What has no room on it yet is cut. */
export class Bubbles {
  private sizes = new Map<HTMLElement, Size>();
  private runs: { of: HTMLElement; run: Animation; less?: number }[] = [];

  sees(rows: Iterable<HTMLElement>) {
    const now = new Map<HTMLElement, Size>();
    const onWay = this.onWay();
    for (const row of rows)
      for (const bubble of bubblesOf(row))
        now.set(bubble, (onWay.has(bubble) && this.sizes.get(bubble)) || sizeOf(bubble));
    this.sizes = now;
  }

  /** From here on each has the size of its new lines. One that is still on its way starts from where it got to. */
  stops() {
    for (const { of, run, less } of this.runs) {
      if (less === undefined || run.playState !== "running" || !this.sizes.has(of)) continue;
      const { wide, high } = sizeOf(of);
      this.sizes.set(of, { wide, high: high - less * (1 - (run.effect?.getComputedTiming().progress ?? 1)) });
    }
    for (const { run } of this.runs) run.cancel();
    this.runs = [];
  }

  /** Each row keeps a `part` of its height in place. All of them are measured before the first one moves: a page that is
   *  shorter for a moment scrolls, and each measure in between would lay it out once more. */
  turns(rows: Iterable<[HTMLElement, { part: number }]>, timing: KeyframeAnimationOptions) {
    const ways = Array.from(rows, ([row, { part }]) => this.grows(row, part)).flat();
    for (const { of, to, adds, less } of ways)
      this.runs.push({ of, less, run: of.animate(to, adds ? { ...timing, composite: "add" } : timing) });
  }

  /** The row has its new height at once. What its bubbles lack of it on the way is room over its first part and under its
   *  last one, so nothing that stands outside of it is laid out again. Yours is as wide as its words, so a cut would go
   *  through them: it has its new size at once too, in the middle of its place, where one more line fits between two rows. */
  private grows(row: HTMLElement, part: number): Way[] {
    const ways: Way[] = [];
    let less = 0;
    for (const of of bubblesOf(row)) {
      const [was, now] = [this.sizes.get(of), sizeOf(of)];
      if (!was || (now.high === was.high && now.wide === was.wide)) continue;
      const by = now.high - was.high;
      less += by;
      this.sizes.set(of, now);
      if (getComputedStyle(of).alignSelf === "flex-end") {
        const out = way(-by / 2, 0);
        if (by) ways.push({ of, to: { marginTop: out, marginBottom: out }, adds: true, less: by });
        continue;
      }
      ways.push({ of, to: { height: way(was.high, now.high), ...cut(of) }, less: 0 });
      const words = inFlow(of)[0];
      if (words && part * by) ways.push({ of: words, to: { marginTop: way(-part * by, 0) }, adds: true });
    }
    const parts = inFlow(row);
    const [first, last] = [parts[0], parts.at(-1)];
    if (first && part && less) ways.push({ of: first, to: { marginTop: way(part * less, 0) }, adds: true });
    if (last && part < 1 && less)
      ways.push({ of: last, to: { marginBottom: way((1 - part) * less, 0) }, adds: true });
    return ways;
  }

  private onWay() {
    return new Set(this.runs.flatMap(({ of, run }) => (run.playState === "running" ? [of] : [])));
  }
}

const way = (from: number, to: number) => [`${from}px`, `${to}px`];

const sizeOf = (of: HTMLElement): Size => ({ wide: of.offsetWidth, high: of.offsetHeight });

const bubblesOf = (row: HTMLElement) =>
  Array.from(row.querySelectorAll<HTMLElement>(DRAWN)).filter((el) => !el.parentElement?.closest(DRAWN));

const inFlow = (of: HTMLElement) =>
  Array.from(of.children).filter(
    (el): el is HTMLElement =>
      el instanceof HTMLElement && !!el.offsetHeight && getComputedStyle(el).position !== "absolute",
  );

/** Marks hang under a bubble, and plain words may have something wider in them. */
function cut(of: HTMLElement): PropertyIndexedKeyframes {
  const [plain, hangs] = [of.classList.contains("plainsay"), of.classList.contains("hangs")];
  if (!plain && !hangs) return { overflow: ["clip", "clip"] };
  const shows = `inset(${plain ? 0 : ASIDE} ${ASIDE} ${hangs ? "-14px" : 0})`;
  return { clipPath: [shows, shows] };
}
