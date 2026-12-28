import { cx, useDesk } from "@app/ui";
import { type HTMLAttributes, type ReactNode, type Ref, type UIEvent, useRef, useState } from "react";
import { useHere } from "../../hooks/page/useHere.ts";
import { usePlace } from "../../hooks/page/usePlace.ts";
import { useConnection } from "../../hooks/useClient.ts";
import { navigate } from "../../lib/router.ts";
import { Below } from "./Below.tsx";
import { NavButton } from "./NavButton.tsx";
import { PageTitle, type TitleProps } from "./PageTitle.tsx";
import { You } from "./You.tsx";

type Handlers = Pick<
  HTMLAttributes<HTMLElement>,
  "onDragEnter" | "onDragOver" | "onDragLeave" | "onDrop" | "onKeyDown" | "aria-label" | "inert"
>;

interface PageProps extends Partial<TitleProps>, Handlers {
  children?: ReactNode;
  kind?: "stack" | "list" | "feed" | "doc" | "free";
  tab?: boolean;
  state?: ReactNode;
  tabs?: ReactNode;
  back?: string | (() => void);
  backLabel?: string;
  close?: boolean;
  left?: ReactNode;
  right?: ReactNode;
  below?: ReactNode;
  low?: ReactNode;
  dock?: ReactNode;
  foot?: ReactNode;
  over?: ReactNode;
  calm?: boolean;
  late?: boolean;
  scrollRef?: Ref<HTMLDivElement>;
  testId?: string;
  className?: string;
}

export function Page(props: PageProps) {
  const {
    children,
    kind = "stack",
    tab,
    state,
    tabs,
    back,
    backLabel = "Back",
    close,
    left,
    right,
    below,
    low,
    dock,
    foot,
    over,
    calm,
    late,
    scrollRef,
    testId,
    className,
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
    ...rest
  } = props;
  const wide = useDesk();
  const place = usePlace();
  const here = useRef<HTMLElement>(null);
  useHere(here);
  const offline = useConnection() === "offline";
  const [y, setY] = useState<"top" | "under" | "past">("top");
  if (place === "embedded") return children;

  const at = !wide ? "phone" : place === "main" ? "main" : "pane";
  const says = state ?? (offline && at !== "pane" && (tab || at === "main") ? connecting : undefined);
  const name = title !== undefined && title !== "" && (
    <PageTitle
      at={at}
      shown={!late || y === "past"}
      title={at === "phone" ? (says ?? title) : title}
      sub={at === "phone" ? undefined : (says ?? sub)}
      {...{ face, mood, extra, capsule, fills, listed, onTitle, titleOpen, titleLabel, titleTestId }}
    />
  );
  const way = back !== undefined && (
    <NavButton
      icon={close ? "x" : "chevL"}
      label={backLabel}
      onClick={() => (typeof back === "string" ? navigate(back, false, true) : back())}
      testId="back"
    />
  );
  const scrolled = (e: UIEvent<HTMLDivElement>) => {
    const top = e.currentTarget.scrollTop;
    setY(top > 40 ? "past" : top > 4 ? "under" : "top");
  };
  const mid = tabs ?? name;
  return (
    <section
      {...rest}
      ref={here}
      className={cx("page", `at-${at}`, !!foot && "footed", className)}
      data-kind={kind}
      data-testid={testId}
    >
      {kind === "free" ? (
        children
      ) : (
        <div className={cx("scroll", kind !== "feed" && kind)} ref={scrollRef} onScroll={scrolled}>
          {children}
        </div>
      )}
      {(at === "phone" || kind !== "free") && (
        <div className={cx("edge top", calm && "calm", y !== "top" && "on")} />
      )}
      {(at === "phone" || dock || foot) && <div className={cx("edge bottom", !!foot && "foots")} />}
      {at === "phone" ? (
        <header className="nav">
          {left ?? (way || (tab ? <You /> : <span className="void" />))}
          <div className="mid">{mid}</div>
          {right ? <div className="right">{right}</div> : <span className="void" />}
        </header>
      ) : at === "main" ? (
        <header className="tbar">
          <div className="ends">
            {left}
            {way}
          </div>
          {mid}
          <div className="ends">
            <span className="grow" />
            {right}
          </div>
        </header>
      ) : (
        <header className="phead">
          {left}
          {way}
          {mid}
          <span className="grow" />
          {right}
        </header>
      )}
      {below && <Below>{below}</Below>}
      {low}
      {dock}
      {foot && <div className="foot">{foot}</div>}
      {over}
    </section>
  );
}

const connecting = <span data-testid="offline">Connecting</span>;
