import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { resetPages } from "../../components/artifacts/load.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { bodyVm, slideVm } from "../../test/kindsKit.ts";
import { renderScreen } from "../../test/render.tsx";
import { artifactVm, chatView, threadVm } from "../../test/vm.ts";
import { ArtifactScreen } from "./ArtifactScreen.tsx";

// v2 is a deck; v1 was a doc, which the viewer still draws as one.
const deckText = "the deck's entry";
const docText = "# Q4 plan\n\nShip on Friday.";
const fetched: string[] = [];

beforeEach(() => {
  fetched.length = 0;
  resetPages();
  vi.stubGlobal(
    "fetch",
    vi.fn((url: string) => {
      fetched.push(url);
      return Promise.resolve(new Response(url.includes("version=1") ? docText : deckText));
    }),
  );
});

afterEach(() => {
  vi.unstubAllGlobals();
});

const versions = [
  {
    version: 2,
    title: "Q4 plan",
    note: "Adds the tiers",
    thread: "th1",
    threadTitle: "Plan the quarter",
    createdMs: 9_000n,
    kind: "deck",
    entry: "deck.json",
  },
  {
    version: 1,
    title: "Q4 plan",
    note: "",
    thread: "th1",
    threadTitle: "Plan the quarter",
    createdMs: 1_000n,
    kind: "doc",
    entry: "index.md",
  },
];

function show(wide: boolean) {
  const c = new FakeClient();
  c.bodies.set(deckText, bodyVm({ kind: "deck", slides: [slideVm()] }));
  c.bodies.set(
    docText,
    bodyVm({ sections: [{ anchor: "section:q4-plan", label: "Q4 plan", markdown: docText }] }),
  );
  c.chats.set(
    "p1",
    chatView({
      artifacts: [artifactVm({ name: "q4", kind: "deck", entry: "deck.json", version: 2 })],
      threads: [threadVm({ id: "th1", title: "Plan the quarter" })],
    }),
  );
  c.on("artifactVersions", () => ({ case: "artifactVersions", value: { versions } }));
  renderScreen(<ArtifactScreen project="p1" name="q4" />, { client: c, wide });
  return c;
}

const rows = async () => {
  const list = await screen.findByTestId("artifact-versions");
  return waitFor(() => {
    const r = within(list).getAllByTestId("artifact-version-row");
    expect(r).toHaveLength(2);
    return r;
  });
};

test("wide, the title opens the versions newest first, and an older one waits behind Viewing v1 of 2", async () => {
  const c = show(true);
  await screen.findByTestId("artifact-deck");
  await userEvent.click(screen.getByTestId("artifact-cap"));
  expect(screen.getByRole("dialog", { name: "Versions" })).toBeTruthy();
  expect(c.sentOf("artifactVersions")).toEqual([{ project: "p1", name: "q4" }]);
  const [v2, v1] = await rows();
  expect(v2?.textContent).toMatch(/^v2Adds the tiersLatest · .* · Plan the quarter$/);
  expect(v2?.getAttribute("aria-current")).toBe("true");
  expect(v1?.textContent).toMatch(/^v1Q4 plan.* · Plan the quarter$/);
  await userEvent.click(v1 as HTMLElement);
  expect(screen.queryByRole("dialog", { name: "Versions" })).toBeNull();
  expect(screen.getByTestId("artifact-version").textContent).toBe("v1");
  expect(screen.getByTestId("artifact-looking-back").textContent).toBe("Viewing v1 of 2Back to v2");
  expect(await screen.findByTestId("artifact-doc")).toBeTruthy();
  expect(fetched.at(-1)).toBe("/v1/artifacts/p1/q4/raw?version=1");
  await userEvent.click(screen.getByTestId("artifact-looking-back"));
  expect(screen.getByTestId("artifact-version").textContent).toBe("v2");
  expect(await screen.findByTestId("artifact-deck")).toBeTruthy();
});

test("wide, the version menu closes on Escape and on a click outside it", async () => {
  show(true);
  await screen.findByTestId("artifact-deck");
  await userEvent.click(screen.getByTestId("artifact-cap"));
  await userEvent.keyboard("{Escape}");
  expect(screen.queryByRole("dialog", { name: "Versions" })).toBeNull();
  await userEvent.click(screen.getByTestId("artifact-cap"));
  await userEvent.click(screen.getByTestId("artifact-thread"));
  expect(screen.queryByRole("dialog", { name: "Versions" })).toBeNull();
});

test("on a phone, vN in the bar opens the versions as a sheet, and picking one closes it", async () => {
  show(false);
  await screen.findByTestId("artifact-deck");
  expect(screen.getByTestId("artifact-versions-open").textContent).toBe("v2");
  await userEvent.click(screen.getByTestId("artifact-versions-open"));
  const [, v1] = await rows();
  await userEvent.click(v1 as HTMLElement);
  expect(screen.queryByTestId("artifact-versions")).toBeNull();
  expect(screen.getByTestId("artifact-looking-back").textContent).toBe("Viewing v1 of 2Back to v2");
});
