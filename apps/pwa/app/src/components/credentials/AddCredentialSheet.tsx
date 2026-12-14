import { Sheet } from "@app/ui";
import { useState } from "react";
import { useClient } from "../../hooks/useClient.ts";
import { toast } from "../../lib/toast.ts";
import { Field } from "../form/Field.tsx";
import { SheetFoot } from "../form/SheetFoot.tsx";
import { ConnectionFields, connectionReady, hostsOf, type ValueRow } from "./ConnectionFields.tsx";
import { type Scope, ScopeFields } from "./ScopeFields.tsx";

/** Add a Connection: its name, what it is for and its values; then the computers that may use it. */
export function AddCredentialSheet({
  onClose,
  onSaved,
}: {
  onClose: () => void;
  onSaved: (key: string) => void;
}) {
  const cl = useClient();
  const [step, setStep] = useState(0);
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [rows, setRows] = useState<ValueRow[]>([{ key: "", value: "" }]);
  const [hosts, setHosts] = useState("");
  const [plain, setPlain] = useState(false);
  const [scope, setScope] = useState<Scope>({ machines: [] });
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const save = async () => {
    setBusy(true);
    setErr("");
    try {
      await cl.request("credentialSet", {
        kind: "connection",
        name: name.trim(),
        provider: "",
        value: "",
        expiresMs: 0n,
        ...scope,
        description: description.trim(),
        values: rows.map((r) => ({ key: r.key.trim(), value: r.value.trim() })),
        hosts: plain ? [] : hostsOf(hosts),
        plain,
      });
      toast("Connection saved");
      onSaved(`connection:${name.trim()}`);
    } catch (e) {
      setErr((e as Error).message);
    } finally {
      setBusy(false);
    }
  };
  return (
    <Sheet title="Add a Connection" onClose={onClose} steps={{ count: 2, current: step }}>
      <div className="col" style={{ gap: 14 }} data-testid="add-credential-sheet">
        {step === 0 && (
          <>
            <Field label="Name">
              <input
                className="field-in mono"
                aria-label="Name"
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="stripe"
                data-testid="cred-name"
                autoFocus
              />
            </Field>
            <ConnectionFields
              description={description}
              setDescription={setDescription}
              rows={rows}
              setRows={setRows}
              hosts={hosts}
              setHosts={setHosts}
              plain={plain}
              setPlain={setPlain}
            />
          </>
        )}
        {step === 1 && <ScopeFields scope={scope} set={setScope} />}
        {err && <p className="err">{err}</p>}
        <SheetFoot
          back={step ? "Back" : "Cancel"}
          onBack={() => (step ? setStep(0) : onClose())}
          primary={step === 1 ? "Save Connection" : "Continue"}
          disabled={step === 0 && (!name.trim() || !connectionReady(description, rows, hosts, plain))}
          busy={busy}
          onPrimary={() => (step === 1 ? void save() : setStep(1))}
        />
      </div>
    </Sheet>
  );
}
