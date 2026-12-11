// The Archived list: the archived projects, newest first, with the rows of Projects; Unarchive and Delete Project.
import type { Client } from "@app/client";
import type { Project } from "@app/protocol";
import { useState } from "react";
import { Back } from "../../../components/chrome/Back.tsx";
import { Tbar } from "../../../components/chrome/Tbar.tsx";
import type { MenuContent } from "../../../components/menu/menu.ts";
import { useHold } from "../../../components/menu/useHold.ts";
import { MochiAvatar } from "../../../components/mochi/Avatar.tsx";
import { useClient } from "../../../hooks/useClient.ts";
import { useProjects } from "../../../hooks/useProjects.ts";
import { toast } from "../../../lib/toast.ts";
import { DeleteSheet } from "./DeleteSheet.tsx";

const latest = (p: Project) => {
  const at = Number(p.lastMessage?.atMs ?? 0);
  return at > 0 ? at : Number(p.createdMs);
};

/** A row's date: the time today, the weekday this week, else the day and month. */
function when(ms: number): string {
  if (!ms) return "";
  const d = new Date(ms);
  const now = new Date();
  if (d.toDateString() === now.toDateString())
    return d.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", hour12: false });
  if (now.getTime() - ms < 6 * 86_400_000) return d.toLocaleDateString([], { weekday: "short" });
  return d.toLocaleDateString([], { day: "numeric", month: "short" });
}

/** The last message as the row says it: yours with "You:", the coordinator's with "Coordinator:". */
function preview(p: Project): string {
  const m = p.lastMessage;
  if (!m) return p.repository;
  const who =
    m.from === "user"
      ? "You: "
      : m.from === "thread" && m.threadTitle
        ? `${m.threadTitle}: `
        : "Coordinator: ";
  return who + m.text;
}

/** An archived project's menu: Unarchive, then Delete Project (red). */
export function archivedMenu(c: Client, p: Project, reload: () => void, onDelete: () => void): MenuContent {
  return {
    testId: "archived-menu",
    items: [
      {
        label: "Unarchive",
        icon: "archive",
        onSelect: () =>
          void c.request("projectFlags", { id: p.id, archived: false }).then(
            () => {
              reload();
              toast("Unarchived");
            },
            (e: Error) => toast(e.message),
          ),
        testId: "hold-unarchive-project",
      },
      {
        label: "Delete Project…",
        icon: "trash",
        danger: true,
        onSelect: onDelete,
        testId: "hold-delete-project",
      },
    ],
  };
}

function Row({ p, onDelete }: { p: Project; onDelete: () => void }) {
  const c = useClient();
  const { reload } = useProjects();
  const hold = useHold(() => archivedMenu(c, p, reload, onDelete));
  return (
    <div {...hold} className="prow" data-testid="archived-row">
      <span className="pav">
        <MochiAvatar id={p.id} avatar={p.avatar} size={47} />
      </span>
      <span className="pbody">
        <span className="ptop">
          <b className="pname">{p.name}</b>
          <span className="ptime">{when(latest(p))}</span>
        </span>
        <span className="pbot">
          <span className="pv">{preview(p)}</span>
        </span>
      </span>
    </div>
  );
}

export function ArchivedScreen() {
  const { archived = [] } = useProjects();
  const [deleting, setDeleting] = useState<Project | null>(null);
  const rows = archived.toSorted((a, b) => latest(b) - latest(a));
  return (
    <>
      <Tbar title="Archived" left={<Back to="/" label="Projects" />} />
      <div className="col vs sprojects" style={{ padding: "0 8px 120px" }} data-testid="archived">
        {rows.length === 0 && <p className="t-fn l2 center-page">No archived projects</p>}
        {rows.map((p) => (
          <Row key={p.id} p={p} onDelete={() => setDeleting(p)} />
        ))}
      </div>
      {deleting && <DeleteSheet p={deleting} onClose={() => setDeleting(null)} />}
    </>
  );
}
