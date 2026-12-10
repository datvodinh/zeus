import type { SetupCodeVm } from "@app/client";
import { StatusMark } from "@app/ui";
import type { PairCode } from "../../hooks/usePairCode.ts";
import { systemName } from "../../lib/names.ts";
import { Grp } from "../form/Grp.tsx";
import { MCell } from "../form/MCell.tsx";
import { PairCommand } from "./PairCommand.tsx";
import { failureCopy, type PairStage } from "./pairStage.ts";

type Mark = "check" | "spinner" | "idle";

function Steps({ rows }: { rows: [Mark, string][] }) {
  return (
    <Grp testId="pair-steps">
      {rows.map(([mark, label]) => (
        <MCell
          key={label}
          label={
            <span className="row" style={{ gap: 10 }}>
              <StatusMark kind={mark} />
              {label}
            </span>
          }
        />
      ))}
    </Grp>
  );
}

/** The command, how long it works, and the notice that it replaced one that ran out. */
export function PairWaiting({ pair, stage }: { pair: PairCode; stage: PairStage }) {
  const host = /https?:\/\/[^/\s]+/.exec(pair.command)?.[0] ?? location.origin;
  return (
    <div className="col" style={{ gap: 12 }}>
      {pair.expired && (
        <p className="pairnote err" data-testid="pair-expired">
          The command you copied before has expired. Use this one.
        </p>
      )}
      <PairCommand pair={pair} />
      {pair.minutesLeft > 0 && (
        <p className="pairnote" data-testid="pair-time">
          {`This command works once, for ${pair.minutesLeft} more ${pair.minutesLeft === 1 ? "minute" : "minutes"}. It only connects to this broker.`}
        </p>
      )}
      {stage === "nocontact" && (
        <Grp testId="pair-nocontact">
          <MCell label="Did the command print an error? It says what went wrong in the terminal." />
          <MCell
            label={`Can the computer reach ${host.replace(/^https?:\/\//, "")}? Try curl -I ${host} there.`}
          />
          <MCell label="The daemon's log: ~/.local/state/daemon.log" mono />
        </Grp>
      )}
    </div>
  );
}

/** The computer's name and system as the broker heard them, with each step of its pairing ticked. */
export function PairProgress({
  p,
  stage,
  fingerprint,
}: {
  p: SetupCodeVm;
  stage: PairStage;
  fingerprint?: string;
}) {
  const name = p.machineName || "Your computer";
  const rows: [Mark, string][] =
    stage === "joining"
      ? [
          ["check", "Code accepted"],
          ["spinner", `${name} is proving its key`],
          ["idle", "Your approval"],
        ]
      : stage === "approved"
        ? [
            ["check", "Code accepted"],
            ["check", "Approved"],
            ["spinner", `Waiting for ${name} to connect`],
          ]
        : [
            ["check", "Code accepted"],
            ["check", "Approved"],
            ["check", "Online"],
          ];
  return (
    <div className="col" style={{ gap: 22 }} data-testid={`pair-${stage}`}>
      {stage === "online" && <h3 className="pairhead">{name} Is Ready</h3>}
      <Steps rows={rows} />
      <Grp>
        <MCell label="System" value={[systemName(p.os), p.arch].filter(Boolean).join(" · ")} />
        {fingerprint && <MCell label="Fingerprint" value={fingerprint} mono />}
      </Grp>
    </div>
  );
}

/** A pairing that ended: what happened and what to do about it. */
export function PairFailed({ p }: { p: SetupCodeVm }) {
  const copy = failureCopy(p.failure, p.machineName);
  return (
    <div className="col" style={{ gap: 12 }} data-testid="pair-failed" data-failure={p.failure}>
      <h3 className="pairhead">{copy.title}</h3>
      <p className="pairnote">{copy.text}</p>
    </div>
  );
}
