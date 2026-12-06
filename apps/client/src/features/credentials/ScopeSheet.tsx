import type { CredentialInfo } from "@app/protocol";
import { Sheet } from "@app/ui";
import { useState } from "react";
import { type Scope, ScopeFields } from "../../components/credentials/ScopeFields.tsx";
import { SheetFoot } from "../../components/form/SheetFoot.tsx";
import { useClient } from "../../hooks/useClient.ts";

export function ScopeSheet({
  c,
  onClose,
  onSaved,
}: {
  c: CredentialInfo;
  onClose: () => void;
  onSaved: () => void;
}) {
  const cl = useClient();
  const [scope, setScope] = useState<Scope>({
    machines: c.machines,
    agents: c.agents,
    leaseS: c.leaseS,
    askEachTime: c.askEachTime,
  });
  return (
    <Sheet title={c.name} onClose={onClose}>
      <ScopeFields scope={scope} set={setScope} />
      <SheetFoot
        onBack={onClose}
        primary="Save"
        onPrimary={async () => {
          await cl.request("credentialSet", {
            kind: c.kind,
            name: c.name,
            env: c.env,
            provider: c.provider,
            value: "",
            expiresMs: 0n,
            ...scope,
            // A connection is saved with its description; no values keeps them all.
            description: c.description,
            values: [],
            // Its hosts, and whether agents see its values, stay as they are.
            hosts: c.hosts,
            plain: c.plain,
          });
          onSaved();
        }}
      />
    </Sheet>
  );
}
