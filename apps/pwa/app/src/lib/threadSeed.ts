interface Seed {
  words: string;
  from: string;
}

const none: Seed = { words: "", from: "" };
let seed = none;

export function seedThread(next: Partial<Seed>) {
  seed = { ...none, ...next };
}

export function takeSeed(): Seed {
  const now = seed;
  seed = none;
  return now;
}
