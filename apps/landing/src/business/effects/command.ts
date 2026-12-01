const TYPE_EVERY = 38;

/**
 * What it does: the bar types the request of one department after another. When a request is typed, a dot flies
 * from the send button to that department's tile, the tile lights, and a little later shows its tick. Runs only
 * while the tiles are on screen. With motion reduced, the first tile is simply lit.
 */
export function startCommand(still: boolean): () => void {
  const bar = document.querySelector(".cmd");
  const text = document.getElementById("cmdt");
  const button = bar?.querySelector("b");
  const dot = document.getElementById("fly");
  const grid = document.getElementById("deps");
  const tiles = [...document.querySelectorAll<HTMLElement>(".dep")];
  if (!bar || !text || !button || !dot || !grid) return () => {};
  if (still) {
    tiles[0]?.classList.add("hot");
    return () => {};
  }

  const timers = new Set<number>();
  let typing = 0;
  let index = 0;
  let onScreen = false;
  let busy = false;

  const later = (run: () => void, after: number) => {
    const timer = window.setTimeout(() => {
      timers.delete(timer);
      run();
    }, after);
    timers.add(timer);
  };

  /** Flies the dot from the send button to the tile, over the section that holds them both. */
  const fly = (tile: HTMLElement) => {
    const origin = dot.parentElement?.getBoundingClientRect();
    const screen = tile.querySelector(".scr")?.getBoundingClientRect();
    if (!origin || !screen) return;
    const from = button.getBoundingClientRect();
    const at = (rect: DOMRect) =>
      `translate(${rect.left + rect.width / 2 - origin.left}px,${rect.top + rect.height / 2 - origin.top}px)`;
    dot.animate(
      [
        { transform: `${at(from)} scale(1)`, opacity: 1 },
        { transform: `${at(screen)} scale(1)`, opacity: 1, offset: 0.86 },
        { transform: `${at(screen)} scale(5)`, opacity: 0 },
      ],
      { duration: 640, easing: "cubic-bezier(.5,0,.2,1)" },
    );
  };

  const send = (tile: HTMLElement) => {
    bar.classList.add("go");
    fly(tile);
    later(() => bar.classList.remove("go"), 260);
    later(() => tile.classList.add("hot"), 540);
    later(() => tile.classList.add("fin"), 2300);
    later(() => {
      index = (index + 1) % tiles.length;
      type();
    }, 3400);
  };

  const type = () => {
    const tile = tiles[index];
    if (!onScreen || !tile) {
      busy = false;
      return;
    }
    busy = true;
    const ask = tile.dataset.ask ?? "";
    let typed = 0;
    text.textContent = "";
    for (const other of tiles) other.classList.remove("hot", "fin");
    typing = window.setInterval(() => {
      typed++;
      text.textContent = ask.slice(0, typed);
      if (typed < ask.length) return;
      clearInterval(typing);
      later(() => send(tile), 380);
    }, TYPE_EVERY);
  };

  const seen = new IntersectionObserver(
    (entries) => {
      onScreen = entries[0]?.isIntersecting ?? false;
      if (onScreen && !busy) type();
    },
    { threshold: 0.15 },
  );
  seen.observe(grid);

  return () => {
    seen.disconnect();
    clearInterval(typing);
    for (const timer of timers) clearTimeout(timer);
  };
}
