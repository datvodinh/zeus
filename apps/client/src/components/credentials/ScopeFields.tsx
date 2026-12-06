import { Toggle } from "@app/ui";
import { useLoad, useView } from "../../hooks/useClient.ts";
import { harnessName } from "../../lib/names.ts";
import { Grp } from "../form/Grp.tsx";
import { MCell } from "../form/MCell.tsx";
import { Popup } from "../form/Popup.tsx";
import { leaseLengths } from "./lease.ts";

export const types = [
  { kind: "connection", label: "Connection", icon: "link" },
  { kind: "env_var", label: "Environment Variable", icon: "term" },
  { kind: "ssh_key", label: "SSH Key", icon: "lock" },
  { kind: "login", label: "Login", icon: "users" },
] as const;

export interface Scope {
  machines: string[];
  agents: string[];
  leaseS: number;
  askEachTime: boolean;
}

const tog = (list: string[], v: string, on: boolean) => (on ? [...list, v] : list.filter((x) => x !== v));

export function ScopeFields({ scope, set }: { scope: Scope; set: (s: Scope) => void }) {
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const agents = useLoad((c) => c.call("agentList", {}, "agents"), []);
  const machines = fleet.machines.filter((m) => m.status === "approved");
  const harnesses = [...new Set((agents.data?.agents ?? []).map((a) => a.harness))];
  return (
    <>
      <div className="grid2">
        <Grp head="Computers">
          {machines.map((m) => (
            <MCell
              key={m.id}
              label={m.name}
              right={
                <Toggle
                  on={!scope.machines.length || scope.machines.includes(m.name)}
                  label={m.name}
                  onChange={(on) =>
                    set({
                      ...scope,
                      machines: tog(
                        scope.machines.length ? scope.machines : machines.map((x) => x.name),
                        m.name,
                        on,
                      ),
                    })
                  }
                />
              }
            />
          ))}
        </Grp>
        <Grp head="Agents">
          {harnesses.map((h) => (
            <MCell
              key={h}
              label={harnessName[h] ?? h}
              right={
                <Toggle
                  on={!scope.agents.length || scope.agents.includes(h)}
                  label={harnessName[h] ?? h}
                  onChange={(on) =>
                    set({ ...scope, agents: tog(scope.agents.length ? scope.agents : harnesses, h, on) })
                  }
                />
              }
            />
          ))}
        </Grp>
      </div>
      <Grp head="Lease">
        <MCell
          label="Lease length"
          right={
            <Popup
              label="Lease length"
              value={String(scope.leaseS || 3600)}
              options={leaseLengths}
              onChange={(v) => set({ ...scope, leaseS: Number(v) })}
            />
          }
        />
        <MCell
          label="Ask each time"
          right={
            <Toggle
              on={scope.askEachTime}
              label="Ask each time"
              onChange={(v) => set({ ...scope, askEachTime: v })}
            />
          }
        />
      </Grp>
    </>
  );
}
