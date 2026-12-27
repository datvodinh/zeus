import type { Project } from "@app/protocol";
import { cx, lookOf } from "@app/ui";
import { Face } from "../../components/glass/index.ts";
import type { MenuContent } from "../../components/menu/menu.ts";
import { useHold } from "../../components/menu/useHold.ts";
import { when } from "../../lib/format.ts";
import { asks, lastAt, lastWords, moodOf } from "../../lib/project.ts";

interface ProjectRowProps {
  p: Project;
  menu: () => MenuContent | null;
  onOpen?: (from: HTMLElement) => void;
  testId: string;
}

export function ProjectRow({ p, menu, onOpen, testId }: ProjectRowProps) {
  const hold = useHold(menu);
  const waits = asks(p);
  const body = (
    <>
      <Face look={lookOf(p.id, p.avatar)} mood={p.archived ? undefined : moodOf(p)} />
      <span className="grow">
        <span className="top">
          <b className="t-name one grow">{p.name}</b>
          {waits && <span className="sr">Needs you</span>}
          <span className="t-sub t3 num">{p.muted && !p.archived ? "Muted" : when(lastAt(p))}</span>
        </span>
        <span className="say two">{lastWords(p)}</span>
      </span>
    </>
  );
  const props = {
    ...hold,
    className: cx("project", waits && "asks", p.unread > 0 && "new", onOpen && "rowpress"),
    "data-testid": testId,
  };
  if (!onOpen) return <div {...props}>{body}</div>;
  return (
    <button type="button" {...props} onClick={(e) => onOpen(e.currentTarget)}>
      {body}
    </button>
  );
}
