import { RequestError } from "@app/client";
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, test, vi } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { EditorFrame } from "./EditorFrame.tsx";

const session = () => ({
  case: "editorSession" as const,
  value: { url: "https://ed-1.editor.test/?tkn=abc" },
});

test("says the editor is starting, then frames the session's address from its own origin", async () => {
  const client = renderScreen(<EditorFrame machine="m1" project="p1" />, {
    client: new FakeClient().on("editorOpen", session),
  });
  expect(screen.getByTestId("editor-starting").textContent).toBe("Starting the editor…");
  const frame = await screen.findByTestId("editor-frame");
  expect(frame.getAttribute("src")).toBe("https://ed-1.editor.test/?tkn=abc");
  expect(frame.getAttribute("title")).toBe("Editor");
  expect(client.sentOf("editorOpen")).toEqual([{ machine: "m1", project: "p1", thread: "", threads: [] }]);
});

test("the frame cannot navigate the app's page and sends its address to no other site", async () => {
  renderScreen(<EditorFrame machine="m1" thread="t1" />, {
    client: new FakeClient().on("editorOpen", session),
  });
  const frame = await screen.findByTestId("editor-frame");
  const sandbox = (frame.getAttribute("sandbox") ?? "").split(" ");
  expect(sandbox).toContain("allow-scripts");
  expect(sandbox.some((f) => f.startsWith("allow-top-navigation"))).toBe(false);
  expect(frame.getAttribute("referrerpolicy")).toBe("no-referrer");
});

test("a thread's editor asks for that thread", async () => {
  const client = renderScreen(<EditorFrame machine="m1" thread="t1" />, {
    client: new FakeClient().on("editorOpen", session),
  });
  await screen.findByTestId("editor-frame");
  expect(client.sentOf("editorOpen")).toEqual([{ machine: "m1", project: "", thread: "t1", threads: [] }]);
});

test("a refusal is shown with Try Again, which asks once more", async () => {
  const client = new FakeClient().fail("editorOpen", "unavailable", "Studio is offline");
  renderScreen(<EditorFrame machine="m1" />, { client });
  expect((await screen.findByTestId("editor-error")).textContent).toContain("Studio is offline");
  expect(screen.queryByTestId("editor-frame")).toBeNull();
  client.on("editorOpen", session);
  await userEvent.click(screen.getByRole("button", { name: "Try Again" }));
  await waitFor(() => expect(client.sentOf("editorOpen")).toHaveLength(2));
  expect(await screen.findByTestId("editor-frame")).toBeTruthy();
});

const passkeyFirst = () => {
  let n = 0;
  return new FakeClient().on("editorOpen", () => {
    if (n++ === 0)
      throw new RequestError("forbidden", "Confirm with your passkey to open an editor on Studio", "passkey");
    return session();
  });
};

describe("the passkey", () => {
  const begin = vi.fn();
  const get = vi.fn();
  beforeEach(() => {
    begin.mockReset().mockResolvedValue({ none: true });
    get.mockReset();
    vi.stubGlobal(
      "fetch",
      vi.fn((path: string) =>
        Promise.resolve({
          ok: true,
          json: () => (path === "/v1/auth/stepup/begin" ? begin() : Promise.resolve({})),
          text: () => Promise.resolve(""),
        }),
      ),
    );
    Object.defineProperty(navigator, "credentials", { value: { get }, configurable: true });
  });

  test("an editor the broker opens only after step-up asks for the passkey, then frames it", async () => {
    const client = passkeyFirst();
    renderScreen(<EditorFrame machine="m1" />, { client });
    expect(await screen.findByTestId("editor-frame")).toBeTruthy();
    expect(client.sentOf("editorOpen")).toHaveLength(2);
    expect(vi.mocked(fetch).mock.calls.map((c) => c[0])).toContain("/v1/auth/stepup/begin");
  });

  test("a cancelled passkey shows the broker's words with Try Again, and opens nothing", async () => {
    begin.mockResolvedValue({ publicKey: { challenge: "AQID" } });
    get.mockRejectedValue(
      new DOMException("The operation either timed out or was not allowed.", "NotAllowedError"),
    );
    const client = passkeyFirst();
    renderScreen(<EditorFrame machine="m1" />, { client });
    expect((await screen.findByTestId("editor-error")).textContent).toContain(
      "Confirm with your passkey to open an editor on Studio",
    );
    expect(client.sentOf("editorOpen")).toHaveLength(1);
    expect(screen.queryByTestId("editor-frame")).toBeNull();
  });
});
