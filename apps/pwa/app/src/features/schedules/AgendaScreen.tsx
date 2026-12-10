import type { Schedule, ScheduleRun } from "@app/protocol";
import { Icon } from "@app/ui";
import { type ButtonHTMLAttributes, useState } from "react";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { scheduleMenu } from "../../components/menu/rows.ts";
import { useHold } from "../../components/menu/useHold.ts";
import { Mochi } from "../../components/mochi/Mochi.tsx";
import { Mark } from "../../components/thread/Mark.tsx";
import { useClient, useLoad, useView } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { NewScheduleSheet } from "./NewScheduleSheet.tsx";

type Kind = "failed" | "waiting" | "running" | "upcoming" | "succeeded";
interface Entry {
  id: string;
  ms: number;
  s: Schedule;
  run?: ScheduleRun;
  kind: Kind;
}

const hm = (ms: number) =>
  ms ? new Date(ms).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", hour12: false }) : "";
const day = (ms: number, add = 0) =>
  new Date(ms).toDateString() === new Date(Date.now() + add * 86_400_000).toDateString();

function entries(list: Schedule[]): Entry[] {
  const now = Date.now();
  const out: Entry[] = [];
  for (const s of list) {
    if (s.state === "pending_approval") out.push({ id: `w-${s.id}`, ms: 0, s, kind: "waiting" });
    const last = s.recent[0];
    if (last && ["failed", "timed_out"].includes(last.state) && now - Number(last.forMs) < 86_400_000)
      out.push({ id: `f-${last.id}`, ms: Number(last.forMs), s, run: last, kind: "failed" });
    for (const r of s.recent) {
      if (r.state === "running" || r.state === "queued")
        out.push({ id: `r-${r.id}`, ms: Number(r.startedMs || r.forMs), s, run: r, kind: "running" });
      if (r.state === "succeeded" && day(Number(r.forMs)))
        out.push({ id: `s-${r.id}`, ms: Number(r.forMs), s, run: r, kind: "succeeded" });
    }
    for (const t of s.upcomingMs) out.push({ id: `u-${s.id}-${t}`, ms: Number(t), s, kind: "upcoming" });
  }
  return out.toSorted((a, b) => a.ms - b.ms);
}

/** An agent run opens its thread; anything else, or a failure, its schedule. */
function open(x: Entry) {
  if (x.run?.thread && x.s.kind === "agent" && x.kind !== "failed") navigate(`/t/${x.run.thread}`);
  else navigate(`/p/${x.s.project}/schedules/${x.s.id}`);
}

/**
 * Schedules in the sidebar (the Mac's and iPhone's agenda): what failed or waits for you on top in the accent, the
 * runs that succeeded today folded, then Now, Later today and Tomorrow, each row with its time in mono.
 */
export function AgendaScreen() {
  const c = useClient();
  const { projects } = useProjects();
  const streams = projects.map((p) => `schedules:${p.id}`);
  const rev = useView(streams, (c) =>
    c.core
      .cursors()
      .filter((x) => streams.includes(x.stream))
      .map((x) => x.sinceSeq)
      .join(","),
  );
  const list = useLoad((c) => c.call("scheduleList", { project: "" }, "schedules"), [rev]);
  const [showDone, setShowDone] = useState(false);
  const [add, setAdd] = useState(false);
  const name = (s: Schedule) => projects.find((p) => p.id === s.project)?.name ?? "";
  const all = list.data?.schedules ?? [];
  const e = entries(all);
  const pinned = e.filter((x) => x.kind === "failed" || x.kind === "waiting");
  const running = e.filter((x) => x.kind === "running");
  const done = e.filter((x) => x.kind === "succeeded").toReversed();
  const today = e.filter((x) => x.kind === "upcoming" && day(x.ms));
  const tomorrow = e.filter((x) => x.kind === "upcoming" && day(x.ms, 1));
  const again = async (s: Schedule) => {
    try {
      await c.request("scheduleAct", { id: s.id, action: "run_now" });
      toast(`Running ${s.name}`);
      list.reload();
    } catch (err) {
      toast((err as Error).message);
    }
  };
  const row = (x: Entry) => {
    const sub =
      x.kind === "running"
        ? `Running${x.run?.machineName ? ` · ${x.run.machineName}` : ""}`
        : x.kind === "succeeded"
          ? "Succeeded"
          : [name(x.s), x.s.label].filter(Boolean).join(" · ");
    return (
      <HeldRow
        key={x.id}
        s={x.s}
        after={list.reload}
        className="arow"
        onClick={() => open(x)}
        data-testid="agenda-row"
      >
        <span className={x.kind === "succeeded" ? "atime l2" : "atime"}>{hm(x.ms)}</span>
        <span className="abody">
          <b>{x.s.name}</b>
          <span className="awords">
            <Mark kind={x.kind === "running" ? "running" : x.kind === "succeeded" ? "done" : "none"} />
            {sub}
          </span>
        </span>
      </HeldRow>
    );
  };
  const group = (head: string, rows: Entry[]) =>
    rows.length > 0 && (
      <div className="agroup">
        <div className="mh">{head}</div>
        <div className="mgrp">{rows.map(row)}</div>
      </div>
    );
  return (
    <>
      <Tbar
        title="Schedules"
        right={
          <button
            type="button"
            className="gbtn glass"
            aria-label="New Schedule"
            title="New Schedule"
            onClick={() => setAdd(true)}
            data-testid="new-schedule"
          >
            <Icon name="plus" size="s" />
          </button>
        }
      />
      <div className="page-col agenda" data-testid="agenda">
        {list.data && all.length === 0 && (
          <div className="empty-scene" data-testid="agenda-empty">
            <Mochi state="idle" size={160} />
            <b>No schedules yet</b>
            <button
              type="button"
              className="mbtn pri"
              onClick={() => setAdd(true)}
              data-testid="new-schedule-zero"
            >
              New Schedule
            </button>
          </div>
        )}
        {pinned.length > 0 && (
          <div className="apinned" data-testid="agenda-pinned">
            {pinned.map((x) => (
              <div
                key={x.id}
                className="apin"
                data-testid={x.kind === "failed" ? "agenda-failed" : "agenda-waiting"}
              >
                <button type="button" className="arow" onClick={() => open(x)}>
                  <span className="atime">{x.kind === "failed" ? hm(x.ms) : "—"}</span>
                  <span className="abody">
                    <b>{x.s.name}</b>
                    <span className="awords">
                      {x.kind === "failed" && <Mark kind="failed" />}
                      {x.kind === "failed"
                        ? `Failed · ${x.run?.state === "timed_out" ? "timed out" : x.run?.exitCode ? `exit ${x.run.exitCode}` : "failed"}`
                        : `Asks a question · ${name(x.s)}`}
                    </span>
                  </span>
                  <Icon name="chevR" size="s" />
                </button>
                {x.kind === "failed" && (
                  <button
                    type="button"
                    className="mbtn"
                    onClick={() => void again(x.s)}
                    data-testid="run-again"
                  >
                    Run Again
                  </button>
                )}
              </div>
            ))}
          </div>
        )}
        {done.length > 0 && (
          <>
            <button
              type="button"
              className="aearlier"
              onClick={() => setShowDone(!showDone)}
              data-testid="earlier-runs"
            >
              <Mark kind="done" />
              <span>
                {done.length} earlier run{done.length === 1 ? "" : "s"} succeeded
              </span>
              <Icon name={showDone ? "chevU" : "chevD"} size="xs" />
            </button>
            {showDone && <div className="mgrp">{done.map(row)}</div>}
          </>
        )}
        {group("Now", running)}
        {group("Later today", today)}
        {group("Tomorrow", tomorrow)}
        {list.data &&
          all.length > 0 &&
          !running.length &&
          !today.length &&
          !tomorrow.length &&
          !pinned.length && <p className="aquiet">Nothing runs today or tomorrow</p>}
      </div>
      {add && projects[0] && (
        <NewScheduleSheet
          project={projects[0].id}
          onClose={() => setAdd(false)}
          onSaved={() => {
            setAdd(false);
            list.reload();
          }}
        />
      )}
    </>
  );
}

/** An agenda row with its menu, by right-click or hold: Run Now, then Pause or Resume. */
function HeldRow({
  s,
  after,
  ...rest
}: { s: Schedule; after: () => void } & ButtonHTMLAttributes<HTMLButtonElement>) {
  const c = useClient();
  const hold = useHold(() => scheduleMenu(c, s, after));
  return <button type="button" {...rest} {...hold} />;
}
