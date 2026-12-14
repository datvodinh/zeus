import type { Words } from "./words.ts";

/** A destructive action that asks once, in place, as Delete Schedule does: the words, then the action and Cancel. */
export function Confirm({
  words,
  action,
  onConfirm,
  onCancel,
  testId,
}: {
  words: Words;
  action: string;
  onConfirm: () => void;
  onCancel: () => void;
  testId: string;
}) {
  return (
    <div className="col" style={{ gap: 8 }} data-testid={testId}>
      <b>{words.title}</b>
      <p className="l2" style={{ margin: 0 }}>
        {words.message}
      </p>
      <div className="row" style={{ gap: 8 }}>
        <button type="button" className="mbtn dest" onClick={onConfirm} data-testid={`${testId}-yes`}>
          {action}
        </button>
        <button type="button" className="mbtn" onClick={onCancel}>
          Cancel
        </button>
      </div>
    </div>
  );
}
