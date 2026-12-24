import { useEffect } from "react";
import { areOffline, useHostsOff } from "../../hooks/machines/useOff.ts";
import { usePath } from "../../lib/router.ts";
import { forgetPane } from "../../lib/window/inspector.ts";
import { Nothing } from "./Nothing.tsx";
import { Page } from "./Page.tsx";

const onMachines = new Set(["Thread", "Schedule", "Run", "File"]);

export function Gone({ what, home }: { what: string; home: string }) {
  const path = usePath();
  const off = useHostsOff();
  const away = onMachines.has(what) && off.length > 0;
  useEffect(() => {
    if (!away) forgetPane(path);
  }, [path, away]);
  const thing = `This ${what.toLowerCase()}`;
  return (
    <Page title={what} back={home} testId="gone">
      <Nothing
        words={away ? `${thing} can’t be read while ${areOffline(off)}` : `${thing} is gone`}
        mood={away ? "sleep" : "error"}
        size={128}
      />
    </Page>
  );
}
