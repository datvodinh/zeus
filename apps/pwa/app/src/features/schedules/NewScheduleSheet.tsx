import type { Schedule } from "@app/protocol";
import { Button, Row, Sheet } from "@app/ui";
import { useState } from "react";
import { InputRow } from "../../components/form/InputRow.tsx";
import { Popup } from "../../components/form/Popup.tsx";
import { useClient, useView } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { toast } from "../../lib/toast.ts";
import { RhythmRows } from "./RhythmRows.tsx";
import { daily, timesOf } from "./rhythm.ts";
import { tellWord } from "./words.ts";

const LONGEST = 48;
const limits = ["60", "300", "600", "1800", "3600"];
const kinds = [
  { value: "agent", label: "An agent" },
  { value: "script", label: "A script" },
];

export function nameFrom(words: string): string {
  const line =
    words
      .trim()
      .split("\n")[0]
      ?.replace(/[.!?:;,\s]+$/, "") ?? "";
  if (line.length <= LONGEST) return line;
  const end = line.lastIndexOf(" ", LONGEST);
  return line.slice(0, end > 0 ? end : LONGEST);
}

export function NewScheduleSheet({
  project,
  onClose,
  onSaved,
}: {
  project?: string;
  onClose: () => void;
  onSaved: (s: Schedule) => void;
}) {
  const c = useClient();
  const { projects } = useProjects();
  const fleet = useView(["fleet"], (x) => x.core.fleet());
  const [into, setInto] = useState(project ?? projects[0]?.id ?? "");
  const [words, setWords] = useState("");
  const [name, setName] = useState("");
  const [kind, setKind] = useState("agent");
  const [rhythm, setRhythm] = useState(daily);
  const [machine, setMachine] = useState("");
  const [limit, setLimit] = useState("600");
  const [notify, setNotify] = useState("on_failure");
  const [more, setMore] = useState(false);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const script = kind === "script";
  const called = name.trim() || nameFrom(words);
  const save = async () => {
    setBusy(true);
    setErr("");
    try {
      const s = await c.call(
        "scheduleSet",
        {
          schedule: {
            name: called,
            project: into,
            kind,
            run: script ? words.trim() : "",
            goal: script ? "" : words.trim(),
            ...timesOf(rhythm),
            tz: Intl.DateTimeFormat().resolvedOptions().timeZone,
            machine,
            timeoutS: Number(limit),
            notify,
          },
        },
        "schedule",
      );
      toast(s.state === "pending_approval" ? "It waits for you in the Inbox" : `${s.name} is scheduled`);
      onSaved(s);
    } catch (e) {
      setErr((e as Error).message);
      setBusy(false);
    }
  };
  return (
    <Sheet
      title="New Schedule"
      onClose={onClose}
      testId="new-schedule-sheet"
      foot={
        <Button
          main
          wide
          disabled={!words.trim() || !into || busy}
          onClick={() => void save()}
          testId="sheet-primary"
        >
          Add Schedule
        </Button>
      }
    >
      <textarea
        className={script ? "field mono k-words" : "field k-words"}
        aria-label={script ? "Script" : "What to do"}
        placeholder={script ? "mise run backup" : "What should it do?"}
        value={words}
        autoFocus
        onChange={(e) => setWords(e.target.value)}
        data-testid="schedule-what"
      />
      <div className="rows">
        <RhythmRows value={rhythm} onChange={setRhythm} />
        {!project && projects.length > 1 && (
          <Row
            label="Project"
            right={
              <Popup
                label="Project"
                value={into}
                options={projects.map((p) => ({ value: p.id, label: p.name }))}
                onChange={setInto}
                testId="schedule-project"
              />
            }
          />
        )}
        <Row
          label="Tell me"
          right={
            <Popup
              label="Tell me"
              value={notify}
              options={Object.entries(tellWord).map(([value, label]) => ({ value, label }))}
              onChange={setNotify}
            />
          }
        />
        {!more && <Row label="More" go onClick={() => setMore(true)} testId="schedule-options" />}
      </div>
      {more && (
        <div className="rows">
          <InputRow
            label="Name"
            value={name}
            placeholder={nameFrom(words) || "From the words"}
            onChange={setName}
            testId="schedule-name"
          />
          <Row
            label="Runs"
            right={
              <Popup label="Runs" value={kind} options={kinds} onChange={setKind} testId="schedule-kind" />
            }
          />
          <Row
            label="Runs on"
            right={
              <Popup
                label="Runs on"
                value={machine}
                options={[
                  { value: "", label: "Any machine" },
                  ...fleet.machines
                    .filter((m) => m.status === "approved")
                    .map((m) => ({ value: m.name, label: m.name })),
                ]}
                onChange={setMachine}
              />
            }
          />
          <Row
            label="Stops after"
            right={
              <Popup
                label="Stops after"
                value={limit}
                options={limits.map((v) => ({ value: v, label: `${Number(v) / 60} min` }))}
                onChange={setLimit}
              />
            }
          />
        </div>
      )}
      {err && (
        <p className="red" role="alert">
          {err}
        </p>
      )}
    </Sheet>
  );
}
