import type { ThreadVm } from "@app/client";
import { cx, Icon, LiveScreen, useDesk } from "@app/ui";
import type { ReactNode } from "react";
import { useScreen } from "../../hooks/machines/useScreen.ts";
import { useView } from "../../hooks/useClient.ts";
import { useLook } from "../../hooks/useLook.ts";
import { when } from "../../lib/format.ts";
import { navigate, usePath } from "../../lib/router.ts";
import { Face, work } from "../glass/index.ts";
import type { MenuContent } from "../menu/menu.ts";
import { useHold } from "../menu/useHold.ts";
import { workOf } from "./doing.ts";
import { type Is, lineOf, said, stateOf } from "./state.ts";

interface ThreadRowProps {
  t: ThreadVm;
  asked?: boolean;
  marked?: boolean;
  line?: ReactNode;
  menu?: () => MenuContent | null;
  testId?: string;
}

const none = () => null;

export function ThreadRow(props: ThreadRowProps) {
  const { t, asked, marked, line, menu = none, testId = "thread-card" } = props;
  const hold = useHold(menu);
  const led = !useDesk() && marked;
  const open = usePath() === `/t/${t.id}`;
  const is = stateOf(t, asked);
  const counts = !line && is === "busy" && t.planTotal > 0;
  return (
    <button
      {...hold}
      type="button"
      className={cx("thread rowpress", led && "led tall", open && "on")}
      onClick={() => navigate(`/t/${t.id}`)}
      data-testid={testId}
      data-state={is}
    >
      {led && <span className="front">{is === "busy" ? <Glass t={t} /> : <Icon name="chat" />}</span>}
      <span className="w t-strong one">{t.title}</span>
      {is === "busy" && !led ? <AtWork t={t} /> : <Time t={t} is={is} />}
      <span className={cx("w t-sub", marked ? "two" : "one", is === "failed" ? "red" : "t2")}>
        {counts && <span className="num t3">{`${t.planNow}/${t.planTotal} `}</span>}
        {line ?? lineOf(t, is)}
      </span>
    </button>
  );
}

const Time = ({ t, is }: { t: ThreadVm; is: Is }) => (
  <span className="r t-sub num">{is === "paused" ? "Paused" : when(t.updatedMs)}</span>
);

function AtWork({ t }: { t: ThreadVm }) {
  const screen = useView([`thread:${t.id}`], (c) => c.core.thread(t.id).screen);
  const frame = useScreen(screen?.run, !!screen?.live);
  if (!screen?.live || !frame?.url)
    return (
      <span className="r mid">
        <Glass t={t} />
      </span>
    );
  return (
    <span className="pic" role="img" aria-label="Using an app">
      <LiveScreen src={frame.url} />
    </span>
  );
}

function Glass({ t }: { t: ThreadVm }) {
  return <Face look={useLook(t.project)} mood={work[workOf(t)].mood} label={said.busy} />;
}
