import { globSync, readFileSync } from "node:fs";
import { expect, test } from "vitest";

const ui = `${import.meta.dirname}/../../../../packages/ui/src/styles`;
const sheets = [...globSync(`${import.meta.dirname}/**/*.css`), ...globSync(`${ui}/*.css`)];
const names = (file: string) =>
  new Set([...readFileSync(file, "utf8").matchAll(/(?:^|[;{\s])(--[\w-]+)\s*:/g)].map((m) => m[1]!));

test("no stylesheet gives a color or size of the theme another meaning", () => {
  const theme = names(`${ui}/theme.css`);
  const others = sheets.filter((file) => !file.endsWith("theme.css"));
  expect(theme).toContain("--faint");
  expect(others.length).toBeGreaterThan(20);
  expect(
    others.flatMap((file) => [...names(file)].filter((n) => theme.has(n)).map((n) => `${file} ${n}`)),
  ).toEqual([]);
});
