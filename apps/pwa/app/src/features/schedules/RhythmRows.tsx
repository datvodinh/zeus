import { Row } from "@app/ui";
import { InputRow } from "../../components/form/InputRow.tsx";
import { type Choice, Popup } from "../../components/form/Popup.tsx";
import { TimeRow } from "../../components/form/TimeRow.tsx";
import { days, everies, type Repeat, type Rhythm, spanWords, takesTime } from "./rhythm.ts";

const repeats: Choice<Repeat>[] = [
  { value: "hourly", label: "Every hour" },
  { value: "daily", label: "Every day" },
  { value: "weekdays", label: "Weekdays" },
  { value: "weekly", label: "Every week" },
  { value: "every", label: "More often" },
  { value: "cron", label: "Custom (cron)" },
];

export function RhythmRows({ value, onChange }: { value: Rhythm; onChange: (r: Rhythm) => void }) {
  const set = (patch: Partial<Rhythm>) => onChange({ ...value, ...patch });
  const spans = everies.includes(value.every) ? everies : [value.every, ...everies];
  return (
    <>
      <Row
        label="Repeat"
        right={
          <Popup
            label="Repeat"
            value={value.repeat}
            options={value.repeat === "once" ? [{ value: "once", label: "Once" }, ...repeats] : repeats}
            onChange={(repeat) => set({ repeat })}
            testId="schedule-when"
          />
        }
      />
      {value.repeat === "weekly" && (
        <Row
          label="Day"
          right={
            <Popup
              label="Day"
              value={value.day}
              options={days.map((label, i) => ({ value: String(i), label }))}
              onChange={(day) => set({ day })}
            />
          }
        />
      )}
      {takesTime(value) && <TimeRow label="At" value={value.time} onChange={(time) => set({ time })} />}
      {value.repeat === "every" && (
        <Row
          label="Every"
          right={
            <Popup
              label="Every"
              value={value.every}
              options={spans.map((v) => ({ value: v, label: spanWords(v) }))}
              onChange={(every) => set({ every })}
            />
          }
        />
      )}
      {value.repeat === "cron" && (
        <InputRow label="Cron" mono value={value.cron} onChange={(cron) => set({ cron })} />
      )}
    </>
  );
}
