import type { MachineVm } from "@app/client";
import type { Machine } from "@app/protocol";
import { Row, Rows, Toggle } from "@app/ui";
import { useEffect, useRef, useState } from "react";
import { Page } from "../../../components/chrome/Page.tsx";
import { SavedRow, SavedWords } from "../../../components/form/SavedField.tsx";
import { WordRows } from "../../../components/form/WordRows.tsx";
import { useClient } from "../../../hooks/useClient.ts";
import { credentials } from "../../../hooks/useConnections.ts";
import { useNow } from "../../../hooks/useNow.ts";
import { useProjects } from "../../../hooks/useProjects.ts";
import { age, minutesLeft } from "../../../lib/format.ts";
import { navigate } from "../../../lib/router.ts";
import { toast } from "../../../lib/toast.ts";
import { machinePath } from "../../../lib/window/desktop.ts";

interface Change {
  name?: string;
  description?: string;
  labels?: { labels: string[] };
  hostScripts?: boolean;
}

export function DetailsPage({
  m,
  info,
  reload,
}: {
  m: MachineVm;
  info: Machine | undefined;
  reload: () => void;
}) {
  const c = useClient();
  const { projects } = useProjects();
  const hosted = projects.filter((p) => m.hostedProjects.includes(p.id));
  const h = info?.hardware;
  const seen = m.lastSeenMs ? age(m.lastSeenMs) : "Never";
  const last = useRef<Promise<unknown>>(Promise.resolve());
  const save = async (change: Change) => {
    const sent = last.current.then(() =>
      c.request("machineDecide", { machine: m.id, decision: "update", ...change }),
    );
    last.current = sent.catch(() => {});
    try {
      await sent;
      reload();
      return true;
    } catch (e) {
      toast((e as Error).message);
      return false;
    }
  };
  const facts: [string, string][] = [
    ["Graphics", h?.gpu ?? ""],
    ["Cores", h?.cores ? String(h.cores) : ""],
    ["Last seen", m.online ? "Now" : seen],
    ["Version", m.version],
    ["Code", m.fingerprint],
  ];
  return (
    <Page title="Details" sub={m.name} back={machinePath(m.id)} testId="machine-about">
      <div className="rows">
        <SavedRow
          label="Name"
          value={m.name}
          needed
          max={64}
          onSave={(name) => void save({ name })}
          testId="machine-name"
        />
      </div>
      <SavedWords
        label="What it does for you"
        value={info?.description ?? ""}
        max={500}
        onSave={(description) => void save({ description })}
        testId="machine-description"
      />
      <Labels labels={info?.labels ?? []} onSave={(labels) => save({ labels: { labels } })} />
      <Rows testId="machine-system">
        {facts
          .filter(([, value]) => value)
          .map(([label, value]) => (
            <Row key={label} label={label} value={<span className="num">{value}</span>} />
          ))}
      </Rows>
      <Rows head="Scripts">
        <Row
          label="Sandbox"
          value={m.sandbox ? "Available" : "Not on this machine"}
          testId="machine-sandbox"
        />
        <Row
          label="Run outside the sandbox"
          right={
            <Toggle
              on={m.hostScripts}
              label="Run outside the sandbox"
              onChange={(hostScripts) => void save({ hostScripts })}
            />
          }
        />
      </Rows>
      {hosted.length > 0 && (
        <Rows head="Runs these projects" testId="machine-hosts">
          {hosted.map((p) => (
            <Row key={p.id} label={p.name} go onClick={() => navigate(`/p/${p.id}/coordinator`)} />
          ))}
        </Rows>
      )}
      <KeysInUse m={m} />
    </Page>
  );
}

function KeysInUse({ m }: { m: MachineVm }) {
  const now = useNow(30000);
  const keys = credentials.useNow() ?? [];
  const used = keys.flatMap((k) =>
    k.leases
      .filter((l) => l.machineName === m.name && Number(l.expiresMs) > now)
      .map((l) => ({ id: `${k.name}:${l.run}`, name: k.name, left: minutesLeft(Number(l.expiresMs), now) })),
  );
  if (used.length === 0) return null;
  return (
    <Rows head="Keys in use" testId="machine-keys">
      {used.map((k) => (
        <Row key={k.id} label={k.name} value={<span className="num">{k.left}</span>} />
      ))}
    </Rows>
  );
}

function Labels({ labels: saved, onSave }: { labels: string[]; onSave: (l: string[]) => Promise<boolean> }) {
  const [labels, setLabels] = useState(saved);
  const key = saved.join("\n");
  // oxlint-disable-next-line react-hooks/exhaustive-deps -- key stands for saved
  useEffect(() => setLabels(saved), [key]);
  const change = async (next: string[]) => {
    setLabels(next);
    if (!(await onSave(next))) setLabels(saved);
  };
  const add = (label: string) => {
    if (!/^[^=\s][^=]*=/.test(label)) {
      toast("A label is key=value");
      return false;
    }
    if (!labels.includes(label)) void change([...labels, label.slice(0, 64)]);
    return true;
  };
  return (
    <Rows
      head="Labels"
      note="Notes for you and your projects. They don’t change where work runs."
      testId="machine-labels"
    >
      <WordRows
        words={labels}
        add="key=value"
        onAdd={add}
        onRemove={(label) => void change(labels.filter((l) => l !== label))}
        testIds={{ word: "machine-label", add: "machine-label-add" }}
      />
    </Rows>
  );
}
