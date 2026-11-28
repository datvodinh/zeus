import type { Settings } from "@app/protocol";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { Popup } from "../../components/form/Popup.tsx";
import { type Save } from "./General.tsx";

export function Advanced({ s, save }: { s: Settings; save: Save }) {
  return (
    <Grp>
      <MCell
        label="Threads at once per subscription"
        right={
          <Popup
            label="Threads at once"
            value={String(s.maxParallelPerSubscription)}
            onChange={(v) => void save({ maxParallelPerSubscription: Number(v) })}
            options={["1", "2", "3", "4", "5", "8"].map((n) => ({ value: n, label: n }))}
          />
        }
      />
      <MCell
        label="API key spend a day"
        right={
          <Popup
            label="API key spend a day"
            value={String(s.dailySpendCapUsd)}
            onChange={(v) => void save({ dailySpendCapUsd: Number(v) })}
            options={["0", "5", "10", "20", "50", "100"].map((n) => ({
              value: n,
              label: n === "0" ? "No API key use" : `$${n}`,
            }))}
          />
        }
      />
    </Grp>
  );
}
