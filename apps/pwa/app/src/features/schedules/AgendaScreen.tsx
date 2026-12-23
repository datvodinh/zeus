import { Button } from "@app/ui";
import { useState } from "react";
import { NavButton } from "../../components/chrome/NavButton.tsx";
import { Nothing } from "../../components/chrome/Nothing.tsx";
import { Page } from "../../components/chrome/Page.tsx";
import { areOffline, useHostsOff } from "../../hooks/machines/useOff.ts";
import { useWideWindow } from "../../hooks/page/useWide.ts";
import { useNow } from "../../hooks/useNow.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { navigate } from "../../lib/router.ts";
import { useOfferFirst } from "../../lib/window/inspector.ts";
import { DayList } from "./agenda/DayList.tsx";
import { schedulePath } from "./agenda/open.ts";
import { Table } from "./agenda/Table.tsx";
import { NewScheduleSheet } from "./NewScheduleSheet.tsx";
import { byNext, useSchedules } from "./useSchedules.ts";

const today = (now: number) =>
  new Date(now).toLocaleDateString([], { weekday: "long", month: "long", day: "numeric" });

export function AgendaScreen({ on }: { on?: string }) {
  const wide = useWideWindow();
  const { projects } = useProjects();
  const { list, loaded, reload } = useSchedules(projects.map((p) => p.id));
  const now = useNow(30_000);
  const [adding, setAdding] = useState(false);
  const [first] = list.toSorted(byNext);
  useOfferFirst("/schedules", first && schedulePath(first));
  const off = useHostsOff();
  const nothing = loaded && list.length === 0;
  return (
    <Page
      kind="list"
      tab
      title="Agenda"
      sub={nothing ? undefined : today(now)}
      testId="agenda-page"
      right={
        <NavButton icon="plus" label="New Schedule" onClick={() => setAdding(true)} testId="new-schedule" />
      }
    >
      {nothing ? (
        <Nothing
          words={off.length > 0 ? areOffline(off) : "Nothing is scheduled"}
          item={off.length > 0 ? undefined : "mug"}
          mood={off.length > 0 ? "sleep" : undefined}
          testId="agenda-empty"
        >
          <Button main onClick={() => setAdding(true)} testId="new-schedule-zero">
            New Schedule
          </Button>
        </Nothing>
      ) : wide ? (
        <Table list={list} now={now} on={on} after={reload} onOpen={navigate} />
      ) : (
        loaded && <DayList list={list} now={now} after={reload} />
      )}
      {adding && (
        <NewScheduleSheet
          onClose={() => setAdding(false)}
          onSaved={(s) => {
            setAdding(false);
            reload();
            if (wide) navigate(schedulePath(s));
          }}
        />
      )}
    </Page>
  );
}
