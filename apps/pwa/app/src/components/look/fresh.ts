import { autoHats, glassColors, keepsakes, type Look, lookOf } from "@app/ui";

function fewest(keys: string[], had: Map<string, number>, start: number): string {
  let best = keys[start % keys.length] ?? "";
  for (let i = 0; i < keys.length; i++) {
    const key = keys[(start + i) % keys.length] ?? "";
    if ((had.get(key) ?? 0) < (had.get(best) ?? 0)) best = key;
  }
  return best;
}

const count = (words: string[]) => {
  const had = new Map<string, number>();
  for (const w of words) had.set(w, (had.get(w) ?? 0) + 1);
  return had;
};

export function freshLook(
  taken: { id: string; avatar: string }[],
  start = Math.floor(Math.random() * 1e6),
): Look {
  const looks = taken.map((p) => lookOf(p.id, p.avatar));
  return {
    hat: fewest(autoHats, count(looks.map((l) => l.hat)), start),
    color: fewest(Object.keys(glassColors), count(looks.map((l) => l.color)), start >> 5),
    item: fewest(Object.keys(keepsakes), count(looks.map((l) => l.item)), start >> 9),
  };
}
