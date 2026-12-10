import { Icon } from "@app/ui";
import { useState } from "react";
import { Seg } from "../../components/chrome/Seg.tsx";
import { ThreadsButton } from "../../components/thread/ThreadsButton.tsx";
import { AddFile } from "../../components/upload/AddFile.tsx";
import { FilesScreen } from "../../features/files/index.ts";
import { LibraryScreen } from "../../features/library/index.ts";
import { SchedulesScreen } from "../../features/schedules/index.ts";
import { ThreadsScreen } from "../../features/threads/index.ts";
import { PlaceContext } from "../../hooks/usePlace.ts";
import { navigate } from "../../lib/router.ts";

export type OverviewTab = "threads" | "files" | "schedules";

const tabs = ["Threads", "Files", "Schedules"] as const;

/** The pane's root (mac-spec, The pane): the project's Overview, Threads / Files / Schedules on the toolbar line
 * with the plus that follows the tab and the threads button at the window's edge, and the tab under it. */
export function Overview({ project, tab }: { project: string; tab: OverviewTab }) {
  const [adding, setAdding] = useState(0);
  const on = tabs.find((t) => t.toLowerCase() === tab) ?? "Threads";
  return (
    <div className="overview" data-testid="overview">
      <div className="tbar ptbar ovbar">
        <span className="tl" />
        <span className="tt">
          <Seg
            options={tabs}
            value={on}
            onChange={(v) => navigate(`/p/${project}/${v.toLowerCase()}`, true)}
            testIds={(v) => `overview-${v.toLowerCase()}`}
          />
        </span>
        <span className="tr">
          {tab === "files" && <AddFile project={project} />}
          {tab !== "files" && (
            <button
              type="button"
              className="gbtn glass"
              aria-label={tab === "threads" ? "New thread" : "New Schedule"}
              onClick={() =>
                tab === "threads" ? navigate(`/p/${project}/threads/new`) : setAdding((n) => n + 1)
              }
              data-testid={tab === "threads" ? "new-thread" : "new-schedule"}
            >
              <Icon name="plus" size="s" />
            </button>
          )}
          <ThreadsButton project={project} />
        </span>
      </div>
      <div className="ovbody">
        <PlaceContext.Provider value="embedded">
          {tab === "threads" && <ThreadsScreen project={project} />}
          {tab === "files" && (
            <>
              <FilesScreen project={project} />
              <LibraryScreen project={project} />
            </>
          )}
          {tab === "schedules" && <SchedulesScreen project={project} adding={adding} />}
        </PlaceContext.Provider>
      </div>
    </div>
  );
}
