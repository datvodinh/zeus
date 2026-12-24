import { phrase } from "@app/client";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, test, vi } from "vitest";
import { PhraseSheet } from "./PhraseSheet.tsx";
import { RestoreSheet } from "./RestoreSheet.tsx";

vi.mock("@app/client", async (orig) => ({
  ...(await orig<typeof import("@app/client")>()),
  phrase: { ok: vi.fn(), suggest: vi.fn() },
}));

const twelve = "abandon ability able about above absent absorb abstract absurd abuse access accident";

// A clipboard the test can read and fail: user-event's own is replaced so refusals can be driven.
function clipboard(start = "") {
  const state = { text: start, writes: [] as string[], denyRead: false, denyWrite: false };
  vi.spyOn(navigator, "clipboard", "get").mockReturnValue({
    writeText: (t: string) => {
      if (state.denyWrite) return Promise.reject(new Error("denied"));
      state.text = t;
      state.writes.push(t);
      return Promise.resolve();
    },
    readText: () => (state.denyRead ? Promise.reject(new Error("denied")) : Promise.resolve(state.text)),
  } as unknown as Clipboard);
  return state;
}

function showPhrase() {
  const onSaved = vi.fn();
  const user = userEvent.setup({ writeToClipboard: false });
  const clip = clipboard();
  render(<PhraseSheet words={twelve} onSaved={onSaved} />);
  return { onSaved, user, clip };
}

const offers = () =>
  within(screen.getByTestId("restore-offers"))
    .getAllByRole("button")
    .map((b) => b.textContent);

describe("PhraseSheet", () => {
  test("leaving without copying does not touch the clipboard", async () => {
    const { onSaved, user, clip } = showPhrase();
    clip.text = "something else";
    await user.click(screen.getByTestId("phrase-saved"));
    await waitFor(() => expect(onSaved).toHaveBeenCalledTimes(1));
    expect(clip.writes).toEqual([]);
  });

  test("something else copied since is left on the clipboard", async () => {
    const { onSaved, user, clip } = showPhrase();
    await user.click(screen.getByTestId("phrase-copy"));
    await screen.findByRole("button", { name: "Copied" });
    clip.text = "a link";
    await user.click(screen.getByTestId("phrase-saved"));
    await waitFor(() => expect(onSaved).toHaveBeenCalledTimes(1));
    expect(clip.text).toBe("a link");
  });

  test("a clipboard that refuses still lets you leave", async () => {
    const { onSaved, user, clip } = showPhrase();
    clip.denyWrite = true;
    clip.denyRead = true;
    await user.click(screen.getByTestId("phrase-copy"));
    await screen.findByRole("button", { name: "Copied" });
    await user.click(screen.getByTestId("phrase-saved"));
    await waitFor(() => expect(onSaved).toHaveBeenCalledTimes(1));
  });
});

function showRestore(over: { opens?: boolean; restore?: (w: string) => Promise<void> } = {}) {
  const opens = vi.fn(() => over.opens ?? true);
  const restore = vi.fn(over.restore ?? (() => Promise.resolve()));
  const onClose = vi.fn();
  const user = userEvent.setup({ writeToClipboard: false });
  const clip = clipboard();
  render(<RestoreSheet opens={opens} restore={restore} onClose={onClose} />);
  return { opens, restore, onClose, user, clip };
}
const field = () => screen.getByTestId<HTMLTextAreaElement>("restore-words");
const go = () => screen.getByTestId<HTMLButtonElement>("restore-go");

describe("RestoreSheet", () => {
  beforeEach(() => {
    vi.mocked(phrase.ok).mockReset().mockReturnValue(true);
    vi.mocked(phrase.suggest).mockReset().mockReturnValue([]);
  });

  test("the words are restored in lower case with single spaces, then the sheet closes", async () => {
    const { user, clip, opens, restore, onClose } = showRestore();
    clip.text = `  ${twelve.toUpperCase().replaceAll(" ", "\n ")}  `;
    await user.click(screen.getByRole("button", { name: "Paste" }));
    await waitFor(() => expect(go().disabled).toBe(false));
    expect(phrase.ok).toHaveBeenLastCalledWith(twelve);
    await user.click(go());
    await waitFor(() => expect(onClose).toHaveBeenCalledTimes(1));
    expect(opens).toHaveBeenCalledWith(twelve);
    expect(restore).toHaveBeenCalledWith(twelve);
    expect(field().value).toBe("");
  });

  test("words that do not open the backup say so with no call, until they are edited", async () => {
    const { user, clip, restore, onClose } = showRestore({ opens: false });
    clip.text = twelve;
    await user.click(screen.getByRole("button", { name: "Paste" }));
    await waitFor(() => expect(go().disabled).toBe(false));
    await user.click(go());
    expect(screen.getByTestId("restore-wrong").textContent).toBe("These words don’t open the backup.");
    expect(restore).not.toHaveBeenCalled();
    expect(onClose).not.toHaveBeenCalled();
    await user.type(field(), " ");
    expect(screen.queryByTestId("restore-wrong")).toBeNull();
  });

  test("a restore that fails says why and keeps the words for another try", async () => {
    const { user, clip, onClose } = showRestore({
      restore: () => Promise.reject(new Error("The machine is offline")),
    });
    clip.text = twelve;
    await user.click(screen.getByRole("button", { name: "Paste" }));
    await waitFor(() => expect(go().disabled).toBe(false));
    await user.click(go());
    await waitFor(() =>
      expect(screen.getByTestId("restore-wrong").textContent).toBe("The machine is offline"),
    );
    expect(onClose).not.toHaveBeenCalled();
    expect(field().value).toBe(twelve);
    expect(go().disabled).toBe(false);
  });

  test("while restoring the button is off and says so, so a second press sends nothing", async () => {
    const gate: { open?: () => void } = {};
    const pending = new Promise<void>((r) => {
      gate.open = r;
    });
    const { user, clip, restore, onClose } = showRestore({ restore: () => pending });
    clip.text = twelve;
    await user.click(screen.getByRole("button", { name: "Paste" }));
    await waitFor(() => expect(go().disabled).toBe(false));
    await user.click(go());
    expect(go().textContent).toBe("Restoring");
    expect(go().disabled).toBe(true);
    await user.click(go());
    expect(restore).toHaveBeenCalledTimes(1);
    gate.open?.();
    await waitFor(() => expect(onClose).toHaveBeenCalledTimes(1));
  });

  test("the word being typed is completed from the offers, without offering itself", async () => {
    vi.mocked(phrase.suggest).mockImplementation((p) => (p === "ab" ? ["ab", "abandon", "able"] : []));
    const { user } = showRestore();
    await user.type(field(), "zoo Ab");
    expect(offers()).toEqual(["abandon", "able", "Paste"]);
    expect(screen.getByTestId("restore-count").textContent).toBe("2 of 12");
    await user.click(screen.getByRole("button", { name: "able" }));
    expect(field().value).toBe("zoo able ");
    expect(offers()).toEqual(["Paste"]);
  });
});
