import { StatusMark } from "@app/ui";

/** The reserved line over the pinned buttons: waiting (or the words given), or what went wrong. */
export function PairStatus({ waiting, error, text }: { waiting?: boolean; error?: string; text?: string }) {
  return (
    <div className="pairstatus" role="status" data-testid={error ? "pair-error" : "pair-waiting"}>
      {error ? (
        <>
          <StatusMark kind="err" />
          <span>{error}</span>
        </>
      ) : (
        waiting && (
          <>
            <span className="pulse" />
            <span>{text ?? "Waiting for your computer"}</span>
          </>
        )
      )}
    </div>
  );
}
