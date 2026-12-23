import { useRef } from "react";
import { Ends } from "./Ends.tsx";
import { useDraft } from "./useDraft.ts";
import { useGrow } from "./useGrow.ts";

export function AnswerField({
  placeholder,
  text,
  onText,
  onSend,
  disabled,
  autoFocus,
  testId,
}: {
  placeholder: string;
  text?: string;
  onText?: (text: string) => void;
  onSend: (text: string) => Promise<void> | void;
  disabled?: boolean;
  autoFocus?: boolean;
  testId?: string;
}) {
  const d = useDraft({ text, onText, onSend });
  const field = useRef<HTMLTextAreaElement>(null);
  useGrow(field, d.draft);
  return (
    <form
      className="line fieldlet"
      onSubmit={(e) => {
        e.preventDefault();
        void d.send();
      }}
    >
      <textarea
        ref={field}
        className="in"
        aria-label={placeholder}
        placeholder={placeholder}
        value={d.draft}
        rows={1}
        disabled={disabled}
        autoFocus={autoFocus}
        onChange={(e) => d.setDraft(e.target.value)}
        onKeyDown={(e) => {
          if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing) {
            e.preventDefault();
            void d.send();
          }
        }}
        data-testid={testId}
      />
      <Ends dictation={d.dictation} full={d.full} busy={d.busy || !!disabled} small />
    </form>
  );
}
