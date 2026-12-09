// jsdom has no matchMedia: this one answers (min-width: Npx) and (max-width: Npx) from a width the test sets.
type Listener = (e: MediaQueryListEvent) => void;

let width = 390;
let dark = false;
const lists = new Map<string, Set<Listener>>();

function matches(query: string): boolean {
  const min = /min-width:\s*(\d+)px/.exec(query);
  const max = /max-width:\s*(\d+)px/.exec(query);
  if (min) return width >= Number(min[1]);
  if (max) return width <= Number(max[1]);
  if (query.includes("prefers-color-scheme: dark")) return dark;
  return false;
}

function mediaQuery(query: string): MediaQueryList {
  let set = lists.get(query);
  if (!set) {
    set = new Set();
    lists.set(query, set);
  }
  const listeners = set;
  return {
    media: query,
    get matches() {
      return matches(query);
    },
    onchange: null,
    addEventListener: (_: string, f: Listener) => listeners.add(f),
    removeEventListener: (_: string, f: Listener) => listeners.delete(f),
    addListener: (f: Listener) => listeners.add(f),
    removeListener: (f: Listener) => listeners.delete(f),
    dispatchEvent: () => true,
  } as unknown as MediaQueryList;
}

function announce() {
  for (const [query, set] of lists)
    for (const f of set) f({ matches: matches(query), media: query } as MediaQueryListEvent);
}

/** The window's width as the app's media queries see it: 390 is a phone, 1200 the wide window. */
export function setWindowWidth(px: number): void {
  width = px;
  window.matchMedia = mediaQuery;
  announce();
}

/** Whether the system asks for the dark appearance. */
export function setSystemDark(on: boolean): void {
  dark = on;
  window.matchMedia = mediaQuery;
  announce();
}
