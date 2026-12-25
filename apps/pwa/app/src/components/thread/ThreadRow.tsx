import type { ThreadVm } from "@app/client";
import { cx, Icon, LiveScreen } from "@app/ui";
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

interface ThreadRowProps {
  t: ThreadVm;
  asked?: boolean;
  inChat?: boolean;
  marked?: boolean;
  line?: ReactNode;
  menu?: () => MenuContent | null;
  testId?: string;
}

const none = () => null;

export function ThreadRow(props: ThreadRowProps) {
  const { t, asked, inChat, marked, line, menu = none, testId = "thread-card" } = props;
  const hold = useHold(menu);
  const open = usePath() === `/t/${t.id}`;
  const is = stateOf(t, asked);
  const counts = !line && is === "busy" && t.planTotal > 0;
  return (
    <button
      {...hold}
      type="button"
      className={cx("thread rowpress", marked && "led tall", open && "on")}
      onClick={() => navigate(`/t/${t.id}`)}
      data-testid={testId}
      data-state={is}
    >
      {marked && <Mark t={t} is={is} />}
      <span className="w t-strong one">{t.title}</span>
      {marked ? <Time t={t} is={is} /> : <Aside t={t} is={is} inChat={inChat} />}
      <span className={cx("w t-sub", marked ? "two" : "one", is === "failed" ? "red" : "t2")}>
        {counts && <span className="num t3">{`${t.planNow}/${t.planTotal} `}</span>}
        {line ?? lineOf(t, is)}
      </span>
    </button>
  );
}

function moodOf(t: ThreadVm, is: Is): Mood | undefined {
  if (is === "busy") return work[workOf(t)].mood;
  if (is === "waits") return "queue";
  return is === "asks" ? "ask" : undefined;
}

function Mark({ t, is }: { t: ThreadVm; is: Is }) {
  const mood = moodOf(t, is);
  const look = useLook(t.project);
  return (
    <span className="front">
      {mood ? <Face look={look} mood={mood} label={said[is]} /> : <Icon name="chat" size={19} />}
    </span>
  );
}

const Time = ({ t, is }: { t: ThreadVm; is: Is }) => (
  <span className="r t-sub num">{is === "paused" ? "Paused" : when(t.updatedMs)}</span>
);

function Aside({ t, is, inChat }: { t: ThreadVm; is: Is; inChat?: boolean }) {
  const mood = moodOf(t, is);
  if (is === "busy") return <AtWork t={t} />;
  if (mood && !(is === "asks" && inChat)) return <Glass t={t} is={is} mood={mood} />;
  return <Time t={t} is={is} />;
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
