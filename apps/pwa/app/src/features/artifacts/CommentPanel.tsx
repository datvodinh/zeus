import type { ArtifactCommentVm, ArtifactVm } from "@app/client";
import { AnswerField, Button, type Look, Sheet, Toggle } from "@app/ui";
import { useState } from "react";
import type { At } from "../../components/artifacts/index.ts";
import { Popover } from "../../components/overlays/Popover.tsx";
import { useWideWindow } from "../../hooks/page/useWide.ts";
import { useClient } from "../../hooks/useClient.ts";
import { Talk } from "./Talk.tsx";
import { post } from "./useSent.ts";

function CommentField({ a, at }: { a: ArtifactVm; at: At }) {
  const c = useClient();
  const [toAgent, setToAgent] = useState(true);
  const [wrong, setWrong] = useState("");
  const send = async (text: string) => {
    setWrong("");
    try {
      await post(c, a, at, text, toAgent);
    } catch (e) {
      setWrong((e as Error).message);
      throw e;
    }
  };
  return (
    <div className="says-on" data-testid="comment-composer">
      <AnswerField placeholder="Comment" onSend={send} autoFocus testId="comment-text" />
      {wrong && (
        <p className="red" role="alert" data-testid="comment-error">
          {wrong}
        </p>
      )}
      <div className="row tells">
        <span className="grow t2">Tell the agent</span>
        <Toggle on={toAgent} label="Tell the agent" onChange={setToAgent} testId="comment-to-agent" />
      </div>
    </div>
  );
}

export function CommentPanel({
  at,
  a,
  live,
  comments,
  thread,
  look,
  onShowLive,
  onClose,
}: {
  at: At;
  a: ArtifactVm;
  live: ArtifactVm;
  comments: ArtifactCommentVm[];
  thread: string;
  look?: Look;
  onShowLive: () => void;
  onClose: () => void;
}) {
  const wide = useWideWindow();
  const newer = live.version > a.version && comments.some((x) => x.answeredIn > a.version);
  const inside = (
    <>
      {comments.length > 0 && <Talk comments={comments} thread={thread} look={look} named={!at.anchor} />}
      {newer && (
        <Button main small={wide} wide={!wide} onClick={onShowLive} testId="comment-show-live">
          Show v{live.version}
        </Button>
      )}
      <CommentField key={at.anchor} a={a} at={at} />
    </>
  );
  if (!wide)
    return (
      <Sheet title={at.label} onClose={onClose} testId="comments">
        {inside}
      </Sheet>
    );
  return (
    <Popover from={at.from} label={at.label} onClose={onClose} testId="comments">
      <b className="t-strong one" data-testid="comment-anchor">
        {at.label}
      </b>
      {inside}
    </Popover>
  );
}
