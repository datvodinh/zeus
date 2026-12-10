import { useEffect, useState } from "react";
import { useAuth } from "../../hooks/useAuth.ts";
import { useConnection, useLoad, useView } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { type Item, itemsOf, type Kept, shown } from "./items.ts";

const KEY = "gettingStarted";

/** The items, whether the list shows, and Dismiss. Dismissal is kept in this browser. */
export function useGettingStarted(): { items: Item[]; visible: boolean; dismiss: () => void } {
  const { auth } = useAuth();
  const { projects } = useProjects();
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  // The App is set on the server, and the broker restarts to take it: ask again when the socket comes back.
  const open = useConnection() === "open";
  const reach = useLoad((c) => c.call("repositoryList", {}, "repositories"), [open]);
  const [kept, setKept] = useState(() => (localStorage.getItem(KEY) ?? "") as Kept);
  const items = itemsOf({
    passkeys: auth.passkeys ?? 0,
    computers: fleet.machines.filter((m) => m.status === "approved").length,
    app: reach.data?.app ?? false,
    projects: projects.length,
  });
  const loaded = fleet.loaded && (reach.data !== undefined || reach.error !== "");
  const complete = loaded && items.every((i) => i.done);
  useEffect(() => {
    if (complete && !localStorage.getItem(KEY)) localStorage.setItem(KEY, "done");
  }, [complete]);
  return {
    items,
    visible: shown({ kept, loaded }),
    dismiss: () => {
      localStorage.setItem(KEY, "dismissed");
      setKept("dismissed");
    },
  };
}
