import { Row, Rows } from "@app/ui";
import { ModelPopup } from "../../components/form/ModelPopup.tsx";
import { Popup } from "../../components/form/Popup.tsx";
import { useSettings } from "../../hooks/useSettings.ts";
import { shownZone, utc } from "../../lib/settings/zone.ts";
import { atOnce, keySpend } from "./options.ts";

const city = (zone: string) => (zone.split("/").at(-1) ?? zone).replaceAll("_", " ");

function zonesWith(now: string) {
  const all = new Set(
    [now, utc, ...Intl.supportedValuesOf("timeZone")].filter((zone) => zone && zone !== "UTC"),
  );
  return [...all]
    .map((zone) => ({ value: zone, label: city(zone) }))
    .toSorted((a, b) => a.label.localeCompare(b.label));
}

export function Advanced() {
  const { s, save } = useSettings();
  if (!s) return null;
  return (
    <Rows>
      <Row
        label="Threads at once"
        right={
          <Popup
            label="Threads at once"
            value={String(s.maxParallelPerSubscription)}
            onChange={(v) => save({ maxParallelPerSubscription: Number(v) })}
            options={atOnce(s.maxParallelPerSubscription)}
            testId="threads-at-once"
          />
        }
      />
      <Row
        label="Daily API key limit"
        right={
          <Popup
            label="Daily API key limit"
            value={String(s.dailySpendCapUsd)}
            onChange={(v) => save({ dailySpendCapUsd: Number(v) })}
            options={keySpend(s.dailySpendCapUsd)}
            testId="key-spend"
          />
        }
      />
      <Row
        label="New threads use"
        right={
          <ModelPopup
            harness="claude-code"
            label="New threads use"
            value={s.defaultWorkerModel}
            onChange={(v) => save({ defaultWorkerModel: v })}
            testId="worker-model"
          />
        }
      />
      <Row
        label="Time zone"
        right={
          <Popup
            label="Time zone"
            value={shownZone(s.timeZone)}
            onChange={(v) => save({ timeZone: v })}
            options={zonesWith(shownZone(s.timeZone))}
            testId="time-zone"
          />
        }
      />
    </Rows>
  );
}
