import type { Client } from "@app/client";
import type { Project } from "@app/protocol";
import { useDesk } from "@app/ui";
import { useState } from "react";
import { Nothing } from "../../../components/chrome/Nothing.tsx";
import { Page } from "../../../components/chrome/Page.tsx";
import { type MenuContent, openMenu, toggles } from "../../../components/menu/menu.ts";
import { useClient } from "../../../hooks/useClient.ts";
import { useProjects } from "../../../hooks/useProjects.ts";
import { lastAt } from "../../../lib/project.ts";
import { toast } from "../../../lib/toast.ts";
import { ProjectRow } from "../ProjectRow.tsx";
import { DeleteSheet } from "./DeleteSheet.tsx";

function archivedMenu(c: Client, p: Project, reload: () => void, onDelete: () => void): MenuContent {
  const unarchive = async () => {
    try {
      await c.request("projectFlags", { id: p.id, archived: false });
      reload();
      toast(`${p.name} is back`);
    } catch (e) {
      toast((e as Error).message);
    }
  };
  return {
    testId: "archived-menu",
    items: [
      { label: "Unarchive", onSelect: () => void unarchive(), testId: "hold-unarchive-project" },
      {
        label: "Delete Project…",
        danger: true,
        divider: true,
        onSelect: onDelete,
        testId: "hold-delete-project",
      },
    ],
  };
}

export function ArchivedScreen() {
  const c = useClient();
  const wide = useDesk();
  const { archived = [], reload } = useProjects();
  const [deleting, setDeleting] = useState<Project | null>(null);
  const rows = archived.toSorted((a, b) => lastAt(b) - lastAt(a));
  return (
    <Page kind="list" title="Archived" back={wide ? undefined : "/"} testId="archived">
      {rows.length === 0 && <Nothing words="No archived projects" mood="sleep" />}
      {rows.map((p) => {
        const menu = () => archivedMenu(c, p, reload, () => setDeleting(p));
        return (
          <ProjectRow
            key={p.id}
            p={p}
            menu={menu}
            onOpen={(from) => toggles(from) && openMenu({ ...menu(), from, label: p.name })}
            testId="archived-row"
          />
        );
      })}
      {deleting && <DeleteSheet p={deleting} onClose={() => setDeleting(null)} />}
    </Page>
  );
}
