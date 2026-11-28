import type { Agent, CoordinatorHost, Settings } from "@app/protocol";
import { Sheet, Toggle } from "@app/ui";
import { useState } from "react";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { ModelPopup } from "../../components/form/ModelPopup.tsx";
import { Popup } from "../../components/form/Popup.tsx";
import { SheetFoot } from "../../components/form/SheetFoot.tsx";
import { useClient } from "../../hooks/useClient.ts";
import { modelName } from "../../hooks/useModels.ts";
import { harnessName } from "../../lib/names.ts";
import { toast } from "../../lib/toast.ts";
import { providerOf, subscriptionName } from "./agents.ts";

function hostWords(h: CoordinatorHost) {
  if (h.noLogin) return `No login for ${modelName(h.model)}`;
  const p = providerOf(h.harness, h.model);
  return `${modelName(h.model)} · ${h.login === "api_key" ? "API key" : (subscriptionName[p] ?? "Subscription")}`;
}

export function CoordinatorDetail({
  settings,
  agents,
  onChanged,
}: {
  settings: Settings;
  agents: Agent[];
  onChanged: () => void;
}) {
  const c = useClient();
  const [drag, setDrag] = useState<number | null>(null);
  const [sheet, setSheet] = useState<number | "new" | null>(null);
  const save = async (patch: Partial<Settings>) => {
    try {
      await c.request("settingsSet", { ...settings, ...patch });
      onChanged();
    } catch (e) {
      toast((e as Error).message);
    }
  };
  const hosts = settings.coordinatorHosts;
  const move = (from: number, to: number) => {
    const next = [...hosts];
    const [h] = next.splice(from, 1);
    if (h) next.splice(to, 0, h);
    void save({ coordinatorHosts: next });
  };
  return (
    <div className="col pdet" style={{ gap: 16, maxWidth: 640 }} data-testid="coordinator-detail">
      <b style={{ fontSize: 18 }} className="wide-only">
        Coordinator
      </b>
      <Grp head="Hosts" testId="hosts">
        {hosts.map((h, i) => (
          // biome-ignore lint/a11y/useSemanticElements: draggable row
          <div
            // biome-ignore lint/suspicious/noArrayIndexKey: hosts are ordered
            key={i}
            role="button"
            tabIndex={0}
            className="mcell"
            draggable
            onDragStart={() => setDrag(i)}
            onDragOver={(e) => e.preventDefault()}
            onDrop={() => {
              if (drag !== null && drag !== i) move(drag, i);
              setDrag(null);
            }}
            onClick={() => setSheet(i)}
            onKeyDown={(e) => {
              if (e.key === "ArrowUp" && i > 0) move(i, i - 1);
              if (e.key === "ArrowDown" && i < hosts.length - 1) move(i, i + 1);
              if (e.key === "Enter") setSheet(i);
            }}
            data-testid="host"
            style={{ cursor: "grab", opacity: drag === i ? 0.5 : 1 }}
          >
            <span>{harnessName[h.harness] ?? h.harness}</span>
            <span className="v" style={{ display: "flex", gap: 14, alignItems: "center" }}>
              {hostWords(h)}
              <span className="grip" />
            </span>
          </div>
        ))}
        <MCell
          label={<span style={{ color: "#fff" }}>Add Host…</span>}
          onClick={() => setSheet("new")}
          testId="add-host"
        />
      </Grp>
      <Grp>
        <MCell
          label="Switch on limit or error"
          right={
            <Toggle
              on={settings.switchOnLimit}
              label="Switch on limit or error"
              onChange={(v) => void save({ switchOnLimit: v })}
            />
          }
        />
        <MCell
          label="Switch back after reset"
          right={
            <Toggle
              on={settings.switchBackAfterReset}
              label="Switch back after reset"
              onChange={(v) => void save({ switchBackAfterReset: v })}
            />
          }
        />
      </Grp>
      {sheet !== null && (
        <HostSheet
          host={sheet === "new" ? undefined : hosts[sheet]}
          canRemove={hosts.length > 1}
          agents={agents}
          onClose={() => setSheet(null)}
          onSave={(h) => {
            const next = [...hosts];
            if (sheet === "new") next.push(h);
            else next[sheet] = h;
            setSheet(null);
            void save({ coordinatorHosts: next });
          }}
          onRemove={() => {
            if (sheet === "new") return;
            setSheet(null);
            void save({ coordinatorHosts: hosts.filter((_, j) => j !== sheet) });
          }}
        />
      )}
    </div>
  );
}

function HostSheet({
  host,
  canRemove,
  onClose,
  onSave,
  onRemove,
}: {
  host?: CoordinatorHost;
  canRemove: boolean;
  agents: Agent[];
  onClose: () => void;
  onSave: (h: CoordinatorHost) => void;
  onRemove: () => void;
}) {
  const [harness, setHarness] = useState(host?.harness ?? "claude-code");
  const [model, setModel] = useState(host?.model ?? "");
  const [login, setLogin] = useState(host?.login ?? "subscription");
  const prov = providerOf(harness, model);
  const logins = [
    ...(harness !== "opencode" || prov === "openai"
      ? [{ value: "subscription", label: subscriptionName[prov] ?? "Subscription" }]
      : []),
    { value: "api_key", label: "API key" },
  ];
  const loginValue = logins.some((l) => l.value === login) ? login : "api_key";
  return (
    <Sheet title={host ? "Host" : "Add Host"} onClose={onClose}>
      <Grp>
        <MCell
          label="Agent"
          right={
            <Popup
              label="Agent"
              value={harness}
              onChange={(h) => {
                setHarness(h);
                setModel("");
              }}
              options={["claude-code", "codex", "opencode"].map((h) => ({
                value: h,
                label: harnessName[h] ?? h,
              }))}
            />
          }
        />
        <MCell label="Model" right={<ModelPopup harness={harness} value={model} onChange={setModel} />} />
        <MCell
          label="Login"
          right={<Popup label="Login" value={loginValue} onChange={setLogin} options={logins} />}
        />
      </Grp>
      <SheetFoot
        left={
          host &&
          canRemove && (
            <button type="button" className="mbtn lg dest" onClick={onRemove}>
              Remove Host
            </button>
          )
        }
        onBack={onClose}
        primary={host ? "Save" : "Add Host"}
        onPrimary={() =>
          onSave({
            $typeName: "protocol.v1.CoordinatorHost",
            harness,
            model,
            login: loginValue,
            noLogin: false,
          } as CoordinatorHost)
        }
      />
    </Sheet>
  );
}
