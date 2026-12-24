import { useEffect, useRef, useState } from "react";
import { AddMachineSheet } from "../features/machines/index.ts";
import { NewProject } from "../features/new-project/index.ts";
import { AddPasskeyStep, FirstAgent, FirstMachine } from "../features/onboarding/index.ts";
import { useAuth } from "../hooks/useAuth.ts";
import { useView } from "../hooks/useClient.ts";

type Step = "passkey" | "machine" | "agents" | "project";

export function FirstSteps({ onDone }: { onDone: (project?: string) => void }) {
  const { auth, refresh } = useAuth();
  const joined = useView(["fleet"], (c) => c.core.fleet().machines.some((m) => m.status === "approved"));
  const [step, setStep] = useState<Step>(auth.passkeys === 0 && !auth.recoveryCodes ? "passkey" : "machine");
  const [adding, setAdding] = useState(false);
  const moved = useRef(false);
  useEffect(() => {
    if (!joined || adding || moved.current || step !== "machine") return;
    moved.current = true;
    setStep("agents");
  }, [joined, adding, step]);
  if (step === "passkey")
    return <AddPasskeyStep onDone={() => void refresh().then(() => setStep("machine"))} />;
  if (step === "machine")
    return (
      <>
        <FirstMachine
          joined={joined}
          onAdd={() => {
            moved.current = false;
            setAdding(true);
          }}
          onNext={() => setStep("agents")}
          onSkip={() => onDone()}
        />
        {adding && <AddMachineSheet onClose={() => setAdding(false)} />}
      </>
    );
  return (
    <>
      <FirstAgent
        onBack={() => {
          moved.current = true;
          setStep("machine");
        }}
        onContinue={() => setStep("project")}
      />
      {step === "project" && (
        <NewProject
          later
          onCreated={(id) => onDone(id)}
          onClose={() => onDone()}
          onAddMachine={() => {
            moved.current = true;
            setStep("machine");
          }}
        />
      )}
    </>
  );
}
