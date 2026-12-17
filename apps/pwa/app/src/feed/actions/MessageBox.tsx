import { Composer, Icon, type IconName } from "@app/ui";
import { type ComponentProps, type ReactNode, type RefObject, useEffect, useRef, useState } from "react";
import { useClient } from "../../hooks/useClient.ts";
import { draftOf, keepDraft } from "../../lib/drafts.ts";
import { toast } from "../../lib/toast.ts";
import { actions, firstLine, useActions } from "./actions.ts";

/** In the input box, over your words: what you reply to or edit, with an × (design system 06, swipe right). */
export function BoxCard({ icon, text, onCancel }: { icon: IconName; text: string; onCancel: () => void }) {
  return (
    <div className="boxcard" data-testid={icon === "reply" ? "reply-chip" : "editing-chip"}>
      <span className="bi" aria-label={icon === "reply" ? "Replying to" : "Editing"}>
        <Icon name={icon} size="s" />
      </span>
      <span className="bt">{text}</span>
      <button type="button" aria-label="Cancel" onClick={onCancel}>
        <Icon name="x" size="xs" />
      </button>
    </div>
  );
}

/** A chat's or thread's input box: its draft, the reply or edit card, and where Send goes. A reply sends with the
 * message's id; an edit saves the new words instead of sending. */
export function useMessageBox(stream: string, send: (text: string, replyTo: string) => Promise<void>) {
  const c = useClient();
  const a = useActions();
  const editing = a.editing?.stream === stream ? a.editing : null;
  const replying = a.replying?.stream === stream ? a.replying : null;
  const [text, setText] = useState(() => draftOf(stream));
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
  if (editing) above = <BoxCard icon="pencil" text="Editing" onCancel={stopEdit} />;
  else if (replying)
    above = <BoxCard icon="reply" text={firstLine(replying.text)} onCancel={() => actions.cancel()} />;
  return {
    text,
    onText,
    onSend,
    above,
    focusKey: a.focus,
    onEscape: editing ? stopEdit : replying ? () => actions.cancel() : undefined,
  };
}

type Rest = Omit<
  ComponentProps<typeof Composer>,
  "onSend" | "text" | "onText" | "focusKey" | "onEscape" | "above"
>;

/** The input box holding its own words, so a letter typed redraws the box and not the screen around it. */
export function MessageBox({
  stream,
  send,
  lead,
  giveBackRef,
  ...rest
}: Rest & {
  stream: string;
  send: (text: string, replyTo: string) => Promise<void>;
  /** Over the words, before the reply or edit card (a thread's quote). */
  lead?: ReactNode;
  /** Filled with the way to put words back in the box (a message that could not go). */
  giveBackRef?: RefObject<(text: string) => void>;
}) {
  const box = useMessageBox(stream, send);
  useEffect(() => {
    if (giveBackRef) giveBackRef.current = box.onText;
  });
  return (
    <Composer
      {...rest}
      onSend={box.onSend}
      text={box.text}
      onText={box.onText}
      focusKey={box.focusKey}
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
