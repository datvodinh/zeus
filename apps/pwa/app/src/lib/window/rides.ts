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

/** Where a page scrolls to so that the row you read stands as high on it as before, now that lines came or went in it and
 *  above it. Of one that began above the page the part in the middle stays there. `was` is measured from the page's top. */
export function keeps(was: { top: number; high: number }, now: { top: number; high: number }, page: number) {
  const share = was.top < 0 ? (page / 2 - was.top) / was.high : 0;
  return now.top + share * now.high - (share ? page / 2 : was.top);
}
