export interface Place {
  below: number;
  high: number;
}

export interface Change<T> {
  gap: number;
  lift: number;
  page: number;
  stands?: T;
  rest?: ReadonlyMap<T, number>;
}

export interface Ride {
  from: number;
  to: number;
  top: number;
  low?: [number, number];
}

const FAR = 1.5;

// How far under its new place each row of a chat starts and, but for one that comes in without its `top`, ends. A new row
// does not show the `low` part of it that lies over a row which stood. `stands` keeps its place on a page away from the end.
export function rides<T>(
  was: ReadonlyMap<T, Place>,
  now: ReadonlyMap<T, Place>,
  { gap, lift, page, stands, rest }: Change<T>,
): { way: number; rows: Map<T, Ride> } {
  const all = Array.from(now, ([row, at]) => {
    const old = was.get(row);
    const by = old && at.below - old.below;
    return { row, at, by, top: old || stands !== undefined ? 0 : Math.max(0, at.high - page), from: 0 };
  });
  let last = all.findLast(({ by }) => by !== undefined)?.by ?? (all.at(-1)?.at.below ?? 0) + gap;
  for (const one of all.toReversed()) {
    last = one.by ?? last - one.top;
    one.from = last;
  }
  const less = stands === undefined ? -lift : (all.find(({ row }) => row === stands)?.from ?? 0);
  const rows = new Map<T, Ride>();
  let to = 0;
  let way = 0;
  let stood: { starts: number; to: number; below: number } | undefined;
  for (const { row, at, by, top, from } of all) {
    const ride: Ride = { from: from - less, to, top };
    const starts = ride.from + (rest?.get(row) ?? 0);
    if (stood) {
      const room = at.below - at.high - stood.below;
      const over = starts - stood.starts - room;
      if (over > 0) ride.low = [over, to - stood.to - room];
    }
    if (by !== undefined) stood = { starts, to, below: at.below };
    rows.set(row, ride);
    way = Math.max(way, Math.abs(ride.from - to));
    to += top;
  }
  return { way, rows: way > page * FAR ? new Map() : rows };
}

/** The line you read: in which row it is, how far down in it as a part of its height, and how far down on the page. */
export interface Read<T> {
  row: T;
  part: number;
  line: number;
}

/** Further up in a chat you read the row that covers the middle of the page, or the next one above. It keeps its first
 *  line, and one that begins above the page the line in the middle. While nobody scrolls you go on with the `last`. */
export function reads<T>(
  rows: Iterable<{ row: T; top: number; high: number }>,
  page: number,
  last?: Read<T>,
): Read<T> | undefined {
  let read: { row: T; top: number; high: number } | undefined;
  for (const one of rows) {
    if (one.row === last?.row && Math.abs(one.top + last.part * one.high - last.line) < 1) return last;
    if (one.top <= page / 2 && (!read || one.top > read.top)) read = one;
  }
  if (!read) return undefined;
  const { row, top, high } = read;
  const part = top < 0 ? Math.min(1, (page / 2 - top) / high) : 0;
  return { row, part, line: top + part * high };
}

/** How a row goes to its new place, and which part of its height stays where it is in it. */
export interface Turn {
  from: number;
  part: number;
}

/** How the rows of a chat, the last one first, go to their places when all their lines break anew: how far under it each
 *  starts, and which part of its height stays where it is in it. Rows above the one you read keep their last line, as all
 *  do at the end of a chat, and those under it their first, so that no word goes further than it must. */
export function turns<T>(
  was: ReadonlyMap<T, Place>,
  now: ReadonlyMap<T, Place>,
  lift: number,
  read?: Pick<Read<T>, "row" | "part">,
): Map<T, Turn> {
  const rows = new Map<T, Turn>();
  let under = read !== undefined;
  let from = 0;
  for (const [row, at] of now) {
    const mine = row === read?.row;
    const part = mine ? read.part : under ? 0 : 1;
    if (mine) under = false;
    const old = was.get(row);
    if (old) from = at.below - part * at.high - (old.below - part * old.high);
    rows.set(row, { from, part });
  }
  const less = (read && rows.get(read.row)?.from) ?? 0;
  for (const one of rows.values()) one.from += lift - less;
  return rows;
}

/** The rows that are on the page, or half a page from it, at some time of their way. `end` is where the chat ends, from the
 *  top of the page. */
export function onPage<T>(
  rows: ReadonlyMap<T, Turn>,
  now: ReadonlyMap<T, Place>,
  end: number,
  page: number,
): Set<T> {
  const seen = new Set<T>();
  for (const [row, { from }] of rows) {
    const at = now.get(row);
    if (!at) continue;
    const top = end - at.below;
    const [first, last] = [top + Math.min(from, 0), top + at.high + Math.max(from, 0)];
    if (first < page * 1.5 && last > -page / 2) seen.add(row);
  }
  return seen;
}
