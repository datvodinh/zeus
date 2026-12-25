import type { QuestionVm, ThreadView } from "@app/client";
import { Button, useDesk } from "@app/ui";
import { useCallback, useState } from "react";
import { Gone } from "../../components/chrome/Gone.tsx";
import { type MoreItem, MoreMenu } from "../../components/chrome/MoreMenu.tsx";
import { Page } from "../../components/chrome/Page.tsx";
import { stateOf } from "../../components/thread/state.ts";
import { threadAct } from "../../feed/actions/threadMenu.ts";
import { Feed } from "../../feed/Feed.tsx";
import { threadNow } from "../../feed/now.ts";
import { Ask } from "../../feed/question/Ask.tsx";
import { useOpenQuestions } from "../../feed/question/AskOr.tsx";
import { useFront } from "../../feed/question/front.ts";
import { InboxDock, type InInbox } from "../../feed/question/inInbox.tsx";
import { useScrollDown } from "../../hooks/chat/useScrollDown.ts";
import { usePlace } from "../../hooks/page/usePlace.ts";
import { useStickToBottom } from "../../hooks/page/useStickToBottom.ts";
import { useClient, useView } from "../../hooks/useClient.ts";
import { useLook } from "../../hooks/useLook.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { backTo, navigate } from "../../lib/router.ts";
import { desktopPath } from "../../lib/window/desktop.ts";
import { Details } from "./Details.tsx";
import { HeroPicture } from "./HeroPicture.tsx";
import { LivePage } from "./LivePage.tsx";
import { NewThreadSheet } from "./NewThreadSheet.tsx";
import { PlanPanel } from "./PlanPanel.tsx";
import { FailedCard } from "./phone/FailedCard.tsx";
import { ThreadTop } from "./phone/ThreadTop.tsx";
import { machineOf, stepOf, whereOf } from "./plan.ts";
import { ThreadDock } from "./ThreadDock.tsx";
import { useFloat } from "./useFloat.ts";
import { useThreadEditor } from "./useThreadEditor.ts";

type Over = "plan" | "details" | "live" | "new" | null;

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
  const inFeed = !wide && !inbox;
  const open = beside || inFeed ? [] : questions;
  const asks = questions.length > 0;
  const [over, setOver] = useState<Over>(null);
  const close = useCallback(() => setOver(null), []);
  const menu = useMenuOf(id, tv, setOver);
  useFloat(id, over === "live", tv);
  const feed = useStickToBottom(`${tv.items.length} ${tv.items.at(-1)?.tsMs ?? 0}`, tv.loaded);
  const scroll = useScrollDown(feed, tv.items.length);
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
  const sheet = over === "details" || over === "live";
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
          inbox ? (
            [name, on && `on ${on}`].filter(Boolean).join(", ")
          ) : (
            <span data-testid="thread-status">{whereOf(tv)}</span>
          )
        }
        onTitle={() =>
          inbox ? navigate(`/t/${id}`) : setOver(over === "plan" ? null : tv.plan.length ? "plan" : "details")
        }
        titleOpen={!inbox && tv.plan.length ? over === "plan" : undefined}
        titleTestId="thread-capsule"
        fills={inFeed}
        below={inFeed && <ThreadTop tv={tv} asks={asks} covered={over === "plan"} onScreen={watch} />}
        right={
          inbox ? (
            <MoreMenu testId="item-more" items={inbox.menu} />
          ) : (
            t && <MoreMenu testId="thread-more" items={menu} />
          )
        }
        scrollRef={feed}
        inert={sheet && (wide || over === "live")}
        testId="thread-page"
        dock={
          inbox ? (
            <InboxDock scroll={scroll} ask={inbox.ask} />
          ) : (
            <ThreadDock id={id} tv={tv} open={open} scroll={scroll} />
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
              endId={inFeed ? (failed ? "failed" : questions[0]?.id) : undefined}
              end={
                inFeed ? (
                  <InHand tv={tv} failed={failed} q={questions[0]} onDetails={() => setOver("details")} />
                ) : (
                  stateOf(t) !== "done" && <HeroPicture tv={tv} onOpen={watch} />
                )
              }
              aside={<Aside id={id} tv={tv} />}
            />
          )}
        </div>
      </Page>
      {over === "details" && <Details tv={tv} onClose={close} />}
      {over === "live" && <LivePage tv={tv} onClose={close} />}
      {over === "new" && <NewThreadSheet from={id} onClose={close} />}
    </>
  );
}

function InHand({
  tv,
  failed,
  q,
  onDetails,
}: {
  tv: ThreadView;
  failed: boolean;
  q?: QuestionVm;
  onDetails: () => void;
}) {
  if (failed) return <FailedCard tv={tv} onDetails={onDetails} />;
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
  if (t?.state === "needs_you" && t.signIn)
    return (
      <Button
        main
        small
        onClick={() => navigate(`/inbox/${encodeURIComponent(t.signIn)}`)}
        testId="open-sign-in"
      >
        Sign In
      </Button>
    );
  if (t?.state === "review_ready")
    return (
      <Button small onClick={() => void threadAct(c, id, "resolve")} testId="resolve-capsule">
        Resolve
      </Button>
    );
  return null;
}

function useMenuOf(id: string, tv: ThreadView, show: (over: Over) => void): MoreItem[] {
  const c = useClient();
  const editor = useThreadEditor(tv);
  const t = tv.thread;
  const act = (action: "pause" | "resume" | "resolve" | "reopen" | "stop") => () =>
    void threadAct(c, id, action);
  const runs = t?.state === "working" && t.active;
  const items: MoreItem[] = [];
  if (t?.state === "paused") items.push({ label: "Resume", onClick: act("resume"), testId: "resume" });
  else if (runs) items.push({ label: "Pause", onClick: act("pause"), testId: "pause" });
  items.push(
    { label: "New Thread", onClick: () => show("new"), testId: "new-thread" },
    { label: "Details", onClick: () => show("details"), testId: "toggle-details" },
  );
  if (editor)
    items.push({
      label: "Open VS Code",
      onClick: () => navigate(`/t/${id}/editor`),
      testId: "thread-editor",
    });
  items.push(
    t?.state === "done"
      ? { label: "Reopen", onClick: act("reopen"), divider: true, testId: "reopen" }
      : { label: "Resolve", onClick: act("resolve"), divider: true, testId: "resolve" },
  );
  if (runs) items.push({ label: "Stop", onClick: act("stop"), danger: true, testId: "stop" });
  return items;
}
