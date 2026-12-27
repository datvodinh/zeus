import type { Page } from "@playwright/test";

/** `test.use(MOVES)`: for the tests of a file that looks at how something moves, scrolls or is dragged. */
export const MOVES = { contextOptions: { reducedMotion: "no-preference" as const } };

interface Row {
  id: number;
  top: number;
  bottom: number;
  shows: number;
  showsTo: number;
  gap: number;
}

export interface Picture {
  at: number;
  top: number;
  box: number;
  rows: Row[];
}

/** Every picture the browser paints of a chat's rows while `act` happens, and for `ms` from its start. */
export async function pictures(app: Page, act: () => Promise<unknown>, ms = 1500): Promise<Picture[]> {
  await app.evaluate((ms) => {
    if (matchMedia("(prefers-reduced-motion: reduce)").matches)
      throw new Error("nothing moves: test.use(MOVES)");
    const w = window as unknown as { film: Promise<unknown>; ids?: WeakMap<Element, number>; last?: number };
    const ids = (w.ids ??= new WeakMap());
    const id = (el: Element) => {
      if (!ids.has(el)) ids.set(el, (w.last = (w.last ?? 0) + 1));
      return ids.get(el) ?? 0;
    };
    const picture = () => {
      const feed = document.querySelector(".feed");
      const page = feed?.parentElement?.getBoundingClientRect();
      const box = document.querySelector(".dockwrap > .dock")?.getBoundingClientRect();
      const [top, low] = [page?.top ?? 0, box?.top ?? innerHeight];
      const all = Array.from(feed?.children ?? []).filter(
        (el) => (el as HTMLElement).offsetHeight,
      ) as HTMLElement[];
      const rows = all.map((el, i) => {
        const at = el.getBoundingClientRect();
        const next = all[i + 1];
        const gap = next ? next.offsetTop - el.offsetTop - el.offsetHeight : 0;
        const shown = at.bottom > top && at.top < low;
        const cut = shown
          ? /^inset\((.+)\)$/.exec(getComputedStyle(el).clipPath)?.[1]?.split(" ")
          : undefined;
        const [over = 0, , under = over] = (cut ?? []).map((side) => Math.max(0, Number.parseFloat(side)));
        return {
          id: id(el),
          top: at.top,
          bottom: at.bottom,
          shows: at.top + over,
          showsTo: at.bottom - under,
          gap,
        };
      });
      return { at: Number(document.timeline.currentTime), top, box: low, rows };
    };
    // What a script reads between two frames may never be on the screen: the app moves its rows in ResizeObservers, which
    // the next frame calls before its paint, shallow elements first, until nothing changes any more. So a picture is taken
    // in one as well, of an element deeper than any of the app's, and once more after each further round.
    const nest = document.body.appendChild(document.createElement("div"));
    nest.style.cssText = "position: absolute; top: 0; width: 1px";
    nest.innerHTML = "<div>".repeat(60);
    const deep = Array.from(nest.querySelectorAll("div")).slice(-10);
    const film = [picture()];
    let round = 0;
    const next = () => {
      paints.disconnect();
      const el = deep[round];
      if (el) paints.observe(el);
    };
    const paints = new ResizeObserver(() => {
      if (round) film.pop();
      film.push(picture());
      round += 1;
      next();
    });
    w.film = (async () => {
      const from = performance.now();
      while (performance.now() - from < ms) {
        await new Promise(requestAnimationFrame);
        round = 0;
        next();
      }
      await new Promise(requestAnimationFrame);
      paints.disconnect();
      nest.remove();
      return film;
    })();
  }, ms);
  await act();
  return app.evaluate(() => (window as unknown as { film: Promise<never> }).film);
}

const FASTEST = 0.0125;
const ROOM = 24;

// What is wrong in them: a hole between two rows that nothing left behind, a row that shows over the next one, and one that
// did not go to its new place, in sight or not, but stood there from one picture to the next.
export function faults(film: Picture[]): string[] {
  const found: string[] = [];
  const highs = new Map<number, number>();
  const seen = new Map<number, number[]>();
  for (const { rows } of film) for (const { id, top } of rows) seen.set(id, [...(seen.get(id) ?? []), top]);
  const way = (id: number) => Math.max(...(seen.get(id) ?? [0])) - Math.min(...(seen.get(id) ?? [0]));
  for (const [i, { at, top, box, rows }] of film.entries()) {
    const show = (from: number, to: number) => Math.min(to, box) - Math.max(from, top);
    const hidden = ({ shows, showsTo }: Row) => show(shows, showsTo) <= 0;
    const high = new Map(rows.map((row) => [row.id, row.bottom - row.top]));
    for (const [id, now] of high) highs.set(id, Math.max(now, highs.get(id) ?? 0));
    const left = Array.from(highs, ([id, most]) => (high.has(id) ? most - (high.get(id) ?? 0) : most + ROOM));
    const free = 2 + left.reduce((sum, one) => sum + one, 0);
    const say = (what: string, by: number, row: number) =>
      found.push(`${i}, ${Math.round(at)} ms: ${what} ${Math.round(by)}, row ${row}`);
    for (const [k, row] of rows.entries()) {
      const next = rows[k + 1];
      if (next) {
        const hole = show(row.bottom + row.gap, next.shows);
        if (hole > free) say("a hole of", hole, k);
        const over = show(next.shows, row.showsTo);
        if (over > 2) say("shows over the next by", over, k);
      }
      const last = film[i - 1];
      const was = last?.rows.find(({ id }) => id === row.id);
      if (!last || !was || (hidden(was) && hidden(row))) continue;
      const by = Math.abs(row.top - was.top);
      if (by > 6 + way(row.id) * Math.min(1, (at - last.at) * FASTEST)) say("jumps by", by, k);
    }
  }
  return found;
}
