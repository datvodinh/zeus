import { waitFor } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { rawFiles } from "../../test/files.ts";
import { bodyVm } from "../../test/kindsKit.ts";
import { renderScreen } from "../../test/render.tsx";
import { FileArt } from "./FileArt.tsx";

const head = "customer,reason,amount\n";
const row = 'Northwind,"Charged twice, no credit note",2140.18\n';
const table = {
  columns: [
    { label: "customer", numeric: false },
    { label: "reason", numeric: false },
    { label: "amount", numeric: true },
  ],
  rows: [
    { anchor: "row:n", label: "Northwind", cells: ["Northwind", "Charged twice, no credit note", "2140.18"] },
  ],
};

class Seen {
  constructor(private readonly tell: (all: { isIntersecting: boolean }[]) => void) {}
  observe() {
    this.tell([{ isIntersecting: true }]);
  }
  disconnect() {}
}

let raw: ReturnType<typeof rawFiles>;
beforeEach(() => {
  raw = rawFiles();
  vi.stubGlobal("IntersectionObserver", Seen);
});
afterEach(() => vi.unstubAllGlobals());

const cells = () =>
  [...document.querySelectorAll(".grid > span")].map((r) => [...r.children].map((c) => c.textContent));

function draw(path: string, text: string, read: string) {
  const client = new FakeClient();
  client.bodies.set(read, bodyVm({ kind: "table", table }));
  raw.bodies.set(path, { body: text, type: "text/csv" });
  renderScreen(<FileArt project="p1" file={{ path, mime: "text/csv", size: 90 }} />, { client });
}

test("a table's small picture has the cells of its page, its numbers at the right", async () => {
  draw("refunds.csv", head + row, head + row);
  await waitFor(() => expect(cells()).toHaveLength(2));
  expect(cells()[1]).toEqual(["Northwind", "Charged twice, no credit note", "2140.18"]);
  expect([...document.querySelectorAll(".num")].map((c) => c.textContent)).toEqual(["amount", "2140.18"]);
});

test("a table that was cut off inside a cell is drawn up to its last whole line", async () => {
  draw("long.csv", `${head}${row}Fern,"Cred`, head + row);
  await waitFor(() => expect(cells()).toHaveLength(2));
});

test("what cannot be read as a table shows its first lines", async () => {
  draw("odd.csv", "no table", "something else");
  await waitFor(() => expect(document.querySelector(".lines")?.textContent).toBe("no table"));
});
