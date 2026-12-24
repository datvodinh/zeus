import { expect, test } from "vitest";
import { atOnce, keySpend, modeLabel, quietLabel } from "./options.ts";

test.each([
  ["", "Off"],
  ["21:00-07:00", "21:00 to 7:00"],
  ["09:30-10:00", "9:30 to 10:00"],
  ["00:00-12:00", "0:00 to 12:00"],
])("quiet hours %j read %s", (value, want) => {
  expect(quietLabel(value)).toBe(want);
});

test("with AM and PM a full hour is said without its minutes", () => {
  document.documentElement.toggleAttribute("data-halves", true);
  try {
    expect(quietLabel("22:00-07:30").replaceAll(/\s/g, " ")).toBe("10 PM to 7:30 AM");
  } finally {
    document.documentElement.removeAttribute("data-halves");
  }
});

test("a number set from elsewhere stands among the usual ones, in order", () => {
  expect(atOnce(6).map((o) => o.label)).toEqual(["1", "2", "3", "4", "5", "6", "8"]);
  expect(atOnce(2)).toHaveLength(6);
  expect(keySpend(35).map((o) => o.label)).toEqual(["None", "$5", "$10", "$20", "$35", "$50", "$100"]);
});

test("a mode this app does not know reads as the first one", () => {
  expect(modeLabel("ask_every")).toBe("Ask every step");
  expect(modeLabel("")).toBe("Work on their own");
});
