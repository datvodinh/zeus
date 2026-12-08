import { useState } from "react";
import { StepSheet } from "../form/StepSheet.tsx";

/** The recovery phrase, shown once: twelve numbered words, Copy, and one way out. The words are kept nowhere. */
export function PhraseSheet({ words, onSaved }: { words: string; onSaved: () => void }) {
  const [copied, setCopied] = useState(false);
  const list = words.split(" ");
  const cols = [0, 1, 2].map((c) => list.slice(c * 4, c * 4 + 4));
  const copy = async () => {
    await navigator.clipboard.writeText(words).catch(() => {});
    setCopied(true);
  };
  // The clipboard is cleared on the way out, unless something else was copied since.
  const saved = async () => {
    if (copied) {
      const now = await navigator.clipboard.readText().catch(() => "");
      if (now === words || now === "") await navigator.clipboard.writeText("").catch(() => {});
    }
    onSaved();
  };
  return (
    <StepSheet
      title="Recovery Phrase"
      onClose={() => {}}
      noClose
      testId="phrase-sheet"
      foot={
        <button type="button" className="mbtn pri lg" onClick={() => void saved()} data-testid="phrase-saved">
          I Saved Them
        </button>
      }
    >
      <div className="col" style={{ gap: 6, alignItems: "center", paddingTop: 6 }}>
        <b style={{ fontSize: 19 }}>Keep these 12 words</b>
        <span className="l2" style={{ fontSize: 17 }}>
          They are shown only once
        </span>
      </div>
      <div
        className="mgrp row"
        style={{ gap: 8, padding: "10px 16px", marginTop: 18, alignItems: "flex-start" }}
        data-testid="phrase-words"
      >
        {cols.map((col, c) => (
          <div key={col[0]} style={{ flex: "1 1 0", minWidth: 0 }}>
            {col.map((w, r) => (
              <div key={w + String(r)} className="row" style={{ height: 46, gap: 12 }}>
                <span className="l3" style={{ width: 22, textAlign: "right", fontSize: 15 }}>
                  {c * 4 + r + 1}
                </span>
                <b style={{ fontSize: 21 }}>{w}</b>
              </div>
            ))}
          </div>
        ))}
      </div>
      <div className="row" style={{ justifyContent: "center", marginTop: 16 }}>
        <button
          type="button"
          className="mbtn"
          style={{ minWidth: 104, height: 40 }}
          onClick={() => void copy()}
          data-testid="phrase-copy"
        >
          {copied ? "✓ Copied" : "Copy"}
        </button>
      </div>
    </StepSheet>
  );
}
