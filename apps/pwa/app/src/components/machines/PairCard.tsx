import type { SetupCodeVm } from "@app/client";
import type { PairCode } from "../../hooks/machines/usePairCode.ts";
import { systemName } from "../../lib/names.ts";
import { Face, type Mood } from "../glass/index.ts";
import { PairCommand } from "./PairCommand.tsx";
import { failureCopy, type PairStage } from "./pairStage.ts";

export function PairWaiting({ pair, stage }: { pair: PairCode; stage: PairStage }) {
  const host = /https?:\/\/[^/\s]+/.exec(pair.command)?.[0] ?? location.origin;
  return (
    <>
      <PairCommand pair={pair} />
      {stage === "nocontact" && (
        <ul className="hints t-sub t2" data-testid="pair-nocontact">
          <li>An error in the terminal says what went wrong.</li>
          <li>
            Can the machine reach {host.replace(/^https?:\/\//, "")}? Try <code>{`curl -I ${host}`}</code>{" "}
            there.
          </li>
          <li>
            The daemon writes to <code>~/.local/state/daemon.log</code>
          </li>
        </ul>
      )}
    </>
  );
}

type Going = "joining" | "approved" | "online";

const going: Record<Going, [Mood, (name: string) => string]> = {
  joining: ["search", (name) => `${name} is proving its key`],
  approved: ["work", (name) => `Waiting for ${name} to connect`],
  online: ["done", (name) => `${name} is ready`],
};

export const isGoing = (stage: PairStage): stage is Going => stage in going;

export function PairProgress({ p, stage }: { p: SetupCodeVm; stage: Going }) {
  const [mood, words] = going[stage];
  return (
    <div className="told-by" data-testid={`pair-${stage}`}>
      <Face mood={mood} size={128} large />
      <b className="t-name">{words(p.machineName || "Your machine")}</b>
      <span className="t-sub t2">{[systemName(p.os), p.arch].filter(Boolean).join(", ")}</span>
    </div>
  );
}

export function PairFailed({ p }: { p: SetupCodeVm }) {
  const copy = failureCopy(p.failure, p.machineName);
  return (
    <div className="told-by" data-testid="pair-failed" data-failure={p.failure}>
      <Face mood="error" size={128} large />
      <b className="t-name">{copy.title}</b>
      <span className="t-sub t2">{copy.text}</span>
    </div>
  );
}
