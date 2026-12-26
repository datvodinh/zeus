import { Composer } from "@app/ui";
import { type ComponentProps, type ReactNode, type RefObject, useEffect, useRef, useState } from "react";
import { useClient } from "../../hooks/useClient.ts";
import { draftOf, keepDraft } from "../../lib/drafts.ts";
import { toast } from "../../lib/toast.ts";
import { actions, firstLine, useActions } from "./actions.ts";
import { BoxLine } from "./BoxLine.tsx";

function useMessageBox(stream: string, send: (text: string, replyTo: string) => Promise<void>) {
  const c = useClient();
  const a = useActions();
  const editing = a.editing?.stream === stream ? a.editing : null;
  const replying = a.replying?.stream === stream ? a.replying : null;
  const [text, setText] = useState(() => editing?.text ?? draftOf(stream));
  const editId = editing?.id;
  useEffect(() => {
    if (editing) setText(editing.text);
    // oxlint-disable-next-line react-hooks/exhaustive-deps -- fills the box once per message edited
  }, [editId]);
  const mine = useRef({ editing, replying });
  useEffect(() => {
    mine.current = { editing, replying };
  });
  useEffect(
    () => () => {
      if (mine.current.editing || mine.current.replying) actions.cancel();
    },
    [],
  );
  const stopEdit = () => {
    actions.cancel();
    setText(draftOf(stream));
  };
  const onText = (t: string) => {
    setText(t);
    if (!editing) keepDraft(stream, t);
    else if (!t.trim()) actions.cancel();
  };
  const onSend = async (t: string) => {
    if (editing) {
      await actions.save(c, t).catch((e: Error) => toast(e.message));
      setText(draftOf(stream));
      return;
    }
    await send(t, replying?.id ?? "");
    if (draftOf(stream).trim() === t) keepDraft(stream, "");
    if (replying) actions.cancel();
  };
  let above: ReactNode = null;
  if (editing)
    above = (
      <BoxLine onCancel={stopEdit} testId="editing-chip">
        Editing
      </BoxLine>
    );
  else if (replying)
    above = (
      <BoxLine onCancel={() => actions.cancel()} testId="reply-chip">
        {firstLine(replying.text)}
      </BoxLine>
    );
  return {
    text,
    onText,
    onSend,
    above,
    focusKey: a.focus,
    autoFocus: !!(editing ?? replying),
    onEscape: editing ? stopEdit : replying ? () => actions.cancel() : undefined,
  };
}

type Rest = Omit<
  ComponentProps<typeof Composer>,
  "onSend" | "text" | "onText" | "focusKey" | "onEscape" | "above" | "autoFocus"
>;

export function MessageBox({
  stream,
  send,
  lead,
  giveBackRef,
  ...rest
}: Rest & {
  stream: string;
  send: (text: string, replyTo: string) => Promise<void>;
  lead?: ReactNode;
  giveBackRef?: RefObject<(text: string) => void>;
}) {
  const box = useMessageBox(stream, send);
  useEffect(() => {
    if (giveBackRef) giveBackRef.current = box.onText;
  });
  return (
    <Composer
      {...rest}
      grows
      onSend={box.onSend}
      text={box.text}
      onText={box.onText}
      focusKey={box.focusKey}
      autoFocus={box.autoFocus}
      onEscape={box.onEscape}
      above={
        (lead ?? box.above) && (
          <>
            {lead}
            {box.above}
          </>
        )
      }
    />
  );
}
