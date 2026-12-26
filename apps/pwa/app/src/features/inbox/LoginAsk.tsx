import type { LoginVm } from "@app/client";
import { Button, Corner } from "@app/ui";
import type { ReactNode } from "react";
import { useCopy } from "../../components/form/CopyButton.tsx";
import { AskFrom } from "../../feed/question/AskFrom.tsx";
import { loginName } from "../../lib/names.ts";
import { loginWords } from "./words.ts";

export function LoginAsk({
  l,
  who,
  at,
  onClose,
}: {
  l: LoginVm;
  who?: ReactNode;
  at?: ReactNode;
  onClose: () => void;
}) {
  const { done, copy } = useCopy(l.code);
  return (
    <div className="ask" data-testid="sign-in-page">
      <div className="words">
        <AskFrom who={who} at={at} />
        <div className="q">
          {l.code ? `Sign in to ${loginName(l.harness)} with this code` : loginWords(l)}
        </div>
      </div>
      {l.code && (
        <div className="code-big" data-testid="sign-in-code">
          {l.code}
        </div>
      )}
      <div className={l.code ? "pair" : "pair one"}>
        {l.code && (
          <Button onClick={copy} testId="copy-code">
            {done ? "Copied" : "Copy Code"}
          </Button>
        )}
        <Button main onClick={() => window.open(l.url, "_blank", "noopener")} testId="open-login">
          Open Page
        </Button>
      </div>
      <Corner does="close" onClick={onClose} testId="sign-in-close" />
    </div>
  );
}
