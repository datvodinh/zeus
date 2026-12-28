import { Bubbles } from "./bubbles.ts";
import { keysHigh } from "./keyboard.ts";
import { pages, plays, settles, travels } from "./motion.ts";
import { type Change, type Place, type Read, type Ride, reads, rides, turns } from "./rides.ts";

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
  private words = "";
  private turned = false;
  private last?: Read<HTMLElement>;
  private hop = 0;
  private end = 0;
  private far = 0;
  private off = 0;
  private view = 0;
  private cut: Animation[] = [];
  private bubbles = new Bubbles();

  /** Told on every scroll, and says whether it may be yours: a browser scrolls by itself when lines break anew, before
   *  `keeps` has looked where the page stood. Near the first of the rows that are known, those above it are measured too. */
  sees(page: HTMLElement, column: HTMLElement): boolean {
    if (wordsOf(column) !== this.words || page.clientWidth !== this.wide) return false;
    this.at(page);
    if (this.view < this.far + page.clientHeight / 2) {
      const [end, far] = [endOf(column) - this.low, this.view - page.clientHeight];
      this.knows(this.lay(column, end, far), end, far);
    }
    return true;
  }

  private at(page: HTMLElement) {
    this.view = page.scrollTop;
    this.off = Math.max(0, page.scrollHeight - page.clientHeight - page.scrollTop);
  }

  private knows(now: Map<HTMLElement, Place>, end: number, far: number) {
    this.places = new Map(Array.from(now).filter(([, { below, high }]) => end - below + high >= far));
    this.end = end;
    this.far = far;
    if (plays()) this.bubbles.sees(this.places.keys());
  }

  /** Asked before anything is measured: whether the lines have broken anew since. */
  breaks(column: HTMLElement) {
    const words = wordsOf(column);
    this.turned = !!this.words && words !== this.words;
    this.words = words;
    if (this.turned) this.bubbles.stops();
  }

  /** What you read keeps its place on the page, wherever above it lines came or went. A page that is `near` its end then
   *  goes there in the same movement. */
  keeps(page: HTMLElement, near: number) {
    this.hop = 0;
    if (!this.turned && page.clientWidth === this.wide) return;
    this.last = reads(this.onPage(), page.clientHeight, this.last);
    if (!this.last) return;
    const { row, part, line } = this.last;
    const to = row.offsetTop + part * row.offsetHeight - line;
    page.scrollTop = page.scrollHeight - page.clientHeight - to < near ? page.scrollHeight : to;
    this.hop = page.scrollTop - to;
  }

  private onPage() {
    return Array.from(this.places, ([row, { below, high }]) => ({
      row,
      top: this.end - below - this.view,
      high,
    })).filter(({ row }) => row.isConnected);
  }

  go(page: HTMLElement, column: HTMLElement, ends: boolean, moves: boolean) {
    const style = getComputedStyle(column);
    const low = Number.parseFloat(style.paddingBottom) || 0;
    const keys = Number.parseFloat(keysHigh()) || 0;
    const end = endOf(column) - low;
    const far = page.scrollTop - page.clientHeight;
    const now = this.lay(column, end, far);
    const stands = ends ? undefined : this.onTop();
    const box = low - this.low - (keys - this.keys);
    const shrinks = box <= -STEP && !page.parentElement?.querySelector(".dock.morph");
    const lift = keys - this.keys + (shrinks ? box : 0) + this.off;
    if (this.turned && moves && plays()) {
      this.turn(turns(this.places, now, ends ? lift : this.hop, ends ? undefined : this.last));
    } else if (moves && page.clientWidth === this.wide && now.size && (ends || stands) && plays()) {
      this.ride(now, {
        gap: Number.parseFloat(style.rowGap) || 0,
        lift,
        page: page.clientHeight - low,
        stands,
      });
    }
    this.low = low;
    this.keys = keys;
    this.wide = page.clientWidth;
    this.knows(now, end, far);
    this.at(page);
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

  /** The lines have broken anew. Rows that are still on their way go on from where they got to, all in one step with the
   *  bubbles. */
  private turn(rows: Map<HTMLElement, { from: number; part: number }>) {
    const timing = travels();
    for (const [row, one] of rows) one.from += left(row);
    this.bubbles.turns(rows, timing);
    for (const [row, { from }] of rows) {
      for (const run of running(row)) run.cancel();
      if (Math.abs(from) >= 0.5) row.animate(alongside(from), { ...timing, id: RIDE, composite: "add" });
    }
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

const endOf = (column: HTMLElement) => column.offsetTop + column.offsetHeight;

/** The width that a chat has its lines for. The column itself may still be on its way there. */
const wordsOf = (column: HTMLElement) => getComputedStyle(column).getPropertyValue("--col");

/** Whether it stands over the page and not in its column, as the greeting does, also while it fades. */
const floats = (el: HTMLElement) => getComputedStyle(el).position === "absolute";

const running = (row: HTMLElement) => row.getAnimations().filter(({ id }) => id === RIDE);

const left = (row: HTMLElement) =>
  running(row).length ? new DOMMatrixReadOnly(getComputedStyle(row).transform).m42 : 0;

/** A browser draws a row that only moves ahead of the page, and the bubbles, which grow, with the page. The outline is what
 *  keeps the two together: it cannot be drawn ahead. */
const alongside = (from: number): PropertyIndexedKeyframes => ({
  transform: [`translateY(${from}px)`, "translateY(0px)"],
  outlineOffset: ["0px", "0px"],
});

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
