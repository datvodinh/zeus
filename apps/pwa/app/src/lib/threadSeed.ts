let seed = "";

export function seedThread(words: string) {
  seed = words;
}

export function takeSeed(): string {
  const words = seed;
  seed = "";
  return words;
}
