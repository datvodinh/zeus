import type { ThreadView } from "@app/client";
import { LiveScreen, Row, Rows, Sheet } from "@app/ui";
import { useState } from "react";
import { Page } from "../../components/chrome/Page.tsx";
import { ModelChoice } from "../../components/form/ModelChoice.tsx";
import { ModelPopup } from "../../components/form/ModelPopup.tsx";
import { Popup } from "../../components/form/Popup.tsx";
import { useScreen } from "../../hooks/machines/useScreen.ts";
import { useWideWindow } from "../../hooks/page/useWide.ts";
import { useClient } from "../../hooks/useClient.ts";
import { modelName } from "../../hooks/useModels.ts";
import { clock, dayTime } from "../../lib/format.ts";
import { harnessName, listedHarnesses } from "../../lib/names.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { modelPick } from "./modelPick.ts";

export function Details({ tv, onClose }: { tv: ThreadView; onClose: () => void }) {
  const wide = useWideWindow();
  if (wide)
    return (
      <Page
        title="Details"
        sub={tv.thread?.title}
        back={onClose}
        backLabel={tv.thread?.title}
        testId="details"
      >
        <DetailRows tv={tv} />
      </Page>
    );
  return (
    <Sheet title="Details" onClose={onClose} testId="details">
      <DetailRows tv={tv} />
    </Sheet>
  );
}

function DetailRows({ tv }: { tv: ThreadView }) {
  const c = useClient();
  const [choosing, setChoosing] = useState(false);
  const t = tv.thread;
  if (!t) return null;
  const last = tv.runs.at(-1);
  const model = t.model || last?.model || "";
  const branch = tv.pulls.findLast((p) => p.head)?.head;
  const moved = tv.runs
    .toReversed()
    .map((r, i, rs) => [rs[i + 1]?.machineName, r.machineName])
    .find(([a, b]) => a && b && a !== b);
  const pick = modelPick(c, t);
  const agent = harnessName[t.harness] ?? t.harness;
  return (
    <>
      <LastPicture tv={tv} />
      <Rows>
        <Row
          label="Machine"
          value={last?.machineName || "None yet"}
          go={!!last?.machine}
          onClick={
            last?.machine ? () => navigate(`/machines/${encodeURIComponent(last.machine)}`) : undefined
          }
        />
        {moved && <Row label={`Moved from ${moved[0]} to ${moved[1]}`} testId="moved" />}
        <Row
          label="Agent"
          value={agent}
          go={!!pick}
          onClick={pick && (() => setChoosing(true))}
          testId="agent"
        />
        <Row
          label="Model"
          value={listedHarnesses.has(t.harness) ? undefined : modelName(model)}
          right={
            listedHarnesses.has(t.harness) && (
              <ModelPopup
                harness={t.harness}
                value={model}
                withDefault={false}
                onChange={(m) =>
                  void c
                    .request("threadSetModel", { thread: t.id, model: m })
                    .catch((e: Error) => toast(e.message))
                }
                testId="model"
              />
            )
          }
        />
        {branch && <Row label="Branch" value={<span className="mono">{branch}</span>} />}
        <Row label="Started" value={dayTime(t.createdMs)} />
      </Rows>
      <Rows>
        <Row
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
                { value: "", label: "As in Settings" },
                { value: "accept", label: "Accept" },
                { value: "ask", label: "Ask" },
                { value: "refuse", label: "Refuse" },
              ]}
              testId="inbound"
            />
          }
        />
      </Rows>
      {tv.runs.length > 1 && (
        <Rows head="Runs">
          {tv.runs.map((r) => (
            <Row
              key={r.id}
              label={r.machineName}
              value={
                <span className="num">
                  {clock(r.startedMs)} – {r.endedMs ? clock(r.endedMs) : "now"}
                </span>
              }
            />
          ))}
        </Rows>
      )}
      {choosing && pick && <ModelChoice {...pick} onClose={() => setChoosing(false)} />}
    </>
  );
}

function LastPicture({ tv }: { tv: ThreadView }) {
  const sc = tv.screen;
  const frame = useScreen(sc?.run, !!sc?.live);
  if (!frame?.url) return null;
  return (
    <div className="hero-pic">
      <LiveScreen src={frame.url} />
    </div>
  );
}
