import { lookOf, Segmented } from "@app/ui";
import { type CSSProperties, useState } from "react";
import { NavButton } from "../components/chrome/NavButton.tsx";
import { Page } from "../components/chrome/Page.tsx";
import { AddFile } from "../components/upload/AddFile.tsx";
import { FilesScreen } from "../features/files/index.ts";
import { SchedulesScreen } from "../features/schedules/index.ts";
import { ThreadsScreen } from "../features/threads/index.ts";
import { PlaceContext } from "../hooks/page/usePlace.ts";
import { useWay } from "../hooks/page/useWay.ts";
import { useWideWindow } from "../hooks/page/useWide.ts";
import { useProjects } from "../hooks/useProjects.ts";
import { openProjectSettings } from "../lib/projectSettings.ts";
import { navigate } from "../lib/router.ts";

export const overviewTabs = ["threads", "files", "schedules"] as const;
export type OverviewTab = (typeof overviewTabs)[number];

const names: Record<OverviewTab, string> = { threads: "Threads", files: "Files", schedules: "Schedules" };

export function Overview({ project, tab }: { project: string; tab: OverviewTab }) {
  const wide = useWideWindow();
  const { projects } = useProjects();
  const p = projects.find((x) => x.id === project);
  const [adding, setAdding] = useState(0);
  const turn = useWay(overviewTabs.indexOf(tab));
  const seg = (
    <Segmented
      options={overviewTabs}
      value={tab}
      place={wide ? "tabs" : "low"}
      label="In this project"
      names={(v) => names[v]}
      onChange={(v) => navigate(`/p/${project}/${v}`, true)}
      testIds={(v) => `overview-${v}`}
    />
  );
  const plus =
    tab === "files" ? (
      <AddFile project={project} />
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
      low={wide ? undefined : seg}
      right={plus}
    >
      <PlaceContext.Provider value="embedded">
        <div key={tab} className="tabbody" style={{ "--turn": turn } as CSSProperties}>
          {tab === "threads" && <ThreadsScreen project={project} />}
          {tab === "files" && <FilesScreen project={project} />}
          {tab === "schedules" && <SchedulesScreen project={project} adding={adding} />}
        </div>
      </PlaceContext.Provider>
    </Page>
  );
}
