import type { ThreadVm } from "@app/client";
import { useView } from "../../hooks/useClient.ts";
import { navigate } from "../../lib/router.ts";
import { OpenSignIn } from "./OpenSignIn.tsx";
import { stateLine } from "./stateLine.ts";

// The agents in three groups, in this order: what waits for you, what is working, what is finished.
const groups: { head: string; has: (t: ThreadVm) => boolean }[] = [
  { head: "Needs you", has: (t) => t.state === "needs_you" || t.state === "paused" || t.state === "failed" },
  { head: "Working", has: (t) => t.state === "working" },
  { head: "Finished", has: (t) => t.state === "review_ready" || t.state === "done" },
];

function initialsOf(title: string): string {
  return title
    .split(/\s+/)
    .map((w) => w[0] ?? "")
    .join("")
    .slice(0, 2)
    .toUpperCase();
}

/**
 * The list beside a project's chat on a wide screen: the coordinator, then every agent it started (a thread each).
 * An agent is named by its task only: no computer or tool name appears here (contract section 7).
 */
export function AgentList({ project, thread }: { project: string; thread?: string }) {
  const threads = useView([`chat:${project}`], (c) => c.core.threads(project));
  const list = threads.toSorted((a, b) => b.updatedMs - a.updatedMs);
  return (
    <aside className="mlist agents hide-mob" data-testid="chat-agents">
      <div className="ihd">Coordinator</div>
      <button
        type="button"
        className={`mrow ${thread ? "" : "on"}`}
        onClick={() => navigate(`/p/${project}`)}
        data-testid="agent-coordinator"
      >
        <span className="aface">Co</span>
        <span className="col">
          <b>Coordinator</b>
          <small>Plans and starts the work</small>
        </span>
      </button>
      {groups.map((g) => {
        const rows = list.filter(g.has);
        if (!rows.length) return null;
        return (
          <div key={g.head} className="col" style={{ gap: 2 }} data-testid="agent-group">
            <div className="ihd">{g.head}</div>
            {rows.map((t) => (
              <div key={t.id} className="col" style={{ gap: 4 }}>
                <button
                  type="button"
                  className={`mrow ${t.id === thread ? "on" : ""}`}
                  onClick={() => navigate(`/t/${t.id}`)}
                  data-testid="chat-agent"
                >
                  <span className="aface">{initialsOf(t.title)}</span>
                  <span className="col">
                    <b>{t.title}</b>
                    <small>{stateLine(t)}</small>
                  </span>
                </button>
                {t.state === "needs_you" && t.signIn && t.id !== thread && (
                  <div className="chips" style={{ paddingLeft: 48 }}>
                    <OpenSignIn t={t} />
                  </div>
                )}
              </div>
            ))}
          </div>
        );
      })}
      {list.length === 0 && (
        <p className="t-fn l3" style={{ padding: "4px 12px" }}>
          An agent appears here when the coordinator starts one.
        </p>
      )}
    </aside>
  );
}
