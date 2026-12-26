import { phrase } from "@app/client";
import { Button, Sheet } from "@app/ui";
import { useState } from "react";
import { wordsOf } from "../../lib/settings/backup.ts";

const COUNT = 12;

function offersFor(text: string, typed: string[]): string[] {
  const last = /\s$/.test(text) ? "" : (typed.at(-1) ?? "").toLowerCase();
  if (!last || typed.length > COUNT) return [];
  return phrase.suggest(last).filter((w) => w !== last);
}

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
  const ready = !busy && typed.length === COUNT && phrase.ok(words);
  const edit = (v: string) => {
    setText(v);
    setWrong("");
  };
  const go = async () => {
    if (!ready) return;
    if (!opens(words)) return setWrong("These words don’t open the backup.");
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
    <Sheet
      title="Recovery Phrase"
      onClose={onClose}
      width={460}
      testId="restore-sheet"
      foot={
        <Button main wide disabled={!ready} onClick={() => void go()} testId="restore-go">
          {busy ? "Restoring" : "Restore"}
        </Button>
      }
    >
      <p className="q">The 12 words you saved when you turned on backup.</p>
      <textarea
        className="field k-words"
        aria-label="Recovery phrase"
        value={text}
        onChange={(e) => edit(e.target.value)}
        rows={3}
        autoCapitalize="none"
        autoCorrect="off"
        autoComplete="off"
        spellCheck={false}
        autoFocus
        data-testid="restore-words"
      />
      <div className="row offers" data-testid="restore-offers">
        {offersFor(text, typed).map((w) => (
          <Button key={w} small onClick={() => edit(`${[...typed.slice(0, -1), w].join(" ")} `)}>
            {w}
          </Button>
        ))}
        <span className="grow" />
        <span className="t-sub t3 num" data-testid="restore-count">
          {Math.min(typed.length, COUNT)} of {COUNT}
        </span>
        <Button small onClick={() => void navigator.clipboard.readText().then(edit, () => {})}>
          Paste
        </Button>
      </div>
      {wrong && (
        <p className="red" role="alert" data-testid="restore-wrong">
          {wrong}
        </p>
      )}
    </Sheet>
  );
}
