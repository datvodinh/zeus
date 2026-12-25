import { Row, Rows } from "@app/ui";
import { useState } from "react";
import { SignInSheet } from "../../components/agents/signin/SignInSheet.tsx";
import { signsIn } from "../../components/agents/signin/ways.ts";
import { planOf } from "../../components/agents/signs.ts";
import type { AgentVm } from "./agents.ts";

export function SignedInOn({ a }: { a: AgentVm }) {
  const [signing, setSigning] = useState("");
  const machine = a.on.find((m) => m.id === signing);
  return (
    <Rows head={a.out ? "Sign in on" : "Signed in on"} testId="agent-signed-in">
      {a.on.map((m) =>
        m.sign?.state === "no" && signsIn(a.harness) ? (
          <Row
            key={m.id}
            label={m.name}
            right={<span className="btn s">Sign In</span>}
            onClick={() => setSigning(m.id)}
            testId="agent-sign-in"
          />
        ) : (
          <Row key={m.id} label={m.name} value={m.sign ? planOf(m.sign) : ""} testId="agent-machine" />
        ),
      )}
      {machine && <SignInSheet harness={a.harness} machine={machine} onClose={() => setSigning("")} />}
    </Rows>
  );
}
