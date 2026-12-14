import { Icon } from "@app/ui";
import { useState } from "react";
import { Back } from "../components/chrome/Back.tsx";
import { Seg } from "../components/chrome/Seg.tsx";
import { Tbar } from "../components/chrome/Tbar.tsx";
import { ThreadsButton } from "../components/thread/ThreadsButton.tsx";
import { AddFile } from "../components/upload/AddFile.tsx";
import { FilesScreen } from "../features/files/index.ts";
import { LibraryScreen } from "../features/library/index.ts";
import { SchedulesScreen } from "../features/schedules/index.ts";
import { ThreadsScreen } from "../features/threads/index.ts";
import { PlaceContext } from "../hooks/usePlace.ts";
import { useWideWindow } from "../hooks/useWide.ts";
import { navigate } from "../lib/router.ts";

export type OverviewTab = "threads" | "files" | "outputs" | "schedules";

const tabs = ["Threads", "Files", "Outputs", "Schedules"] as const;

/** A project's Overview, Threads / Files / Outputs / Schedules with the plus that follows the tab (none on Outputs). Wide it is the pane's root
 * (mac-spec, The pane), the tabs on the toolbar line beside the threads button; on a phone the page the chat's
 * threads button pushes (`Features/Overview/OverviewScreen.swift`): Back, "Overview", the plus, the tabs under them. */
export function Overview({ project, tab }: { project: string; tab: OverviewTab }) {
  const wide = useWideWindow();
  const [adding, setAdding] = useState(0);
  const on = tabs.find((t) => t.toLowerCase() === tab) ?? "Threads";
  const seg = (
    <Seg
      options={tabs}
      value={on}
      onChange={(v) => navigate(`/p/${project}/${v.toLowerCase()}`, true)}
      testIds={(v) => `overview-${v.toLowerCase()}`}
    />
  );
  const plus =
    tab === "outputs" ? null : tab === "files" ? (
      <AddFile project={project} />
    ) : (
      <button
        type="button"
        className="gbtn glass"
        aria-label={tab === "threads" ? "New thread" : "New Schedule"}
        onClick={() => (tab === "threads" ? navigate(`/p/${project}/threads/new`) : setAdding((n) => n + 1))}
        data-testid={tab === "threads" ? "new-thread" : "new-schedule"}
      >
        <Icon name="plus" size={wide ? "s" : undefined} />
      </button>
    );
  return (
    <div className="overview" data-testid="overview">
      {wide ? (
        <div className="tbar ptbar ovbar">
          <span className="tl" />
          <span className="tt">{seg}</span>
          <span className="tr">
            {plus}
            <ThreadsButton project={project} />
          </span>
        </div>
      ) : (
        <>
          <Tbar title="Overview" left={<Back to={`/p/${project}`} />} right={plus} />
          <div className="pseg">{seg}</div>
        </>
      )}
      <div className="ovbody">
        <PlaceContext.Provider value="embedded">
          {tab === "threads" && <ThreadsScreen project={project} />}
          {tab === "files" && <FilesScreen project={project} />}
          {tab === "outputs" && <LibraryScreen project={project} />}
          {tab === "schedules" && <SchedulesScreen project={project} adding={adding} />}
        </PlaceContext.Provider>
      </div>
    </div>
  );
}
