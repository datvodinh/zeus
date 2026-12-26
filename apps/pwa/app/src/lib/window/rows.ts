import { keysHigh } from "./keyboard.ts";
import { pages, plays, settles } from "./motion.ts";
import { type Change, type Place, type Ride, rides } from "./rides.ts";

const STEP = 12;
const RIDE = "ride";
const OUT = -9999;

/** Tells before the next picture that a row may stand elsewhere: one came, went or grew, or the room under them did. */
export function watchRows(column: Element, tell: () => void): () => void {
  if (typeof ResizeObserver === "undefined") return () => {};
  const outer = new ResizeObserver(tell);
  const inner = new ResizeObserver(tell);
  outer.observe(column, { box: "border-box" });
  for (const el of [column, ...column.children]) inner.observe(el);
  const rows = new MutationObserver((changes) => {
    for (const { removedNodes, addedNodes } of changes) {
      for (const el of removedNodes) if (el instanceof Element) inner.unobserve(el);
      for (const el of addedNodes) if (el instanceof Element) inner.observe(el);
    }
    tell();
  });
  rows.observe(column, { childList: true });
  return () => {
    outer.disconnect();
    inner.disconnect();
    rows.disconnect();
  };
}

/** The rows of a chat as they stood when it last changed. */
export class Rows {
  private places = new Map<HTMLElement, Place>();
  private low = 0;
  private keys = 0;
  private wide = 0;
  private end = 0;
  private off = 0;
  private view = 0;
  private cut: Animation[] = [];

  sees(page: HTMLElement) {
    this.view = page.scrollTop;
    this.off = Math.max(0, page.scrollHeight - page.clientHeight - page.scrollTop);
  }

  go(page: HTMLElement, column: HTMLElement, ends: boolean, moves: boolean) {
    const style = getComputedStyle(column);
    const low = Number.parseFloat(style.paddingBottom) || 0;
    const keys = Number.parseFloat(keysHigh()) || 0;
    const end = column.offsetTop + column.offsetHeight - low;
    const far = page.scrollTop - page.clientHeight;
    const now = this.lay(column, end, far);
    const stands = ends ? undefined : this.onTop();
    if (moves && page.clientWidth === this.wide && now.size && (ends || stands) && plays()) {
      const box = low - this.low - (keys - this.keys);
      const shrinks = box <= -STEP && !page.parentElement?.querySelector(".dock.morph");
      const lift = keys - this.keys + (shrinks ? box : 0) + this.off;
      this.ride(now, {
        gap: Number.parseFloat(style.rowGap) || 0,
        lift,
        page: page.clientHeight - low,
        stands,
      });
    }
    this.places = new Map(Array.from(now).filter(([, { below, high }]) => end - below + high >= far));
    this.low = low;
    this.keys = keys;
    this.wide = page.clientWidth;
    this.end = end;
    this.sees(page);
  }

  /** What comes in as its last page shows all of itself, since you are about to scroll to it. */
  lands() {
    for (const run of this.cut) run.finish();
    this.cut = [];
  }

  private ride(now: Map<HTMLElement, Place>, change: Change<HTMLElement>) {
    const rest = new Map<HTMLElement, number>();
    let above: HTMLElement | undefined;
    for (const row of Array.from(now.keys()).toReversed()) {
      if (above && !this.places.has(row)) joins(row, above);
      rest.set(row, left(row));
      above = row;
    }
    const { way, rows } = rides(this.places, now, { ...change, rest });
    const came = Array.from(now.keys()).some((row) => !this.places.has(row));
    const timing = came && way > change.page / 2 ? pages() : settles();
    const runs = Array.from(rows).flatMap(([row, ride]) => start(row, ride, timing));
    if (Array.from(rows.values()).some(({ top }) => top)) this.cut = runs;
  }

  private lay(column: HTMLElement, end: number, far: number) {
    const now = new Map<HTMLElement, Place>();
    for (let row = column.lastElementChild; row; row = row.previousElementSibling) {
      if (!(row instanceof HTMLElement) || !row.offsetHeight || floats(row)) continue;
      now.set(row, { below: end - row.offsetTop, high: row.offsetHeight });
      if (row.offsetTop + row.offsetHeight < far && !this.places.has(row)) break;
    }
    return now;
  }

  private onTop() {
    const seen = Array.from(this.places).filter(([, { below, high }]) => this.end - below + high > this.view);
    return seen.findLast(([row]) => row.isConnected)?.[0];
  }
}

/** Whether it stands over the page and not in its column, as the greeting does, also while it fades. */
const floats = (el: HTMLElement) => getComputedStyle(el).position === "absolute";

const running = (row: HTMLElement) => row.getAnimations().filter(({ id }) => id === RIDE);

const left = (row: HTMLElement) =>
  running(row).length ? new DOMMatrixReadOnly(getComputedStyle(row).transform).m42 : 0;

/** A row that comes while the one above it is on its way goes the rest of that way with it. */
function joins(row: HTMLElement, above: HTMLElement) {
  for (const run of running(above)) {
    if (!(run.effect instanceof KeyframeEffect)) continue;
    const effect = new KeyframeEffect(run.effect);
    effect.target = row;
    const twin = new Animation(effect);
    twin.id = RIDE;
    twin.play();
    const starts = () => {
      twin.startTime = run.startTime;
    };
    if (run.pending) run.ready.then(starts, () => {});
    else starts();
  }
}

function start(
  row: HTMLElement,
  { from, to, top, low }: Ride,
  timing: KeyframeAnimationOptions,
): Animation[] {
  if (Math.abs(from - to) < 1 && !to) return [];
  const shift = [from, to].map((by) => `translateY(${by}px)`);
  const runs = [row.animate({ transform: shift }, { ...timing, id: RIDE, composite: "add" })];
  if (!top && !low) return runs;
  const shows = (low ?? [OUT, OUT]).map((by) => `inset(${top || OUT}px ${OUT}px ${by}px)`);
  return [...runs, row.animate({ clipPath: shows }, timing)];
}
