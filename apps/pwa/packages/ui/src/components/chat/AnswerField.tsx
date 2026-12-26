import { useRef } from "react";
import { Ends } from "./Ends.tsx";
import { useDraft } from "./useDraft.ts";
import { useGrow } from "./useGrow.ts";

export function AnswerField({
  placeholder,
  text,
  onText,
  onSend,
  off,
  autoFocus,
  testId,
}: {
  placeholder: string;
  text?: string;
  onText?: (text: string) => void;
  onSend: (text: string) => Promise<void> | void;
  off?: boolean;
  autoFocus?: boolean;
  testId?: string;
}) {
  const d = useDraft({ text, onText, onSend });
  const field = useRef<HTMLTextAreaElement>(null);
  useGrow(field, d.draft);
  const send = () => {
    if (!off) void d.send();
  };
  return (
    <form
      className="line fieldlet"
      onSubmit={(e) => {
        e.preventDefault();
        send();
      }}
    >
      <textarea
        ref={field}
        className="in"
        aria-label={placeholder}
        placeholder={placeholder}
        value={d.draft}
        rows={1}
        autoFocus={autoFocus}
        onChange={(e) => d.setDraft(e.target.value)}
        onKeyDown={(e) => {
          if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing) {
            e.preventDefault();
            send();
          }
        }}
        data-testid={testId}
      />
      <Ends dictation={d.dictation} full={d.full} busy={d.busy} off={off} small />
    </form>
  );
}
