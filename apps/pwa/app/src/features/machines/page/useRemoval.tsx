import type { MachineVm } from "@app/client";
import { type ReactNode, useState } from "react";
import type { MoreItem } from "../../../components/chrome/MoreMenu.tsx";
import { Confirm } from "../../../components/overlays/Confirm.tsx";
import { useClient } from "../../../hooks/useClient.ts";
import { later } from "../../../lib/later.ts";
import { navigate } from "../../../lib/router.ts";

export function useRemoval(m: MachineVm): { item: MoreItem; ask: ReactNode } {
  const c = useClient();
  const [sure, setSure] = useState(false);
  const remove = () => {
    setSure(false);
    navigate("/machines", true, true);
    later(m.id, "Removed", () =>
      c.request("machineDecide", { machine: m.id, decision: "revoke", harnesses: [] }),
    );
  };
  return {
    item: { label: "Remove…", danger: true, divider: true, onClick: () => setSure(true), testId: "remove" },
    ask: sure && (
      <Confirm
        ask={`Remove ${m.name}?`}
        act="Remove"
        onAct={remove}
        onClose={() => setSure(false)}
        testId="remove-sheet"
        actId="remove-confirm"
      />
    ),
  };
}
