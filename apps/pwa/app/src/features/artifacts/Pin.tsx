import type { CommentPinVm } from "@app/client";
import { Icon, type Look } from "@app/ui";
import type { At } from "../../components/artifacts/index.ts";
import { Face } from "../../components/glass/index.ts";
import { count } from "../../lib/format.ts";

type On = Omit<At, "from">;

export function Pin({
  pin,
  look,
  at,
  onOpen,
}: {
  pin: CommentPinVm;
  look?: Look;
  at: On;
  onOpen: (at: At) => void;
}) {
  const said = count(pin.count, "comment");
  return (
    <button
      type="button"
      className="press pin"
      aria-label={look ? `${said}, at work` : pin.done ? `${said}, answered` : said}
      onClick={(e) => onOpen({ ...at, from: e.currentTarget })}
      data-busy={!!look}
      data-testid="comment-pin"
    >
      {look ? (
        <Face look={look} size={22} mood="work" />
      ) : pin.done ? (
        <Icon name="check" size={13} />
      ) : (
        pin.count
      )}
    </button>
  );
}

export function AddPin({ at, onOpen }: { at: On; onOpen: (at: At) => void }) {
  return (
    <button
      type="button"
      className="press pin add"
      aria-label={`Comment on ${at.label}`}
      title="Comment"
      onClick={(e) => onOpen({ ...at, from: e.currentTarget })}
      data-testid="comment-add"
    >
      <Icon name="chat" size={14} />
    </button>
  );
}
