import type { Machine } from "@app/protocol";
import { useEffect, useState } from "react";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { Meter } from "../../components/form/Meter.tsx";
import { useClient, useLoad } from "../../hooks/useClient.ts";
import { age } from "../../lib/format.ts";
import { systemName } from "../../lib/names.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { MachineSignIns } from "./MachineSignIns.tsx";

/** Bytes as a short size: 34359738368 is "32 GB". */
function size(bytes: bigint): string {
  const gb = Number(bytes) / 2 ** 30;
  if (gb >= 1000) return `${(gb / 1024).toFixed(1)} TB`;
  return gb >= 10 ? `${Math.round(gb)} GB` : `${gb.toFixed(1)} GB`;
}

const pct = (share: number) => `${Math.round(share * 100)}%`;

/**
 * What a worker says of itself and what you say of it (name, description, labels). The broker sends no event for
 * a load reading, so the page asks again every 15 seconds. */
export function MachineAbout({ id }: { id: string }) {
  const c = useClient();
  const list = useLoad((c) => c.call("machineList", {}, "machines"), [id]);
  const { reload } = list;
  // The broker says when a worker changed (it came on, its sign-ins changed): ask again then, not at the next tick.
  useEffect(() => {
    const stop = c.watch(["fleet"]);
    const off = c.onChange((stream) => {
      if (stream === "fleet") reload();
    });
    return () => {
      off();
      stop();
    };
  }, [c, reload]);
  useEffect(() => {
    const t = setInterval(reload, 15000);
    return () => clearInterval(t);
  }, [reload]);
  const m = list.data?.machines.find((x) => x.id === id);
  if (!m) return null;
  const save = async (change: { name?: string; description?: string; labels?: { labels: string[] } }) => {
    try {
      await c.request("machineDecide", { machine: id, decision: "update", ...change });
      reload();
      return true;
    } catch (e) {
      toast((e as Error).message);
      return false;
    }
  };
  return (
    <>
      <Hardware m={m} />
      <Grp head="System" testId="machine-system">
        <MCell label="Operating System" value={[systemName(m.os), m.arch].filter(Boolean).join(" · ")} />
        <MCell label="Daemon" value={<span className="mono">{m.version || "Unknown"}</span>} />
        {m.fingerprint && <MCell label="Fingerprint" value={<span className="mono">{m.fingerprint}</span>} />}
        <MCell
          label="Last Seen"
          value={m.online ? "Now" : m.lastSeenMs ? age(Number(m.lastSeenMs)) : "Never"}
        />
        {m.editor && m.online && (
          <MCell
            label="Open VS Code"
            value="On this worker's work folder"
            onClick={() => navigate(`/machines/${id}/editor`)}
            testId="machine-editor"
          />
        )}
      </Grp>
      <MachineSignIns m={m} />
      <Name key={m.name} value={m.name} onSave={(n) => save({ name: n })} />
      <Description key={m.description} value={m.description} onSave={(d) => save({ description: d })} />
      <Labels labels={m.labels} onSave={(labels) => save({ labels: { labels } })} />
    </>
  );
}

function Hardware({ m }: { m: Machine }) {
  const h = m.hardware;
  // A daemon too old to say reports none.
  if (!h || (!h.cpu && !h.memoryBytes && !h.diskBytes)) return null;
  const l = m.online ? m.load : undefined;
  const cores = h.cores > 0 ? `${h.cores} cores` : "";
  return (
    <Grp head="Hardware" testId="machine-hardware">
      <MCell label="Processor" value={[h.cpu, cores].filter(Boolean).join(" · ")} />
      {h.gpu && <MCell label="Graphics" value={h.gpu} />}
      {l && l.cpu >= 0 ? <Meter label="Processor Load" value={pct(l.cpu)} pct={l.cpu * 100} /> : null}
      {h.memoryBytes > 0n &&
        (l && l.memory >= 0 ? (
          <Meter label="Memory" value={`${pct(l.memory)} of ${size(h.memoryBytes)}`} pct={l.memory * 100} />
        ) : (
          <MCell label="Memory" value={size(h.memoryBytes)} />
        ))}
      {h.diskBytes > 0n &&
        (l && l.diskFreeBytes > 0n ? (
          <Meter
            label="Disk"
            value={`${size(l.diskFreeBytes)} free of ${size(h.diskBytes)}`}
            pct={(1 - Number(l.diskFreeBytes) / Number(h.diskBytes)) * 100}
          />
        ) : (
          <MCell label="Disk" value={size(h.diskBytes)} />
        ))}
    </Grp>
  );
}

function Name({ value, onSave }: { value: string; onSave: (v: string) => Promise<boolean> }) {
  const [text, setText] = useState(value);
  const name = text.trim();
  const dirty = name !== value;
  const save = () => {
    if (name) void onSave(name);
  };
  return (
    <Grp head="Name">
      <div className="wabout">
        <input
          className="field-in"
          aria-label="Name"
          maxLength={64}
          value={text}
          onChange={(e) => setText(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter" && dirty) save();
          }}
          data-testid="machine-name"
        />
        {dirty && (
          <div className="row" style={{ gap: 8, justifyContent: "flex-end" }}>
            <button type="button" className="mbtn" onClick={() => setText(value)}>
              Cancel
            </button>
            {name && (
              <button type="button" className="mbtn pri" onClick={save} data-testid="machine-name-save">
                Save
              </button>
            )}
          </div>
        )}
      </div>
    </Grp>
  );
}

function Description({ value, onSave }: { value: string; onSave: (v: string) => Promise<boolean> }) {
  const [text, setText] = useState(value);
  const dirty = text.trim() !== value;
  return (
    <Grp head="Description">
      <div className="wabout">
        <textarea
          className="field-in"
          aria-label="Description"
          placeholder="What this worker is for"
          maxLength={500}
          value={text}
          onChange={(e) => setText(e.target.value)}
          data-testid="machine-description"
        />
        {dirty && (
          <div className="row" style={{ gap: 8, justifyContent: "flex-end" }}>
            <button type="button" className="mbtn" onClick={() => setText(value)}>
              Cancel
            </button>
            <button
              type="button"
              className="mbtn pri"
              onClick={() => void onSave(text)}
              data-testid="machine-description-save"
            >
              Save
            </button>
          </div>
        )}
      </div>
    </Grp>
  );
}

function Labels({ labels: saved, onSave }: { labels: string[]; onSave: (l: string[]) => Promise<boolean> }) {
  const [text, setText] = useState("");
  // The labels as you left them: a second change does not wait for the first to come back from the broker.
  const [labels, setLabels] = useState(saved);
  const key = saved.join("\n");
  // oxlint-disable-next-line react-hooks/exhaustive-deps -- key stands for saved
  useEffect(() => setLabels(saved), [key]);
  const change = (next: string[]) => {
    setLabels(next);
    void onSave(next).then((ok) => {
      if (!ok) setLabels(saved);
    });
  };
  const add = () => {
    const l = text.trim();
    if (!l) return;
    if (!/^[^=\s][^=]*=/.test(l)) {
      toast("A label is key=value");
      return;
    }
    setText("");
    if (!labels.includes(l)) change([...labels, l]);
  };
  return (
    <Grp head="Labels" testId="machine-labels">
      <div className="wabout">
        {labels.length > 0 && (
          <div className="wlabels">
            {labels.map((l) => (
              <span key={l} className="wlabel mono" data-testid="machine-label">
                {l}
                <button
                  type="button"
                  aria-label={`Remove ${l}`}
                  onClick={() => change(labels.filter((x) => x !== l))}
                >
                  ×
                </button>
              </span>
            ))}
          </div>
        )}
        <input
          className="field-in mono"
          aria-label="Add a label"
          placeholder="key=value"
          maxLength={64}
          value={text}
          onChange={(e) => setText(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter") add();
          }}
          onBlur={add}
          data-testid="machine-label-add"
        />
        <span className="l3" style={{ fontSize: 12 }}>
          Labels are notes for you and the coordinator. They do not change where work runs.
        </span>
      </div>
    </Grp>
  );
}
