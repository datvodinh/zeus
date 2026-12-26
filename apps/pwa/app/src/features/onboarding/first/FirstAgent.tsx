import type { Machine } from "@app/protocol";
import { Button, Icon, IconButton } from "@app/ui";
import { useState } from "react";
import { AgentRow } from "../../../components/agents/AgentRow.tsx";
import { SignInSheet } from "../../../components/agents/signin/SignInSheet.tsx";
import { signsIn } from "../../../components/agents/signin/ways.ts";
import { readyOn, signInOn } from "../../../components/agents/signs.ts";
import { useMachines } from "../../../hooks/machines/useMachines.ts";
import { harnessName, pickHarnesses } from "../../../lib/names.ts";

interface Found {
  harness: string;
  ready?: Machine;
  on?: Machine;
}

function foundOn(machines: Machine[]): Found[] {
  const joined = machines.filter((m) => m.status === "approved");
  return pickHarnesses
    .map((harness) => {
      const has = joined.filter((m) => m.harnesses.includes(harness));
      return { harness, ready: readyOn(has, harness), on: has[0] };
    })
    .filter((f) => f.on)
    .toSorted((a, b) => Number(!!b.ready) - Number(!!a.ready));
}

export function FirstAgent({ onBack, onContinue }: { onBack: () => void; onContinue: () => void }) {
  const { machines, loaded } = useMachines(15000);
  const [signing, setSigning] = useState<{ harness: string; machine: string }>();
  const found = foundOn(machines);
  const at = signing && machines.find((m) => m.id === signing.machine);
  return (
    <main className="intro lists" data-testid="connect">
      <IconButton glass icon="chevL" label="Back" onClick={onBack} className="intro-back" testId="back" />
      <div className="intro-mid">
        <h1 className="t-title">Who does the work?</h1>
        {found.length > 0 && (
          <div className="rows">
            {found.map(({ harness, ready, on }) => (
              <AgentRow
                key={harness}
                harness={harness}
                name={harnessName[harness] ?? harness}
                line={ready ? `Found on ${ready.name}` : "Sign in to use it"}
                signIn={!ready && signsIn(harness)}
                right={ready && <Icon name="check" size={21} weight={2.5} />}
                onClick={
                  ready || !signsIn(harness)
                    ? undefined
                    : () => setSigning({ harness, machine: on?.id ?? "" })
                }
                testId={`first-${harness}`}
              />
            ))}
          </div>
        )}
        {loaded && found.length === 0 && (
          <p className="t-body t2" data-testid="connect-how">
            No agent on your machine yet. Install Claude Code or Codex there, and it shows here within a
            minute.
          </p>
        )}
      </div>
      <div className="intro-foot">
        <Button main wide onClick={onContinue} testId="continue">
          Continue
        </Button>
      </div>
      {signing && at && (
        <SignInSheet
          harness={signing.harness}
          machine={{ id: at.id, name: at.name, sign: signInOn(at, signing.harness) }}
          onClose={() => setSigning(undefined)}
        />
      )}
    </main>
  );
}
