// Machines: card grid, detail (live screen, access, leases), and the Add a Machine sheet.
import { type MachineVm, stepUp, type ThreadVm } from "@app/client";
import { LiveScreen, MachineCard, Pill, Segmented, Sheet, Toggle } from "@app/ui";
import { useEffect, useMemo, useState } from "react";
import { useProjects, useWorkingThreads } from "../ctx.tsx";
import { Back, Gb, Grp, MCell, Mg, Popup, SearchField, Tbar } from "../kit.tsx";
import {
  clock,
  dayTime,
  envWord,
  harnessName,
  minutesLeft,
  navigate,
  toast,
  useClient,
  useLoad,
  useNow,
  useScreen,
  useView,
  useWide,
} from "../lib.tsx";
import { ApproveMachine } from "./onboarding.tsx";

/** OS tabs, the one command with its code, Copy, and a waiting spinner. */
export function PairCommand() {
  const c = useClient();
  const [os, setOs] = useState(() =>
    /Win/.test(navigator.platform) ? 2 : /Mac/.test(navigator.platform) ? 0 : 1,
  );
  const [n, setN] = useState(0);
  const sc = useLoad(
    (c) => c.call("setupCodeCreate", { name: "", role: "computer", env: "dev" }, "setupCode"),
    [n],
  );
  const now = useNow(15000);
  useEffect(() => {
    if (sc.data && Number(sc.data.expiresMs) < now) setN((x) => x + 1);
  }, [sc.data, now]);
  void c;
  const cmd = sc.data ? (os === 2 ? sc.data.windowsCommand : sc.data.command) : "";
  const code = sc.data?.code ?? "";
  const i = cmd.indexOf(code);
  return (
    <div className="col" style={{ gap: 14 }} data-testid="pair-command">
      <div style={{ width: 300, maxWidth: "100%" }}>
        <Segmented
          options={["Mac", "Linux", "Windows"]}
          selected={os}
          onSelect={setOs}
          label="Operating system"
        />
      </div>
      <div className="cmdbox" data-testid="command">
        <span style={{ flex: 1 }}>
          {i >= 0 ? (
            <>
              {cmd.slice(0, i)}
              <b style={{ color: "#fff" }}>{code.split("#")[0]}</b>
              {cmd.slice(i + (code.split("#")[0]?.length ?? 0))}
            </>
          ) : (
            cmd
          )}
        </span>
        <button
          type="button"
          className="mbtn"
          onClick={() => {
            void navigator.clipboard?.writeText(cmd).then(() => toast("Copied"));
          }}
        >
          Copy
        </button>
      </div>
      <div className="row" style={{ gap: 10, fontSize: 13 }}>
        <span className="spin" />
        <span>Waiting…</span>
      </div>
      {sc.error && <p className="err">{sc.error}</p>}
    </div>
  );
}

function activityOf(m: MachineVm): "work" | "idle" | "off" {
  if (!m.online) return "off";
  return m.activity === "work" ? "work" : "idle";
}

/** Working threads by the machine their latest run is on. */
function useWorkByMachine(): Map<string, ThreadVm[]> {
  const working = useWorkingThreads();
  const c = useClient();
  const runs = useView(
    working.map((t) => `thread:${t.id}`),
    (c) => working.map((t) => c.core.thread(t.id).runs.at(-1)?.machine ?? ""),
  );
  void c;
  const out = new Map<string, ThreadVm[]>();
  working.forEach((t, i) => {
    const m = runs[i];
    if (!m) return;
    out.set(m, [...(out.get(m) ?? []), t]);
  });
  return out;
}

function FaceOf({ thread }: { thread: ThreadVm }) {
  const v = useView([`thread:${thread.id}`], (c) => c.core.thread(thread.id).screen);
  const f = useScreen(v?.run, !!v?.live);
  if (!v) return <span className="spin" />;
  return <LiveScreen src={f?.url} video={f?.video} live={!!f} caption={v.caption} />;
}

export function MachinesScreen({ id }: { id?: string }) {
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const work = useWorkByMachine();
  const [q, setQ] = useState("");
  const [add, setAdd] = useState(false);
  const wide = useWide();
  const list = fleet.machines.filter(
    (m) => m.status !== "revoked" && m.name.toLowerCase().includes(q.toLowerCase()),
  );
  const sel = id ? fleet.machines.find((m) => m.id === id) : undefined;
  const toolbar = (
    <>
      <Mg
        items={[
          {
            icon: "plus",
            label: "Add Machine",
            show: wide,
            onClick: () => setAdd(true),
            testId: "add-machine",
          },
        ]}
      />
      <SearchField value={q} onChange={setQ} />
    </>
  );
  if (!sel)
    return (
      <>
        <Tbar
          large={!wide}
          title="Machines"
          left={!wide && <Back to="/settings" label="Settings" />}
          right={
            wide ? (
              toolbar
            ) : (
              <Gb icon="plus" label="Add Machine" onClick={() => setAdd(true)} testId="add-machine" />
            )
          }
        />
        <div className="mgridc" data-testid="machines-grid">
          {list.map((m) => (
            <MachineCardLive key={m.id} m={m} working={work.get(m.id) ?? []} />
          ))}
        </div>
        {add && <AddMachineSheet onClose={() => setAdd(false)} />}
      </>
    );
  return (
    <>
      <Tbar
        title={sel.name}
        sub={
          sel.role === "capability"
            ? `Node · ${envWord[sel.env] ?? sel.env}`
            : `${envWord[sel.env] ?? sel.env} · ${activityOf(sel) === "work" ? "working" : activityOf(sel) === "idle" ? "idle" : "asleep"}`
        }
        left={!wide && <Back to="/machines" />}
        right={wide ? toolbar : undefined}
      />
      <div className="mcols">
        <div className="mlist hide-mob" style={{ width: 260 }}>
          {list.map((m) => (
            <button
              key={m.id}
              type="button"
              className={`mrow ${m.id === sel.id ? "on" : ""}`}
              style={{ alignItems: "center", width: "100%", textAlign: "left" }}
              onClick={() => navigate(`/machines/${m.id}`)}
            >
              <span className="col" style={{ minWidth: 0 }}>
                <b>{m.name}</b>
                <small>
                  {envWord[m.env] ?? m.env} · {stateWord(m)}
                </small>
              </span>
            </button>
          ))}
        </div>
        <div className="mdet">
          {sel.role === "capability" && sel.status !== "pending" ? (
            <NodeDetail m={sel} />
          ) : (
            <MachineDetail m={sel} working={work.get(sel.id) ?? []} />
          )}
        </div>
      </div>
      {add && <AddMachineSheet onClose={() => setAdd(false)} />}
    </>
  );
}

function stateWord(m: MachineVm): string {
  if (m.status === "pending") return "Waiting for approval";
  const a = activityOf(m);
  if (m.role === "capability") return a === "off" ? "Asleep" : "Idle";
  return a === "work" ? "Working" : a === "idle" ? "Ready" : "Asleep";
}

function MachineCardLive({ m, working }: { m: MachineVm; working: ThreadVm[] }) {
  const t = working[0];
  if (m.role === "capability")
    return (
      <MachineCard
        name={m.name}
        state={activityOf(m) === "off" ? "off" : "idle"}
        subtitle={`${envWord[m.env] ?? m.env} · ${stateWord(m)}`}
        screen={
          <>
            <span className="t-t2" data-testid="node-face">
              {m.commands.length} {m.commands.length === 1 ? "command" : "commands"}
            </span>
            <Pill label="Node" />
          </>
        }
        onClick={() => navigate(`/machines/${m.id}`)}
      />
    );
  return (
    <MachineCard
      name={m.name}
      state={activityOf(m)}
      subtitle={`${envWord[m.env] ?? m.env} · ${stateWord(m)}`}
      screen={t ? <FaceOf thread={t} /> : undefined}
      onClick={() => navigate(`/machines/${m.id}`)}
    />
  );
}

function MachineDetail({ m, working }: { m: MachineVm; working: ThreadVm[] }) {
  const c = useClient();
  const creds = useLoad((c) => c.call("credentialList", {}, "credentials"), [m.id]);
  const now = useNow(30000);
  const wide = useWide();
  const { projects } = useProjects();
  const projectName = (id: string) => projects.find((p) => p.id === id)?.name ?? "";
  const leases = (creds.data?.credentials ?? []).flatMap((cr) =>
    cr.leases
      .filter((l) => l.machineName === m.name && Number(l.expiresMs) > now)
      .map((l) => ({ name: cr.name, l })),
  );
  const [confirm, setConfirm] = useState(false);
  if (m.status === "pending")
    return (
      <div className="col pdet" style={{ gap: 16, maxWidth: 640 }}>
        <ApproveMachine machine={m} />
      </div>
    );
  const t = working[0];
  const setAccess = async (env: string, harnesses: string[]) => {
    try {
      if (env === "prod" && m.env !== "prod") await stepUp();
      await c.request("machineDecide", { machine: m.id, decision: "update", env, harnesses });
    } catch (e) {
      toast((e as Error).message);
    }
  };
  const outside = wide ? "Run outside the sandbox" : "Run Outside the Sandbox";
  const setHostScripts = async (on: boolean) => {
    try {
      await c.request("machineDecide", {
        machine: m.id,
        decision: "update",
        env: m.env,
        harnesses: [],
        hostScripts: on,
      });
    } catch (e) {
      toast((e as Error).message);
    }
  };
  return (
    <div className="mdet-grid" data-testid="machine-detail">
      <div className="col" style={{ gap: 14 }}>
        {t ? <FaceOf thread={t} /> : <LiveScreen live={false} placeholder={m.online ? "Idle" : "Asleep"} />}
        {working.length > 0 && (
          <Grp head="Working on">
            {working.map((w) => (
              <MCell
                key={w.id}
                label={w.title}
                value={projectName(w.project)}
                onClick={() => navigate(`/t/${w.id}`)}
              />
            ))}
          </Grp>
        )}
      </div>
      <div className="col" style={{ gap: 14 }}>
        <Grp head="Access">
          <MCell
            label="Environment"
            right={
              <Popup
                label="Environment"
                value={m.env}
                onChange={(e) => setAccess(e, m.harnesses)}
                options={[
                  { value: "dev", label: "Dev" },
                  { value: "staging", label: "Staging" },
                  { value: "prod", label: "Prod" },
                ]}
                testId="machine-env"
              />
            }
          />
          <MCell
            label="Agents"
            value={m.harnesses
              .filter((h) => h !== "script")
              .map((h) => harnessName[h] ?? h)
              .join(", ")}
          />
        </Grp>
        {leases.length > 0 && (
          <Grp head="Leased now">
            {leases.map(({ name, l }) => (
              <MCell
                key={`${name}:${l.run}`}
                label={name}
                mono
                value={minutesLeft(Number(l.expiresMs), now)}
              />
            ))}
          </Grp>
        )}
        <Grp head="Scripts">
          <MCell
            label="Sandbox"
            value={m.sandbox ? "Available" : "Not on this computer"}
            testId="machine-sandbox"
          />
          <MCell
            label={outside}
            right={<Toggle on={m.hostScripts} label={outside} onChange={(v) => void setHostScripts(v)} />}
          />
        </Grp>
        <div className="row" style={{ gap: 8 }}>
          {confirm ? (
            <>
              <button
                type="button"
                className="mbtn dest"
                onClick={() =>
                  void c
                    .request("machineDecide", { machine: m.id, decision: "revoke", env: "", harnesses: [] })
                    .then(() => navigate("/machines"))
                }
                data-testid="remove-confirm"
              >
                Remove {m.name}
              </button>
              <button type="button" className="mbtn" onClick={() => setConfirm(false)}>
                Cancel
              </button>
            </>
          ) : (
            <button type="button" className="mbtn dest" onClick={() => setConfirm(true)} data-testid="remove">
              Remove…
            </button>
          )}
        </div>
      </div>
    </div>
  );
}

function callResult(status: string, rows: number): string {
  if (status === "ok") return `Succeeded · ${rows} ${rows === 1 ? "row" : "rows"}`;
  if (status === "denied") return "Denied";
  if (status === "running") return "Running";
  return "Failed";
}

/** A capability node: its commands, recent calls and access; no screen. */
function NodeDetail({ m }: { m: MachineVm }) {
  const c = useClient();
  const now = useNow(15000);
  const calls = useLoad((c) => c.call("nodeCalls", { machine: m.id }, "nodeCalls"), [m.id, now]);
  const { projects } = useProjects();
  const allowed = projects.filter((p) => p.machines.length === 0 || p.machines.includes(m.name));
  const [confirm, setConfirm] = useState(false);
  const setEnv = async (env: string) => {
    try {
      if (env === "prod" && m.env !== "prod") await stepUp();
      await c.request("machineDecide", { machine: m.id, decision: "update", env, harnesses: m.harnesses });
    } catch (e) {
      toast((e as Error).message);
    }
  };
  const recent = calls.data?.calls ?? [];
  return (
    <div className="mdet-grid" data-testid="node-detail">
      <div className="col" style={{ gap: 14 }}>
        <Grp head="Commands">
          {m.commands.map((cmd) => (
            <MCell
              key={cmd.name}
              label={cmd.signature}
              mono
              value={cmd.write ? "Write" : "Read"}
              testId="node-command"
            />
          ))}
        </Grp>
        {recent.length > 0 && (
          <Grp head="Recent calls">
            {recent.map((r) => (
              <MCell
                key={r.id}
                label={`${new Date(Number(r.atMs)).toDateString() === new Date(now).toDateString() ? clock(Number(r.atMs)) : dayTime(Number(r.atMs), now)} · ${r.threadTitle}`}
                value={callResult(r.status, r.rows)}
                onClick={r.thread ? () => navigate(`/t/${r.thread}`) : undefined}
                testId="node-call"
              />
            ))}
          </Grp>
        )}
      </div>
      <div className="col" style={{ gap: 14 }}>
        <Grp head="Access">
          <MCell
            label="Environment"
            right={
              <Popup
                label="Environment"
                value={m.env}
                onChange={(e) => void setEnv(e)}
                options={[
                  { value: "dev", label: "Dev" },
                  { value: "staging", label: "Staging" },
                  { value: "prod", label: "Prod" },
                ]}
                testId="machine-env"
              />
            }
          />
          <MCell
            label="Projects"
            value={
              allowed.length === projects.length
                ? "All projects"
                : allowed.map((p) => p.name).join(", ") || "None"
            }
          />
        </Grp>
        <div className="row" style={{ gap: 8 }}>
          {confirm ? (
            <>
              <button
                type="button"
                className="mbtn dest"
                onClick={() =>
                  void c
                    .request("machineDecide", { machine: m.id, decision: "revoke", env: "", harnesses: [] })
                    .then(() => navigate("/machines"))
                }
                data-testid="remove-confirm"
              >
                Remove {m.name}
              </button>
              <button type="button" className="mbtn" onClick={() => setConfirm(false)}>
                Cancel
              </button>
            </>
          ) : (
            <button type="button" className="mbtn dest" onClick={() => setConfirm(true)} data-testid="remove">
              Remove…
            </button>
          )}
        </div>
      </div>
    </div>
  );
}

/** Add a Machine: command and code, installing, approve (environment and agents), done. */
export function AddMachineSheet({ onClose }: { onClose: () => void }) {
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const known = useMemo(() => new Set(fleet.machines.map((m) => m.id)), []);
  const fresh = fleet.machines.find((m) => !known.has(m.id) || m.status === "pending");
  const step = fresh?.status === "pending" ? 2 : fresh?.status === "approved" ? 3 : 0;
  useEffect(() => {
    if (step === 3) onClose();
  }, [step, onClose]);
  return (
    <Sheet title="Add a Machine" onClose={onClose} steps={{ count: 4, current: step }}>
      {step === 0 && (
        <>
          <PairCommand />
          <div className="row">
            <span className="sp" />
            <button type="button" className="mbtn lg" onClick={onClose}>
              Cancel
            </button>
          </div>
        </>
      )}
      {step === 2 && fresh && <ApproveMachine machine={fresh} onApproved={() => onClose()} />}
    </Sheet>
  );
}
