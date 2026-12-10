// A thread: its bar and status line, the screen strip, checklist, conversation with collapsed tool calls, and Details.
import type { ThreadView } from "@app/client";
import { ChecklistPin, Composer, LiveScreen } from "@app/ui";
import { type ReactNode, useEffect, useRef, useState } from "react";
import { Mg } from "../../components/chrome/Mg.tsx";
import { ScrollDown } from "../../components/chrome/ScrollDown.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { ModelCapsule } from "../../components/form/ModelCapsule.tsx";
import { ModelPopup } from "../../components/form/ModelPopup.tsx";
import { Popup } from "../../components/form/Popup.tsx";
import { QuoteChip } from "../../components/git/index.ts";
import { OpenSignIn } from "../../components/thread/OpenSignIn.tsx";
import { lastTerminal, TerminalFace } from "../../components/thread/TerminalFace.tsx";
import { useMessageBox } from "../../feed/actions/MessageBox.tsx";
import { Feed } from "../../feed/Feed.tsx";
import { useDock } from "../../hooks/chat/useDock.ts";
import { useScrollDown } from "../../hooks/chat/useScrollDown.ts";
import { useClient, useLoad, useView } from "../../hooks/useClient.ts";
import { modelName } from "../../hooks/useModels.ts";
import { useScreen } from "../../hooks/useScreen.ts";
import { useStickToBottom } from "../../hooks/useStickToBottom.ts";
import { useWide } from "../../hooks/useWide.ts";
import { clock } from "../../lib/format.ts";
import { harnessName, listedHarnesses, pickHarnesses } from "../../lib/names.ts";
import { holdQuote, useQuote } from "../../lib/quotes.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { ScreenStrip, ThreadBar } from "./ThreadBar.tsx";

function Screen({ tv, onClick }: { tv: ThreadView; onClick?: () => void }) {
  const sc = tv.screen;
  const frame = useScreen(sc?.run, !!sc?.live);
  if (sc)
    return (
      <LiveScreen
        src={frame?.url}
        video={frame?.video}
        live={sc.live && !!frame}
        caption={sc.caption}
        driving={sc.driving === "you"}
        onClick={onClick}
        style={{ borderRadius: 12 }}
      />
    );
  const term = lastTerminal(tv);
  if (!term.caption) return null;
  return <TerminalFace term={term} />;
}

function span(start: number, end: number) {
  return `${clock(start)} – ${end ? clock(end) : "now"}`;
}

const inboundWord: Record<string, string> = { accept: "Accept", ask: "Ask", refuse: "Refuse" };

function Details({ tv }: { tv: ThreadView }) {
  const c = useClient();
  const settings = useLoad((c) => c.call("settingsGet", {}, "settings"), []);
  const t = tv.thread;
  if (!t) return null;
  const inherited = settings.data?.inbound || "accept";
  const last = tv.runs.at(-1);
  const current = t.model || last?.model || "";
  const moved = tv.runs
    .toReversed()
    .map((r, i, rs) => [rs[i + 1]?.machineName, r.machineName])
    .find(([a, b]) => a && b && a !== b);
  return (
    <Grp head="Details" testId="details">
      <MCell label="Running on" value={last?.machineName ?? "—"} />
      {moved && <MCell label={`Moved from ${moved[0]} to ${moved[1]}`} testId="moved" />}
      <MCell label="Agent" value={harnessName[t.harness] ?? t.harness} />
      <MCell
        label="Model"
        right={
          listedHarnesses.has(t.harness) ? (
            <ModelPopup
              harness={t.harness}
              value={current}
              withDefault={false}
              onChange={(m) =>
                void c
                  .request("threadSetModel", { thread: t.id, model: m })
                  .catch((e: Error) => toast(e.message))
              }
              testId="model"
            />
          ) : (
            <span className="v">{modelName(current)}</span>
          )
        }
      />
      <MCell
        label="Messages from Threads"
        right={
          <Popup
            label="Messages from Threads"
            value={t.inbound}
            onChange={(v) =>
              void c
                .request("threadSetInbound", { thread: t.id, inbound: v })
                .catch((e: Error) => toast(e.message))
            }
            options={[
              { value: "", label: `${inboundWord[inherited] ?? inherited} · Default` },
              ...["accept", "ask", "refuse"].map((v) => ({ value: v, label: inboundWord[v] ?? v })),
            ]}
            testId="inbound"
          />
        }
      />
      {tv.runs.map((r) => (
        <MCell key={r.id} label={r.machineName} value={span(r.startedMs, r.endedMs)} />
      ))}
    </Grp>
  );
}

export function ThreadScreen({ id, pane }: { id: string; pane?: ReactNode }) {
  const c = useClient();
  const wide = useWide();
  const tv = useView([`thread:${id}`], (c) => c.core.thread(id));
  const t = tv.thread;
  const project = t?.project ?? "";
  const [details, setDetails] = useState(false);
  const [big, setBig] = useState(false);
  const feed = useStickToBottom(tv.items.length + (tv.items.at(-1)?.tsMs ?? 0));
  const scroll = useScrollDown(feed);
  const col = useRef<HTMLDivElement>(null);
  useDock(col);
  const back = project ? `/p/${project}` : "/";
  const quote = useQuote(id);
  const send = async (text: string, replyTo = "") => {
    try {
      await c.request("threadSend", { thread: id, text, quote, ...(replyTo && { replyTo }) });
      holdQuote(id, null);
    } catch (e) {
      toast((e as Error).message);
      throw e;
    }
  };
  const box = useMessageBox(`thread:${id}`, send);
  const showInsp = wide || details;
  const act = async (action: "resolve" | "reopen", undo = true) => {
    try {
      await c.request("threadAct", { thread: id, action });
      if (undo)
        toast(
          action === "resolve" ? "Resolved" : "Reopened",
          "Undo",
          () => void act(action === "resolve" ? "reopen" : "resolve", false),
        );
    } catch (e) {
      toast((e as Error).message);
    }
  };
  const done = t?.state === "done";
  const pause = (action: "pause" | "resume") =>
    c.request("threadAct", { thread: id, action }).catch((e: Error) => toast(e.message));
  return (
    <>
      <ThreadBar
        tv={tv}
        back={back}
        menu={[
          {
            label: details ? "Conversation" : "Details",
            onClick: () => setDetails(!details),
            testId: "toggle-details",
          },
          done
            ? { label: "Reopen", onClick: () => void act("reopen"), testId: "reopen" }
            : { label: "Resolve", onClick: () => void act("resolve"), testId: "resolve" },
          ...(t?.state === "paused"
            ? [{ label: "Resume", onClick: () => void pause("resume"), testId: "resume" }]
            : t?.state === "working" && t.active
              ? [{ label: "Pause", onClick: () => void pause("pause"), testId: "pause" }]
              : []),
          ...(tv.screen?.live
            ? [{ label: "Take Over", onClick: () => navigate(`/t/${id}/takeover`), testId: "take-over" }]
            : []),
        ]}
      />
      <div className="mcols">
        <div className={`mdet mchat ${details && !wide ? "hide-mob" : ""}`} ref={col}>
          {big ? (
            <div className="sbig" data-testid="screen-big">
              <Screen tv={tv} onClick={() => tv.screen?.live && navigate(`/t/${id}/takeover`)} />
            </div>
          ) : (
            <ScreenStrip tv={tv} face={<Screen tv={tv} />} onOpen={() => setBig(true)} />
          )}
          <div className="feed" ref={feed} data-testid="thread-feed">
            {tv.plan.length > 0 && (
              <div style={{ paddingTop: 8 }}>
                <ChecklistPin steps={tv.plan} />
              </div>
            )}
            <Feed
              items={tv.items}
              stream={`thread:${id}`}
              project={project}
              thread={t}
              threads={c.core.threads(project)}
              pulls={tv.pulls}
            />
          </div>
          {t?.state === "needs_you" && t.signIn && (
            <div className="row over-composer">
              <OpenSignIn t={t} />
            </div>
          )}
          {t?.state === "review_ready" && (
            <div className="row over-composer">
              <button
                type="button"
                className="mbtn"
                onClick={() => void act("resolve")}
                data-testid="resolve-capsule"
              >
                Resolve
              </button>
            </div>
          )}
          <ScrollDown shown={scroll.away} onClick={scroll.down} />
          <Composer
            onSend={box.onSend}
            text={box.text}
            onText={box.onText}
            focusKey={box.focusKey}
            onEscape={box.onEscape}
            above={
              (quote ?? box.above) && (
                <>
                  {quote && <QuoteChip quote={quote} onDrop={() => holdQuote(id, null)} />}
                  {box.above}
                </>
              )
            }
            accessory={
              t && pickHarnesses.includes(t.harness) && t.state !== "done" ? (
                <ModelCapsule
                  harness={t.harness}
                  model={t.model}
                  agents={pickHarnesses}
                  onPick={(harness, model) =>
                    c.request("threadSetModel", {
                      thread: id,
                      model,
                      harness: harness === t.harness ? "" : harness,
                    })
                  }
                />
              ) : undefined
            }
          />
        </div>
        {pane}
        {!pane && showInsp && (
          <aside className="insp" data-testid="thread-inspector">
            <Details tv={tv} />
          </aside>
        )}
      </div>
    </>
  );
}

/** You drive the screen; the agent waits until you hand it back. */
export function TakeoverScreen({ id }: { id: string }) {
  const c = useClient();
  const tv = useView([`thread:${id}`], (c) => c.core.thread(id));
  const run = tv.screen?.run;
  const frame = useScreen(run, true);
  useEffect(() => {
    if (!run) return;
    void c.request("screenControl", { run, takeOver: true }).catch((e: Error) => toast(e.message));
  }, [c, run]);
  const handBack = async () => {
    if (run) await c.request("screenControl", { run, takeOver: false }).catch(() => {});
    navigate(`/t/${id}`);
  };
  return (
    <>
      <Tbar
        title={tv.thread?.title ?? ""}
        right={
          <>
            <Mg
              items={[
                {
                  icon: "pause",
                  label: "Pause",
                  onClick: () => void c.request("threadAct", { thread: id, action: "pause" }).then(handBack),
                },
              ]}
            />
            <button type="button" className="mbtn pri lg" onClick={handBack} data-testid="hand-back">
              Hand Back
            </button>
          </>
        }
      />
      <div className="mcols">
        <div className="mdet" style={{ padding: "0 24px 24px", display: "flex", flexDirection: "column" }}>
          <LiveScreen
            src={frame?.url}
            video={frame?.video}
            live={!!frame}
            driving
            style={{ borderRadius: 14 }}
            onInput={(e) => {
              if (!run) return;
              void c
                .request("screenInput", {
                  run,
                  action: e.action,
                  x: e.x ?? 0,
                  y: e.y ?? 0,
                  text: e.text ?? "",
                  dy: e.dy ?? 0,
                })
                .catch(() => {});
            }}
          />
        </div>
      </div>
    </>
  );
}
