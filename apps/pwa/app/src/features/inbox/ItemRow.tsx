import { cx, useDesk } from "@app/ui";
import { Face } from "../../components/glass/index.ts";
import { useHold } from "../../components/menu/useHold.ts";
import { useLook } from "../../hooks/useLook.ts";
import { age } from "../../lib/format.ts";
import { aboutOf, type Item } from "./items.ts";

export function ItemRow({
  it,
  on,
  now,
  onOpen,
  onDelete,
}: {
  it: Item;
  on: boolean;
  now: number;
  onOpen: () => void;
  onDelete: () => void;
}) {
  const wide = useDesk();
  const { ask, from, project, fact } = aboutOf(it);
  const look = useLook(project);
  const hold = useHold(() => ({
    testId: "inbox-menu",
    items: [{ label: "Delete", danger: true, onSelect: onDelete, testId: "hold-delete-inbox" }],
  }));
  const face = <Face look={project ? look : undefined} mood="ask" />;
  const at = age(it.createdMs, now);
  const props = {
    ...hold,
    type: "button" as const,
    onClick: onOpen,
    "aria-current": on || undefined,
    "data-testid": "inbox-row",
    "data-kind": it.kind,
  };
  if (wide)
    return (
      <button {...props} className={cx("irow", on && "on")}>
        {face}
        <span className="words2">
          <span className="top">
            <span className="t-sub t2 one">{from}</span>
            <span className="t-sub t3 num" data-age="">
              {at}
            </span>
          </span>
          <span className="t-strong two">{ask}</span>
          {fact && (
            <span className="fact one" data-testid="inbox-fact">
              {fact}
            </span>
          )}
        </span>
      </button>
    );
  return (
    <button {...props} className="wait-row rowpress">
      {face}
      <span className="grow">
        <span className="t-strong ask1">{ask}</span>
        <span className="t-sub t2 one block">{from}</span>
      </span>
      <span className="t-sub t3 num" data-age="">
        {at}
      </span>
    </button>
  );
}
