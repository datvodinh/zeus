import type { MachineSignIn } from "@app/protocol";
import { Button, Sheet } from "@app/ui";
import { useState } from "react";
import { harnessName, loginSite, planName } from "../../../lib/names.ts";
import { WaitLine } from "../../chrome/WaitLine.tsx";
import { Command } from "../../form/Command.tsx";
import { Face } from "../../glass/index.ts";
import { SignInCode } from "./SignInCode.tsx";
import { useSignIn } from "./useSignIn.ts";
import { commands, keys } from "./ways.ts";

export function SignInSheet({
  harness,
  machine,
  onClose,
}: {
  harness: string;
  machine: { id: string; name: string; sign: MachineSignIn | undefined };
  onClose: () => void;
}) {
  const { step, login, refused, retry } = useSignIn(harness, machine.id, machine.sign);
  const [opened, setOpened] = useState("");
  const site = loginSite(harness);
  const open = () => {
    if (!login) return;
    void navigator.clipboard.writeText(login.code);
    setOpened(login.code);
    window.open(login.url, "_blank", "noopener");
  };
  const waits = step === "asking" || step === "code";
  return (
    <Sheet
      title={`Sign In to ${harnessName[harness] ?? harness}`}
      onClose={onClose}
      noClose={step === "done"}
      done={step === "command" ? "Done" : undefined}
      width={420}
      testId="sign-in-sheet"
      foot={
        waits ? (
          <>
            <WaitLine testId="sign-in-waiting">
              {step === "code" ? `Waiting for ${site}` : `Getting a code from ${machine.name}`}
            </WaitLine>
            <Button main wide disabled={!login} onClick={open} testId="sign-in-open">
              {login && login.code === opened ? "Open Again" : "Copy Code and Open"}
            </Button>
          </>
        ) : step === "done" ? (
          <Button main wide onClick={onClose} testId="sign-in-finished">
            Done
          </Button>
        ) : refused ? (
          <Button main wide onClick={retry} testId="sign-in-again">
            Try Again
          </Button>
        ) : undefined
      }
    >
      <div key={waits ? "code" : step} className="stepin">
        {waits ? (
          <SignInCode login={login} />
        ) : step === "done" ? (
          <div className="told-by" data-testid="sign-in-done">
            <Face mood="done" size={128} large />
            <b className="t-name">
              {["Signed in to", site, planName(machine.sign?.plan ?? "")].filter(Boolean).join(" ")}
            </b>
            <span className="t-sub t2">On {machine.name}</span>
          </div>
        ) : (
          <ByHand harness={harness} machine={machine.name} refused={refused} />
        )}
      </div>
    </Sheet>
  );
}

function ByHand({ harness, machine, refused }: { harness: string; machine: string; refused: string }) {
  const command = commands[harness];
  const words = command ? `Run this on ${machine}.` : `Set this where the daemon of ${machine} runs.`;
  return (
    <>
      {refused && (
        <p className="lead t-sub red" role="alert" data-testid="sign-in-refused">
          {refused}
        </p>
      )}
      <p className="lead t-sub t2">{words} It shows here within a minute.</p>
      <Command text={command ?? `${keys[harness]}=`} copy testId="sign-in-command" />
    </>
  );
}
