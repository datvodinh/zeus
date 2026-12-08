import type { CredentialInfo } from "@app/protocol";
import { Toggle } from "@app/ui";
import { useState } from "react";
import { lengthLabel } from "../../components/credentials/lease.ts";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { Meter } from "../../components/form/Meter.tsx";
import { useClient } from "../../hooks/useClient.ts";
import { minutesLeft } from "../../lib/format.ts";
import { envWord, harnessName } from "../../lib/names.ts";
import { toast } from "../../lib/toast.ts";
import { ConnectionAbout } from "./ConnectionAbout.tsx";
import { kindName } from "./credentials.ts";
import { ScopeSheet } from "./ScopeSheet.tsx";

export function CredentialDetail({
  c,
  now,
  onChanged,
}: {
  c: CredentialInfo;
  now: number;
  onChanged: () => void;
}) {
  const cl = useClient();
  const [edit, setEdit] = useState(false);
  const leases = c.leases.filter((l) => Number(l.expiresMs) > now);
  const revoke = async () => {
    await cl.request("credentialRevoke", { kind: c.kind, name: c.name, env: c.env, delete: false });
    toast("Leases revoked");
    onChanged();
  };
  const saveScope = async (patch: Partial<{ askEachTime: boolean }>) => {
    await cl.request("credentialSet", {
      kind: c.kind,
      name: c.name,
      env: c.env,
      provider: c.provider,
      value: "",
      expiresMs: 0n,
      machines: c.machines,
      agents: c.agents,
      leaseS: c.leaseS,
      askEachTime: patch.askEachTime ?? c.askEachTime,
      description: c.description,
      values: [],
      // Its hosts, and whether agents see its values, stay as they are.
      hosts: c.hosts,
      plain: c.plain,
    });
    onChanged();
  };
  return (
    <div className="col pdet" style={{ gap: 16, maxWidth: 640 }} data-testid="credential-detail">
      <div className="row" style={{ gap: 14 }}>
        <span className="col">
          <b className="mono" style={{ fontSize: 17 }}>
            {c.name}
          </b>
          <span className="l2" style={{ fontSize: 12 }}>
            {[kindName[c.kind] ?? c.kind, envWord[c.env]].filter(Boolean).join(" · ")}
            {c.hint && ` · ••••${c.hint}`}
          </span>
        </span>
        <span className="sp" />
        {leases.length > 0 && (
          <button type="button" className="mbtn dest" onClick={revoke} data-testid="revoke-all">
            Revoke All Leases
          </button>
        )}
      </div>
      {c.kind === "connection" && <ConnectionAbout c={c} onChanged={onChanged} />}
      <Grp head="Leases now" testId="leases">
        {leases.length ? (
          leases.map((l) => {
            const total = Number(l.expiresMs) - Number(l.issuedMs) || 1;
            return (
              <Meter
                key={l.run}
                label={[l.machineName, harnessName[l.harness] ?? l.harness, l.threadTitle]
                  .filter(Boolean)
                  .join(" · ")}
                value={minutesLeft(Number(l.expiresMs), now)}
                pct={((Number(l.expiresMs) - now) / total) * 100}
              />
            );
          })
        ) : (
          <MCell label="Not in use" />
        )}
      </Grp>
      <Grp head="Who can use it">
        <MCell
          label="Computers"
          value={c.machines.length ? c.machines.join(", ") : "All"}
          onClick={() => setEdit(true)}
          testId="scope-machines"
        />
        <MCell
          label="Agents"
          value={c.agents.length ? c.agents.map((a) => harnessName[a] ?? a).join(", ") : "All"}
          onClick={() => setEdit(true)}
        />
        <MCell label="Lease length" value={lengthLabel(c.leaseS)} onClick={() => setEdit(true)} />
        <MCell
          label="Ask each time"
          right={
            <Toggle
              on={c.askEachTime}
              label="Ask each time"
              onChange={(v) => void saveScope({ askEachTime: v })}
            />
          }
        />
      </Grp>
      {edit && (
        <ScopeSheet
          c={c}
          onClose={() => setEdit(false)}
          onSaved={() => {
            setEdit(false);
            onChanged();
          }}
        />
      )}
    </div>
  );
}
