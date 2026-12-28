import { Bubbles } from "./bubbles.ts";
import { keysHigh } from "./keyboard.ts";
import { pages, plays, settles, travels } from "./motion.ts";
import { type Change, keeps, type Place, type Ride, rides } from "./rides.ts";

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
  private turns = false;
  private end = 0;
  private far = 0;
  private off = 0;
  private view = 0;
  private cut: Animation[] = [];
  private bubbles = new Bubbles();

  /** Told on every scroll. Further up than the rows are known, those that stand there are measured too. */
  sees(page: HTMLElement, column: HTMLElement) {
    this.at(page);
    if (this.view >= this.far || wordsOf(column) !== this.words || page.clientWidth !== this.wide) return;
    const [end, far] = [endOf(column) - this.low, this.view - page.clientHeight];
    this.knows(this.lay(column, end, far), end, far);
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
    this.turns = !!this.words && words !== this.words;
    this.words = words;
    if (this.turns) this.bubbles.stops();
  }

  /** What you read keeps its height on the page, wherever above it lines came or went. */
  keeps(page: HTMLElement) {
    const read = this.turns || page.clientWidth !== this.wide ? this.read(page) : undefined;
    if (!read) return;
    const now = { top: read.row.offsetTop, high: read.row.offsetHeight };
    const to = keeps(read, now, page.clientHeight);
    if (Math.abs(page.scrollTop - to) >= 1) page.scrollTop = to;
  }

  private read(page: HTMLElement) {
    let read: { row: HTMLElement; top: number; high: number } | undefined;
    for (const [row, { below, high }] of this.places) {
      const top = this.end - below - this.view;
      if (row.isConnected && top <= page.clientHeight / 2 && (!read || top > read.top))
        read = { row, top, high };
    }
    return read;
  }

  go(page: HTMLElement, column: HTMLElement, ends: boolean, moves: boolean) {
    const style = getComputedStyle(column);
    const low = Number.parseFloat(style.paddingBottom) || 0;
    const keys = Number.parseFloat(keysHigh()) || 0;
    const end = endOf(column) - low;
    const far = page.scrollTop - page.clientHeight;
    const now = this.lay(column, end, far);
    const stands = ends ? undefined : this.turns ? this.read(page)?.row : this.onTop();
    const follows = this.turns || page.clientWidth === this.wide;
    if (moves && follows && now.size && (ends || stands) && plays()) {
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
    const timing = this.turns ? travels() : came && way > change.page / 2 ? pages() : settles();
    const runs = Array.from(rows).flatMap(([row, ride]) => {
      if (this.turns && this.bubbles.grows(row, timing)) ride.low = undefined;
      return start(row, ride, timing);
    });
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

const endOf = (column: HTMLElement) => column.offsetTop + column.offsetHeight;

/** The width that a chat has its lines for. The column itself may still be on its way there. */
const wordsOf = (column: HTMLElement) => getComputedStyle(column).getPropertyValue("--col");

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
