import { Row, Rows } from "@app/ui";
import { useState } from "react";
import { SignInSheet, signsIn } from "../../components/agents/SignInSheet.tsx";
import { planOf } from "../../components/agents/signs.ts";
import type { AgentVm } from "./agents.ts";

export function SignedInOn({ a }: { a: AgentVm }) {
  const [machine, setMachine] = useState("");
  return (
    <Rows head={a.out ? "Sign in on" : "Signed in on"} testId="agent-signed-in">
      {a.on.map((m) =>
        m.sign?.state === "no" && signsIn(a.harness) ? (
          <Row
            key={m.id}
            label={m.name}
            right={<span className="btn s">Sign In</span>}
            onClick={() => setMachine(m.name)}
            testId="agent-sign-in"
          />
        ) : (
          <Row key={m.id} label={m.name} value={m.sign ? planOf(m.sign) : ""} testId="agent-machine" />
        ),
      )}
      {machine && <SignInSheet harness={a.harness} machine={machine} onClose={() => setMachine("")} />}
    </Rows>
  );
}
