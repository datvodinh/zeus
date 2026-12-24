import { Button, Icon } from "@app/ui";
import { useEffect, useState } from "react";

export function useCopy(text: string) {
  const [done, setDone] = useState(false);
  useEffect(() => {
    if (!done) return;
    const t = setTimeout(() => setDone(false), 1500);
    return () => clearTimeout(t);
  }, [done]);
  return { done, copy: () => void navigator.clipboard.writeText(text).then(() => setDone(true)) };
}

export function CopyButton({ text }: { text: string }) {
  const { done, copy } = useCopy(text);
  return (
    <Button small onClick={copy} testId="copy">
      {done ? "Copied" : "Copy"}
    </Button>
  );
}

export function CopyIcon({ text }: { text: string }) {
  const { done, copy } = useCopy(text);
  return (
    <button
      type="button"
      className="copy-icon press"
      aria-label={done ? "Copied" : "Copy"}
      title={done ? "Copied" : "Copy"}
      onClick={copy}
      data-testid="copy"
    >
      <Icon name={done ? "check" : "copy"} size={15} />
    </button>
  );
}
