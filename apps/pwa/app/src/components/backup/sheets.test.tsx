import { phrase } from "@app/client";
import { render, screen, waitFor } from "@testing-library/react";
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

describe("PhraseSheet", () => {
  test("numbers the twelve words down three columns of four", () => {
    showPhrase();
    const cols = [...screen.getByTestId("phrase-words").children].map((c) => c.textContent);
    expect(cols).toEqual([
      "1abandon2ability3able4about",
      "5above6absent7absorb8abstract",
      "9absurd10abuse11access12accident",
    ]);
  });

  test("has no close button: the only way out is to say they are saved", () => {
    showPhrase();
    expect(screen.queryByRole("button", { name: "Close" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Cancel" })).toBeNull();
  });

  test("leaving without copying does not touch the clipboard", async () => {
    const { onSaved, user, clip } = showPhrase();
    clip.text = "something else";
    await user.click(screen.getByTestId("phrase-saved"));
    await waitFor(() => expect(onSaved).toHaveBeenCalledTimes(1));
    expect(clip.writes).toEqual([]);
  });

  test("Copy puts the words on the clipboard, and leaving clears them", async () => {
    const { onSaved, user, clip } = showPhrase();
    await user.click(screen.getByTestId("phrase-copy"));
    expect(await screen.findByText("✓ Copied")).toBeTruthy();
    expect(clip.text).toBe(twelve);
    await user.click(screen.getByTestId("phrase-saved"));
    await waitFor(() => expect(onSaved).toHaveBeenCalledTimes(1));
    expect(clip.text).toBe("");
  });

  test("something else copied since is left on the clipboard", async () => {
    const { onSaved, user, clip } = showPhrase();
    await user.click(screen.getByTestId("phrase-copy"));
    await screen.findByText("✓ Copied");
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
    await screen.findByText("✓ Copied");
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
const count = () => screen.getByTestId("restore-count").textContent;

describe("RestoreSheet", () => {
  beforeEach(() => {
    vi.mocked(phrase.ok).mockReset().mockReturnValue(true);
    vi.mocked(phrase.suggest).mockReset().mockReturnValue([]);
  });

  test("counts the words typed, and Restore is off until there are twelve", async () => {
    const { user } = showRestore();
    expect(count()).toBe("0/12");
    expect(go().disabled).toBe(true);
    await user.type(field(), "abandon  ability\nable");
    expect(count()).toBe("3/12");
    expect(go().disabled).toBe(true);
    expect(phrase.ok).not.toHaveBeenCalled();
  });

  test("twelve words that fail the checksum keep Restore off", async () => {
    vi.mocked(phrase.ok).mockReturnValue(false);
    const { user, clip } = showRestore();
    clip.text = twelve;
    await user.click(screen.getByRole("button", { name: "Paste" }));
    await waitFor(() => expect(count()).toBe("12/12"));
    expect(go().disabled).toBe(true);
  });

  test("more than twelve words count as twelve and cannot be restored", async () => {
    const { user, clip } = showRestore();
    clip.text = `${twelve} extra`;
    await user.click(screen.getByRole("button", { name: "Paste" }));
    await waitFor(() => expect(count()).toBe("12/12"));
    expect(go().disabled).toBe(true);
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
    expect(screen.getByTestId("restore-wrong").textContent).toBe("These words don’t open the backup");
    expect(restore).not.toHaveBeenCalled();
    expect(onClose).not.toHaveBeenCalled();
    await user.type(field(), " ");
    expect(screen.getByTestId("restore-wrong").textContent).toBe("");
  });

  test("a restore that fails says why and keeps the words for another try", async () => {
    const { user, clip, onClose } = showRestore({
      restore: () => Promise.reject(new Error("The computer is offline")),
    });
    clip.text = twelve;
    await user.click(screen.getByRole("button", { name: "Paste" }));
    await waitFor(() => expect(go().disabled).toBe(false));
    await user.click(go());
    await waitFor(() =>
      expect(screen.getByTestId("restore-wrong").textContent).toBe("The computer is offline"),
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
    expect(go().textContent).toBe("Restoring…");
    expect(go().disabled).toBe(true);
    await user.click(go());
    expect(restore).toHaveBeenCalledTimes(1);
    gate.open?.();
    await waitFor(() => expect(onClose).toHaveBeenCalledTimes(1));
  });

  test("the word being typed is completed from the offers, without offering itself", async () => {
    vi.mocked(phrase.suggest).mockImplementation((p) => (p === "Ab" ? ["ab", "abandon", "able"] : []));
    const { user } = showRestore();
    await user.type(field(), "zoo Ab");
    const offers = [...screen.getByTestId("restore-offers").children].map((b) => b.textContent);
    expect(offers).toEqual(["abandon", "able"]);
    await user.click(screen.getByRole("button", { name: "able" }));
    expect(field().value).toBe("zoo able ");
    expect(screen.getByTestId("restore-offers").children).toHaveLength(0);
  });

  test("a finished word gets no offers", async () => {
    vi.mocked(phrase.suggest).mockReturnValue(["abandon"]);
    const { user } = showRestore();
    await user.type(field(), "ab ");
    expect(screen.getByTestId("restore-offers").children).toHaveLength(0);
  });

  test("a clipboard that refuses to be read leaves the field as it was", async () => {
    const { user, clip } = showRestore();
    clip.denyRead = true;
    await user.type(field(), "abandon");
    await user.click(screen.getByRole("button", { name: "Paste" }));
    expect(field().value).toBe("abandon");
  });

  test("the close button closes without restoring", async () => {
    const { user, restore, onClose } = showRestore();
    await user.click(screen.getByTestId("sheet-close"));
    expect(onClose).toHaveBeenCalledTimes(1);
    expect(restore).not.toHaveBeenCalled();
  });
});
