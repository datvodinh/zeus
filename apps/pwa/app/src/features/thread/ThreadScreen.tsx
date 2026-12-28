import type { QuestionVm, ThreadView } from "@app/client";
import { Button, useDesk } from "@app/ui";
import { useCallback, useMemo, useState } from "react";
import { OpenSignIn } from "../../components/agents/signin/OpenSignIn.tsx";
import { Gone } from "../../components/chrome/Gone.tsx";
import { MoreMenu } from "../../components/chrome/MoreMenu.tsx";
import { Page } from "../../components/chrome/Page.tsx";
import { stateOf } from "../../components/thread/state.ts";
import { threadAct } from "../../feed/actions/threadMenu.ts";
import { Feed } from "../../feed/Feed.tsx";
import { threadNow } from "../../feed/now.ts";
import { Ask } from "../../feed/question/Ask.tsx";
import { useOpenQuestions } from "../../feed/question/AskOr.tsx";
import { useFront } from "../../feed/question/front.ts";
import { InboxDock, type InInbox } from "../../feed/question/inInbox.tsx";
import { sizeOf } from "../../feed/rows.ts";
import { useScrollDown } from "../../hooks/chat/useScrollDown.ts";
import { usePlace } from "../../hooks/page/usePlace.ts";
import { useStickToBottom } from "../../hooks/page/useStickToBottom.ts";
import { useClient, useView } from "../../hooks/useClient.ts";
import { useLook } from "../../hooks/useLook.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { backTo, navigate } from "../../lib/router.ts";
import { desktopPath } from "../../lib/window/desktop.ts";
import { FailedCard } from "./FailedCard.tsx";
import { HeroPicture } from "./HeroPicture.tsx";
import { LivePage } from "./LivePage.tsx";
import { machineOf, stepOf } from "./plan.ts";
import { ThreadDock } from "./ThreadDock.tsx";
import { OnMachine } from "./top/OnMachine.tsx";
import { PlanPanel } from "./top/PlanPanel.tsx";
import { ThreadStatus, ThreadTop } from "./top/ThreadTop.tsx";
import { useFloat } from "./useFloat.ts";
import { useThreadMenu } from "./useThreadMenu.ts";

type Over = "plan" | "live" | null;

export function ThreadScreen({ id, inbox, fixed }: { id: string; inbox?: InInbox; fixed?: boolean }) {
  const c = useClient();
  const wide = useDesk();
  const pane = usePlace() === "pane";
  const tv = useView([`thread:${id}`], (c) => c.core.thread(id));
  const t = tv.thread;
  const project = t?.project ?? "";
  const look = useLook(project);
  const name = useProjects().projects.find((p) => p.id === project)?.name;
  const front = useFront(project);
  const questions = useOpenQuestions(tv.items);
  const beside = wide && pane && !!front && front === questions[0]?.id;
  const inFeed = !inbox;
  const ask = beside ? undefined : questions[0];
  const asks = questions.length > 0;
  const [over, setOver] = useState<Over>(null);
  const close = useCallback(() => setOver(null), []);
  const menu = useThreadMenu(id, tv);
  useFloat(id, over === "live", tv);
  const feed = useStickToBottom(`${tv.items.length} ${tv.items.at(-1)?.tsMs ?? 0}`, tv.loaded);
  const scroll = useScrollDown(
    feed,
    useMemo(() => sizeOf(tv.items, true), [tv.items]),
  );
  if (tv.loaded && !t) return <Gone what="Thread" home="/" />;
  const watch = () => {
    const run = tv.screen?.run;
    const d = wide && run ? c.core.fleet().desktops.find((x) => x.run === run) : undefined;
    if (d) navigate(desktopPath(d));
    else setOver("live");
  };
  const failed = !!t && stateOf(t) === "failed";
  const list = `/p/${project}/threads`;
  const step = stepOf(tv);
  const on = machineOf(tv);
  return (
    <>
      <Page
        kind="feed"
        left={inbox?.left}
        back={
          inbox || fixed || (wide && !project)
            ? undefined
            : wide
              ? list
              : backTo(project ? `/p/${project}` : "/")
        }
        backLabel={wide ? "Threads" : "Back"}
        title={t?.title ?? ""}
        face={wide && !inbox ? undefined : look}
        extra={step && <span data-testid="plan-count">{`${step.at}/${step.of}`}</span>}
        sub={
          inbox ? [name, on && `on ${on}`].filter(Boolean).join(", ") : <ThreadStatus tv={tv} asks={asks} />
        }
        onTitle={
          inbox
            ? () => navigate(`/t/${id}`)
            : tv.plan.length > 0
              ? () => setOver(over === "plan" ? null : "plan")
              : undefined
        }
        titleOpen={!inbox && tv.plan.length > 0 ? over === "plan" : undefined}
        titleTestId="thread-capsule"
        fills={inFeed}
        below={inFeed && <ThreadTop tv={tv} asks={asks} covered={over === "plan"} onScreen={watch} />}
        right={
          inbox ? (
            <MoreMenu testId="item-more" items={inbox.menu} />
          ) : (
            t && (
              <span className={wide ? "duo" : "duo glass"}>
                <OnMachine tv={tv} />
                <MoreMenu testId="thread-more" items={menu} bare={!wide} />
              </span>
            )
          )
        }
        scrollRef={feed}
        inert={over === "live"}
        testId="thread-page"
        dock={
          inbox ? (
            <InboxDock scroll={scroll} ask={inbox.ask} />
          ) : (
            <ThreadDock id={id} tv={tv} scroll={scroll} />
          )
        }
        over={over === "plan" && <PlanPanel tv={tv} look={look} onClose={close} />}
      >
        <div className="feed end" data-testid="thread-feed">
          {t && (
            <Feed
              items={tv.items}
              stream={`thread:${id}`}
              project={project}
              look={look}
              now={threadNow(tv, t, asks, beside)}
              live={{ inTurn: t.active || asks, blocked: asks }}
              loaded={tv.loaded}
              thread={t}
              threads={c.core.threads(project)}
              pulls={tv.pulls}
              endId={inFeed ? (failed ? "failed" : ask?.id) : undefined}
              end={
                inFeed ? (
                  <InHand tv={tv} failed={failed} q={ask} />
                ) : (
                  stateOf(t) !== "done" && <HeroPicture tv={tv} onOpen={watch} />
                )
              }
              aside={<Aside id={id} tv={tv} />}
            />
          )}
        </div>
      </Page>
      {over === "live" && <LivePage tv={tv} onClose={close} />}
    </>
  );
}

function InHand({ tv, failed, q }: { tv: ThreadView; failed: boolean; q?: QuestionVm }) {
  if (failed) return <FailedCard tv={tv} />;
  if (!q) return null;
  return (
    <div className="card askcard">
      <Ask key={q.id} q={q} from="thread" />
    </div>
  );
}

function Aside({ id, tv }: { id: string; tv: ThreadView }) {
  const c = useClient();
  const t = tv.thread;
  if (t?.state === "needs_you" && t.signIn) return <OpenSignIn card={t.signIn} />;
  if (t?.state === "review_ready")
    return (
      <Button small onClick={() => void threadAct(c, id, "resolve")} testId="resolve-capsule">
        Mark as Done
      </Button>
    );
  return null;
}
