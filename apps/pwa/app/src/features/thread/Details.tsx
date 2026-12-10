import type { ThreadView } from "@app/client";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { ModelPopup } from "../../components/form/ModelPopup.tsx";
import { Popup } from "../../components/form/Popup.tsx";
import { useClient, useLoad } from "../../hooks/useClient.ts";
import { modelName } from "../../hooks/useModels.ts";
import { clock } from "../../lib/format.ts";
import { harnessName, listedHarnesses } from "../../lib/names.ts";
import { toast } from "../../lib/toast.ts";

function span(start: number, end: number) {
  return `${clock(start)} – ${end ? clock(end) : "now"}`;
}

const inboundWord: Record<string, string> = { accept: "Accept", ask: "Ask", refuse: "Refuse" };

/** A thread's Details: where it runs, its agent and model, who may write to it, and each run. */
export function Details({ tv }: { tv: ThreadView }) {
  const c = useClient();
  const settings = useLoad((c) => c.call("settingsGet", {}, "settings"), []);
  const t = tv.thread;
  if (!t) return null;
  const inherited = settings.data?.inbound || "accept";
  const last = tv.runs.at(-1);
  const current = t.model || last?.model || "";
  const moved = tv.runs
    .toReversed()
    .map((r, i, rs) => [rs[i + 1]?.machineName, r.machineName])
    .find(([a, b]) => a && b && a !== b);
  return (
    <Grp head="Details" testId="details">
      <MCell label="Running on" value={last?.machineName ?? "—"} />
      {moved && <MCell label={`Moved from ${moved[0]} to ${moved[1]}`} testId="moved" />}
      <MCell label="Agent" value={harnessName[t.harness] ?? t.harness} />
      <MCell
        label="Model"
        right={
          listedHarnesses.has(t.harness) ? (
            <ModelPopup
              harness={t.harness}
              value={current}
              withDefault={false}
              onChange={(m) =>
                void c
                  .request("threadSetModel", { thread: t.id, model: m })
                  .catch((e: Error) => toast(e.message))
              }
              testId="model"
            />
          ) : (
            <span className="v">{modelName(current)}</span>
          )
        }
      />
      <MCell
        label="Messages from Threads"
        right={
          <Popup
            label="Messages from Threads"
            value={t.inbound}
            onChange={(v) =>
              void c
                .request("threadSetInbound", { thread: t.id, inbound: v })
                .catch((e: Error) => toast(e.message))
            }
            options={[
              { value: "", label: `${inboundWord[inherited] ?? inherited} · Default` },
              ...["accept", "ask", "refuse"].map((v) => ({ value: v, label: inboundWord[v] ?? v })),
            ]}
            testId="inbound"
          />
        }
      />
      {tv.runs.map((r) => (
        <MCell key={r.id} label={r.machineName} value={span(r.startedMs, r.endedMs)} />
      ))}
    </Grp>
  );
}
