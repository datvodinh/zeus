import { cx, type Look } from "@app/ui";
import type { MouseEvent, ReactNode } from "react";
import { Face, type Mood } from "../glass/index.ts";

export type Bar = "phone" | "main" | "pane";

export interface TitleProps {
  title: ReactNode;
  sub?: ReactNode;
  face?: Look;
  mood?: Mood;
  extra?: ReactNode;
  capsule?: boolean;
  fills?: boolean;
  /** On the desk it stands where a list beside the page would have its title, and has no glass. */
  listed?: boolean;
  onTitle?: (e: MouseEvent<HTMLElement>) => void;
  titleOpen?: boolean;
  titleLabel?: string;
  titleTestId?: string;
}

const faceSize: Record<Bar, number> = { phone: 32, main: 26, pane: 26 };

export function PageTitle({
  at,
  shown = true,
  title,
  sub,
  face,
  mood,
  extra,
  capsule,
  fills,
  listed,
  onTitle,
  titleOpen,
  titleLabel,
  titleTestId,
}: TitleProps & { at: Bar; shown?: boolean }) {
  const phone = at === "phone";
  if (phone && !face && !onTitle && !capsule)
    return (
      <b className="t-strong one" data-testid="title">
        {title}
      </b>
    );
  const head = face && <Face look={face} mood={mood} size={faceSize[at]} />;
  const body = phone ? (
    <>
      {head}
      <span className="one" data-testid="title">
        {title}
      </span>
      {extra && <span className="t2 num">{extra}</span>}
    </>
  ) : (
    <>
      {head}
      <span className="tt">
        <span className="name">
          <b className="t-strong one" data-testid="title">
            {title}
          </b>
          {extra && <span className="t-small num t3">{extra}</span>}
        </span>
        {sub && <span className="ts one">{sub}</span>}
      </span>
    </>
  );
  const kind = phone
    ? cx("glass cap", !face && "plain", fills && "fills", onTitle && "press")
    : cx("ttl", listed ? "listed" : "glass firm", face && "faced", onTitle && "press");
  const props = { className: cx(kind, !shown && "late"), "data-testid": titleTestId };
  return onTitle ? (
    <button type="button" {...props} aria-expanded={titleOpen} aria-label={titleLabel} onClick={onTitle}>
      {body}
    </button>
  ) : (
    <span {...props}>{body}</span>
  );
}
