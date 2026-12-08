import { phrase } from "@app/client";
import { StatusMark } from "@app/ui";
import { useState } from "react";
import { wordsOf } from "../../lib/backup.ts";
import { StepSheet } from "../form/StepSheet.tsx";

/**
 * Entering the recovery phrase to restore a project: one field, Paste, a count, and Restore, on only when the
 * words pass the checksum. Words that do not open the backup say so with no call. `restore` gets the words once.
 */
export function RestoreSheet({
  opens,
  restore,
  onClose,
}: {
  opens: (words: string) => boolean;
  restore: (words: string) => Promise<void>;
  onClose: () => void;
}) {
  const [text, setText] = useState("");
  const [wrong, setWrong] = useState("");
  const [busy, setBusy] = useState(false);
  const typed = wordsOf(text);
  const words = typed.join(" ").toLowerCase();
  const ok = typed.length === 12 && phrase.ok(words);
  // The word being typed: the list's words that start with it are offered.
  const last = /\s$/.test(text) ? "" : (typed.at(-1) ?? "");
  const offers =
    last && typed.length <= 12 ? phrase.suggest(last).filter((w) => w !== last.toLowerCase()) : [];
  const edit = (v: string) => {
    setText(v);
    setWrong("");
  };
  const take = (w: string) => edit(`${[...typed.slice(0, -1), w].join(" ")} `);
  const go = async () => {
    if (!ok || busy) return;
    if (!opens(words)) {
      setWrong("These words don’t open the backup");
      return;
    }
    setBusy(true);
    try {
      await restore(words);
      setText("");
      onClose();
    } catch (e) {
      setWrong((e as Error).message);
    } finally {
      setBusy(false);
    }
  };
  return (
    <StepSheet
      title="Recovery Phrase"
      onClose={onClose}
      testId="restore-sheet"
      foot={
        <>
          <div
            className="row l2"
            style={{ height: 22, gap: 6, justifyContent: "center" }}
            data-testid="restore-wrong"
          >
            {wrong && <StatusMark kind="err" />}
            {wrong}
          </div>
          <button
            type="button"
            className="mbtn pri lg"
            disabled={!ok || busy}
            style={!ok || busy ? { opacity: 0.4 } : undefined}
            onClick={() => void go()}
            data-testid="restore-go"
          >
            {busy ? "Restoring…" : "Restore"}
          </button>
        </>
      }
    >
      <div className="mgrp col" style={{ padding: "14px 16px 12px", gap: 10 }}>
        <textarea
          aria-label="Recovery phrase"
          value={text}
          onChange={(e) => edit(e.target.value)}
          rows={3}
          autoCapitalize="none"
          autoCorrect="off"
          autoComplete="off"
          spellCheck={false}
          // biome-ignore lint/a11y/noAutofocus: the sheet has one field and opens to type in it
          autoFocus
          style={{
            minHeight: 90,
            font: "inherit",
            fontSize: 21,
            lineHeight: "30px",
            resize: "none",
            background: "none",
            border: 0,
            outline: 0,
            color: "inherit",
          }}
          data-testid="restore-words"
        />
        <div className="row" style={{ justifyContent: "space-between" }}>
          <span
            className="l3"
            style={{ fontSize: 15, fontVariantNumeric: "tabular-nums" }}
            data-testid="restore-count"
          >
            {Math.min(typed.length, 12)}/12
          </span>
          <button
            type="button"
            className="mbtn"
            style={{ height: 40 }}
            onClick={() => void navigator.clipboard.readText().then(edit, () => {})}
          >
            Paste
          </button>
        </div>
      </div>
      <div className="row" style={{ gap: 6, height: 52, marginTop: 8 }} data-testid="restore-offers">
        {offers.map((w, i) => (
          <button
            type="button"
            key={w}
            className={i === 0 ? "mbtn" : "mbtn l2"}
            style={{ flex: "1 1 0", height: 40, fontSize: 17 }}
            onClick={() => take(w)}
          >
            {w}
          </button>
        ))}
      </div>
    </StepSheet>
  );
}
