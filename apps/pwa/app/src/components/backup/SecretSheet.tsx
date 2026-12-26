import { Button, Sheet } from "@app/ui";
import { type ReactNode, useState } from "react";

const clearCopied = async (secret: string) => {
  const now = await navigator.clipboard.readText().catch(() => "");
  if (now === secret || now === "") await navigator.clipboard.writeText("").catch(() => {});
};

export function SecretSheet({
  title,
  words,
  secret,
  children,
  onSaved,
  testIds,
}: {
  title: string;
  words: string;
  secret: string;
  children: ReactNode;
  onSaved: () => void;
  testIds: { sheet: string; copy: string; saved: string };
}) {
  const [copied, setCopied] = useState(false);
  const copy = async () => {
    await navigator.clipboard.writeText(secret).catch(() => {});
    setCopied(true);
  };
  const saved = async () => {
    if (copied) await clearCopied(secret);
    onSaved();
  };
  return (
    <Sheet
      title={title}
      onClose={onSaved}
      noClose
      width={460}
      testId={testIds.sheet}
      foot={
        <>
          <Button main wide onClick={() => void saved()} testId={testIds.saved}>
            I Saved Them
          </Button>
          <Button wide onClick={() => void copy()} testId={testIds.copy}>
            {copied ? "Copied" : "Copy"}
          </Button>
        </>
      }
    >
      <p className="q">{words}</p>
      {children}
    </Sheet>
  );
}
