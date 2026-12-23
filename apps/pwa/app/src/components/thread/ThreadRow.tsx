import type { ThreadVm } from "@app/client";
import { cx, LiveScreen } from "@app/ui";
import type { ReactNode } from "react";
import { useScreen } from "../../hooks/machines/useScreen.ts";
import { useView } from "../../hooks/useClient.ts";
import { useLook } from "../../hooks/useLook.ts";
import { when } from "../../lib/format.ts";
import { navigate, usePath } from "../../lib/router.ts";
import { Face, type Mood, work } from "../glass/index.ts";
import type { MenuContent } from "../menu/menu.ts";
import { useHold } from "../menu/useHold.ts";
import { workOf } from "./doing.ts";
import { type Is, lineOf, said, stateOf } from "./state.ts";

export interface ThreadRowProps {
  t: ThreadVm;
  asked?: boolean;
  inChat?: boolean;
  line?: ReactNode;
  menu?: () => MenuContent | null;
  testId?: string;
}

const none = () => null;

export function ThreadRow({ t, asked, inChat, line, menu = none, testId = "thread-card" }: ThreadRowProps) {
  const hold = useHold(menu);
  const open = usePath() === `/t/${t.id}`;
  const is = stateOf(t, asked);
  return (
    <button
      {...hold}
      type="button"
      className={cx("thread rowpress", open && "on")}
      onClick={() => navigate(`/t/${t.id}`)}
      data-testid={testId}
      data-state={is}
    >
      <span className="w t-strong one">{t.title}</span>
      <Aside t={t} is={is} inChat={inChat} />
      <span className={cx("w t-sub one", is === "failed" ? "red" : "t2")}>{line ?? lineOf(t, is)}</span>
    </button>
  );
}

function Aside({ t, is, inChat }: { t: ThreadVm; is: Is; inChat?: boolean }) {
  if (is === "busy") return <AtWork t={t} />;
  if (is === "waits") return <Glass t={t} is={is} mood="queue" />;
  if (is === "asks" && !inChat) return <Glass t={t} is={is} mood="ask" />;
  return <span className="r t-sub num">{is === "paused" ? "Paused" : when(t.updatedMs)}</span>;
}

function AtWork({ t }: { t: ThreadVm }) {
  const screen = useView([`thread:${t.id}`], (c) => c.core.thread(t.id).screen);
  const frame = useScreen(screen?.run, !!screen?.live);
  if (!screen?.live || !frame?.url) return <Glass t={t} is="busy" mood={work[workOf(t)].mood} />;
  return (
    <span className="pic" role="img" aria-label="Using an app">
      <LiveScreen src={frame.url} />
    </span>
  );
}

function Glass({ t, is, mood }: { t: ThreadVm; is: Is; mood: Mood }) {
  return (
    <span className="r mid">
      <Face look={useLook(t.project)} mood={mood} label={said[is]} />
    </span>
  );
}
