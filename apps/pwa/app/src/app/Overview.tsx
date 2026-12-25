import { lookOf, Segmented, useDesk } from "@app/ui";
import { useState } from "react";
import { NavButton } from "../components/chrome/NavButton.tsx";
import { Page } from "../components/chrome/Page.tsx";
import { Turning } from "../components/chrome/Turning.tsx";
import { useFilesAhead } from "../components/files/useFiles.ts";
import { FilesButtons, FolderList } from "../features/files/index.ts";
import { SchedulesScreen, useSchedulesAhead } from "../features/schedules/index.ts";
import { ThreadsScreen } from "../features/threads/index.ts";
import { useScrollPlaces } from "../hooks/page/useScrollPlaces.ts";
import { useProjects } from "../hooks/useProjects.ts";
import { openProjectSettings } from "../lib/projectSettings.ts";
import { navigate } from "../lib/router.ts";

export const overviewTabs = ["threads", "files", "schedules"] as const;
type OverviewTab = (typeof overviewTabs)[number];

const names: Record<OverviewTab, string> = { threads: "Threads", files: "Files", schedules: "Schedules" };

export function Overview({ project, tab }: { project: string; tab: OverviewTab }) {
  const wide = useDesk();
  const { projects } = useProjects();
  const p = projects.find((x) => x.id === project);
  const [adding, setAdding] = useState(0);
  const scroll = useScrollPlaces(tab);
  useFilesAhead(project);
  useSchedulesAhead(project);
  const seg = (
    <Segmented
      options={overviewTabs}
      value={tab}
      place={wide ? "tabs" : "top"}
      label="In this project"
      names={(v) => names[v]}
      onChange={(v) => navigate(`/p/${project}/${v}`, true)}
      testIds={(v) => `overview-${v}`}
    />
  );
  const plus =
    tab === "files" ? (
      <FilesButtons project={project} />
    ) : tab === "threads" ? (
      <NavButton
        icon="plus"
        label="New thread"
        onClick={() => navigate(`/p/${project}/threads/new`)}
        testId="new-thread"
      />
    ) : (
      <NavButton
        icon="plus"
        label="New Schedule"
        onClick={() => setAdding((n) => n + 1)}
        testId="new-schedule"
      />
    );
  return (
    <Page
      kind="list"
      testId="overview"
      back={wide ? undefined : `/p/${project}`}
      title={p?.name ?? ""}
      face={p && lookOf(p.id, p.avatar)}
      onTitle={() => openProjectSettings(project)}
      titleLabel={p && `${p.name}, settings`}
      tabs={wide ? seg : undefined}
      below={wide ? undefined : seg}
      right={plus}
      scrollRef={scroll}
    >
      <Turning at={overviewTabs.indexOf(tab)}>
        {tab === "threads" && <ThreadsScreen project={project} />}
        {tab === "files" && <FolderList project={project} />}
        {tab === "schedules" && <SchedulesScreen project={project} adding={adding} />}
      </Turning>
    </Page>
  );
}
