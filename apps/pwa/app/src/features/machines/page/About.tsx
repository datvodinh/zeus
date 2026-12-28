import type { MachineVm } from "@app/client";
import type { Machine } from "@app/protocol";
import { Rows } from "@app/ui";
import { useRef } from "react";
import { SavedRow, SavedWords } from "../../../components/form/SavedField.tsx";
import { useClient } from "../../../hooks/useClient.ts";
import { toast } from "../../../lib/toast.ts";

export function About({ m, info, reload }: { m: MachineVm; info: Machine | undefined; reload: () => void }) {
  const c = useClient();
  const last = useRef<Promise<unknown>>(Promise.resolve());
  const save = (change: { name: string } | { description: string }) => {
    last.current = last.current
      .then(() => c.request("machineDecide", { machine: m.id, decision: "update", ...change }))
      .then(reload, (e: Error) => toast(e.message));
  };
  return (
    <>
      <Rows>
        <SavedRow
          label="Name"
          value={m.name}
          needed
          max={64}
          onSave={(name) => save({ name })}
          testId="machine-name"
        />
      </Rows>
      <SavedWords
        label="What it does for you"
        value={info?.description ?? ""}
        max={500}
        onSave={(description) => save({ description })}
        testId="machine-description"
      />
    </>
  );
}
