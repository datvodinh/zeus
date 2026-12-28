import type { MachineVm } from "@app/client";
import { Row, Rows } from "@app/ui";
import { useState } from "react";
import { Confirm } from "../../../components/overlays/Confirm.tsx";
import { useClient } from "../../../hooks/useClient.ts";
import { later } from "../../../lib/later.ts";
import { navigate } from "../../../lib/router.ts";

export function Remove({ m }: { m: MachineVm }) {
  const c = useClient();
  const [sure, setSure] = useState(false);
  const remove = () => {
    setSure(false);
    navigate("/machines", true, true);
    later(m.id, "Removed", () =>
      c.request("machineDecide", { machine: m.id, decision: "revoke", harnesses: [] }),
    );
  };
  return (
    <Rows>
      <Row label="Remove" danger className="lone" onClick={() => setSure(true)} testId="remove" />
      {sure && (
        <Confirm
          ask={`Remove ${m.name}?`}
          act="Remove"
          onAct={remove}
          onClose={() => setSure(false)}
          testId="remove-sheet"
          actId="remove-confirm"
        />
      )}
    </Rows>
  );
}
