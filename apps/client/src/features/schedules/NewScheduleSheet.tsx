import type { Schedule } from "@app/protocol";
import { Segmented, Sheet } from "@app/ui";
import { useState } from "react";
import { Field } from "../../components/form/Field.tsx";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { Popup } from "../../components/form/Popup.tsx";
import { SheetFoot } from "../../components/form/SheetFoot.tsx";
import { useClient, useView } from "../../hooks/useClient.ts";
import { toast } from "../../lib/toast.ts";
import { notifyWord } from "./words.ts";

const days = ["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"];

export function NewScheduleSheet({
  project,
  onClose,
  onSaved,
}: {
  project: string;
  onClose: () => void;
  onSaved: (s: Schedule) => void;
}) {
  const c = useClient();
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const [name, setName] = useState("");
  const [kind, setKind] = useState(0);
  const [what, setWhat] = useState("");
  const [when, setWhen] = useState("daily");
  const [time, setTime] = useState("08:00");
  const [day, setDay] = useState("1");
  const [every, setEvery] = useState("15m");
  const [cron, setCron] = useState("0 8 * * *");
  const [env, setEnv] = useState("dev");
  const [machine, setMachine] = useState("");
  const [timeout, setTimeout_] = useState("600");
  const [notify, setNotify] = useState("on_failure");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const [h, m] = time.split(":").map((x) => Number(x));
  const cronOf = () => {
    if (when === "daily") return `${m ?? 0} ${h ?? 8} * * *`;
    if (when === "weekdays") return `${m ?? 0} ${h ?? 8} * * 1-5`;
    if (when === "weekly") return `${m ?? 0} ${h ?? 8} * * ${day}`;
    if (when === "cron") return cron.trim();
    return "";
  };
  const save = async () => {
    setBusy(true);
    setErr("");
    try {
      const sc = await c.call(
        "scheduleSet",
        {
          schedule: {
            name: name.trim(),
            project,
            kind: kind === 0 ? "script" : "agent",
            run: kind === 0 ? what.trim() : "",
            goal: kind === 1 ? what.trim() : "",
            cron: when === "every" ? "" : cronOf(),
            every: when === "every" ? every : "",
            tz: Intl.DateTimeFormat().resolvedOptions().timeZone,
            env,
            machine,
            timeoutS: Number(timeout),
            notify,
          },
        },
        "schedule",
      );
      toast(sc.state === "pending_approval" ? "Waiting for approval in the Inbox" : "Schedule saved");
      onSaved(sc);
    } catch (e) {
      setErr((e as Error).message);
    } finally {
      setBusy(false);
    }
  };
  const machines = fleet.machines.filter((x) => x.status === "approved");
  return (
    <Sheet title="New Schedule" onClose={onClose}>
      <div className="col" style={{ gap: 14 }} data-testid="new-schedule-sheet">
        <Field label="Name">
          <input
            className="field-in"
            aria-label="Name"
            value={name}
            onChange={(e) => setName(e.target.value)}
            data-testid="schedule-name"
            // biome-ignore lint/a11y/noAutofocus: first field
            autoFocus
          />
        </Field>
        <Field label="Runs">
          <div style={{ width: 300 }}>
            <Segmented options={["Script", "Agent"]} selected={kind} onSelect={setKind} label="Runs" />
          </div>
        </Field>
        <Field label={kind === 0 ? "Script" : "Goal"}>
          <input
            className={`field-in ${kind === 0 ? "mono" : ""}`}
            aria-label={kind === 0 ? "Script" : "Goal"}
            value={what}
            onChange={(e) => setWhat(e.target.value)}
            data-testid="schedule-what"
          />
        </Field>
        <Grp>
          <MCell
            label="When"
            right={
              <Popup
                label="When"
                value={when}
                onChange={setWhen}
                options={[
                  { value: "daily", label: "Every day" },
                  { value: "weekdays", label: "Weekdays" },
                  { value: "weekly", label: "Every week" },
                  { value: "every", label: "Repeating" },
                  { value: "cron", label: "Cron" },
                ]}
                testId="schedule-when"
              />
            }
          />
          {when === "weekly" && (
            <MCell
              label="Day"
              right={
                <Popup
                  label="Day"
                  value={day}
                  onChange={setDay}
                  options={days.map((d, i) => ({ value: String(i), label: d }))}
                />
              }
            />
          )}
          {(when === "daily" || when === "weekdays" || when === "weekly") && (
            <MCell
              label="Time"
              right={
                <input
                  type="time"
                  className="field-in"
                  style={{ flex: "none", width: 110 }}
                  aria-label="Time"
                  value={time}
                  onChange={(e) => setTime(e.target.value)}
                />
              }
            />
          )}
          {when === "every" && (
            <MCell
              label="Every"
              right={
                <Popup
                  label="Every"
                  value={every}
                  onChange={setEvery}
                  options={["5m", "15m", "30m", "1h", "6h", "12h"].map((v) => ({
                    value: v,
                    label: v.replace("m", " min").replace("h", " h"),
                  }))}
                />
              }
            />
          )}
          {when === "cron" && (
            <MCell
              label="Cron"
              right={
                <input
                  className="field-in mono"
                  aria-label="Cron"
                  value={cron}
                  onChange={(e) => setCron(e.target.value)}
                />
              }
            />
          )}
        </Grp>
        <Grp>
          <MCell
            label="Environment"
            right={
              <Popup
                label="Environment"
                value={env}
                onChange={setEnv}
                options={[
                  { value: "dev", label: "Dev" },
                  { value: "staging", label: "Staging" },
                  { value: "prod", label: "Prod" },
                ]}
                testId="schedule-env"
              />
            }
          />
          <MCell
            label="Runs on"
            right={
              <Popup
                label="Runs on"
                value={machine}
                onChange={setMachine}
                options={[
                  { value: "", label: "Any machine" },
                  ...machines.map((x) => ({ value: x.name, label: x.name })),
                ]}
              />
            }
          />
          <MCell
            label="Timeout"
            right={
              <Popup
                label="Timeout"
                value={timeout}
                onChange={setTimeout_}
                options={["60", "300", "600", "1800", "3600"].map((v) => ({
                  value: v,
                  label: `${Number(v) / 60} min`,
                }))}
              />
            }
          />
          <MCell
            label="Notify"
            right={
              <Popup
                label="Notify"
                value={notify}
                onChange={setNotify}
                options={Object.entries(notifyWord).map(([value, label]) => ({ value, label }))}
              />
            }
          />
        </Grp>
        {err && <p className="err">{err}</p>}
        <SheetFoot
          onBack={onClose}
          primary="Save Schedule"
          disabled={!name.trim() || !what.trim()}
          busy={busy}
          onPrimary={save}
        />
      </div>
    </Sheet>
  );
}
