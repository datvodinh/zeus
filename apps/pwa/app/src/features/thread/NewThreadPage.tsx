import { Composer, useDesk } from "@app/ui";
import { useState } from "react";
import { Dock } from "../../components/chrome/Dock.tsx";
import { Page } from "../../components/chrome/Page.tsx";
import { ModelCapsule } from "../../components/form/ModelChoice.tsx";
import { Pill } from "../../components/form/Pill.tsx";
import { Face } from "../../components/glass/index.ts";
import { openMenu, toggles } from "../../components/menu/menu.ts";
import { useClient } from "../../hooks/useClient.ts";
import { useLook } from "../../hooks/useLook.ts";
import { pickHarnesses } from "../../lib/names.ts";
import { navigate } from "../../lib/router.ts";
import { takeSeed } from "../../lib/threadSeed.ts";
import { toast } from "../../lib/toast.ts";
import { anyMachine, useComputers } from "./useComputers.ts";

export function NewThreadPage({ project }: { project: string }) {
  const c = useClient();
  const wide = useDesk();
  const look = useLook(project);
  const [seed] = useState(takeSeed);
  const [words, setWords] = useState(seed.words);
  const [on, setOn] = useState("");
  const [pick, setPick] = useState({ harness: "", model: "" });
  const send = async (goal: string) => {
    try {
      const d = await c.call(
        "threadSpawn",
        {
          project,
          goal,
          ...pick,
          ...(seed.from && { fromThread: seed.from }),
          ...(on && { needs: { prefer: [on] } }),
        },
        "threadDetail",
      );
      navigate(`/t/${d.thread?.id ?? ""}`, true);
    } catch (e) {
      toast((e as Error).message);
      throw e;
    }
  };
  return (
    <Page
      kind="free"
      back={`/p/${project}/threads`}
      backLabel="Threads"
      title={wide ? "New Thread" : "New thread"}
      face={wide ? undefined : look}
      titleTestId="thread-capsule"
      testId="new-thread-page"
      dock={
        <Dock>
          <Composer
            className="fresh"
            placeholder="What should it do?"
            text={words}
            onText={setWords}
            onSend={send}
            autoFocus
            accessory={
              <span className="pills">
                <MachinePill on={on} onPick={setOn} />
                <ModelCapsule
                  {...pick}
                  agents={pickHarnesses}
                  onPick={(harness, model) => {
                    setPick({ harness, model });
                    return Promise.resolve();
                  }}
                />
              </span>
            }
          />
        </Dock>
      }
    >
      {wide && (
        <div className="center" style={{ bottom: 120 }}>
          <Face look={look} mood="hello" size={96} whole />
        </div>
      )}
    </Page>
  );
}

function MachinePill({ on, onPick }: { on: string; onPick: (name: string) => void }) {
  const computers = useComputers();
  return (
    <Pill
      label={`Machine: ${on || anyMachine}`}
      onClick={(e) => {
        const from = e.currentTarget;
        if (!toggles(from)) return;
        openMenu({
          from,
          label: "Machine",
          testId: "machine-menu",
          items: ["", ...computers].map((name) => ({
            label: name || anyMachine,
            on: name === on,
            onSelect: () => onPick(name),
          })),
        });
      }}
      testId="machine-pill"
    >
      {on || anyMachine}
    </Pill>
  );
}
