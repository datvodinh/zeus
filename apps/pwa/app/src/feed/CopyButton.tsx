import { useEffect, useState } from "react";

/** Copy on a block of code or a command: the word turns to Copied for a moment. */
export function CopyButton({ text }: { text: string }) {
  const [done, setDone] = useState(false);
  useEffect(() => {
    if (!done) return;
    const t = setTimeout(() => setDone(false), 1500);
    return () => clearTimeout(t);
  }, [done]);
  return (
    <button
      type="button"
      className="copy"
      onClick={() => void navigator.clipboard.writeText(text).then(() => setDone(true))}
      data-testid="copy"
    >
      {done ? "Copied" : "Copy"}
    </button>
  );
}
