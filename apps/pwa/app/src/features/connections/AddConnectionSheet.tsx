import { Button, IconButton, Row, Rows, Sheet } from "@app/ui";
import { useState } from "react";
import { InputRow } from "../../components/form/InputRow.tsx";
import { MachineToggles, machineWords } from "../../components/machines/MachinesSheet.tsx";
import { useClient } from "../../hooks/useClient.ts";
import { credentials } from "../../hooks/useConnections.ts";
import { hostsOf, keyOk, ready, type Value } from "./words.ts";

export function AddConnectionSheet({
  onClose,
  onSaved,
}: {
  onClose: () => void;
  onSaved: (name: string) => void;
}) {
  const cl = useClient();
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [values, setValues] = useState<Value[]>([{ key: "", value: "" }]);
  const [hosts, setHosts] = useState("");
  const [machines, setMachines] = useState<string[]>([]);
  const [where, setWhere] = useState(false);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const called = name.trim();
  const put = (i: number, patch: Partial<Value>) =>
    setValues(values.map((v, j) => (j === i ? { ...v, ...patch } : v)));
  const save = async () => {
    setBusy(true);
    setErr("");
    try {
      await cl.request("credentialSet", {
        kind: "connection",
        name: called,
        provider: "",
        value: "",
        expiresMs: 0n,
        machines,
        description: description.trim(),
        values: values.map((v) => ({ key: v.key.trim(), value: v.value.trim() })),
        hosts: hostsOf(hosts),
      });
      await credentials.read(cl);
      onSaved(called);
    } catch (e) {
      setErr((e as Error).message);
      setBusy(false);
    }
  };
  if (where)
    return (
      <Sheet title="Machines" onClose={onClose} onBack={() => setWhere(false)} testId="add-credential-sheet">
        <MachineToggles chosen={machines} onChange={setMachines} />
      </Sheet>
    );
  return (
    <Sheet
      title="New Key"
      onClose={onClose}
      width={460}
      testId="add-credential-sheet"
      foot={
        <Button
          main
          wide
          disabled={!called || !ready(description, values) || busy}
          onClick={() => void save()}
          testId="sheet-primary"
        >
          Save
        </Button>
      }
    >
      <div className="rows">
        <InputRow
          label="Name"
          value={name}
          autoFocus
          placeholder="stripe"
          onChange={setName}
          testId="cred-name"
        />
      </div>
      <textarea
        className="field k-words"
        aria-label="What it is for"
        placeholder="What it is for. Agents read this, so no secrets here."
        value={description}
        onChange={(e) => setDescription(e.target.value)}
        data-testid="conn-description"
      />
      <Rows head="Values" testId="conn-values">
        {values.map((v, i) => (
          <div key={i} className="k-value" data-testid="conn-value">
            <input
              className="mono"
              aria-label="Name of the value"
              autoComplete="off"
              spellCheck={false}
              placeholder="STRIPE_API_KEY"
              value={v.key}
              onChange={(e) => put(i, { key: e.target.value.toUpperCase() })}
              data-testid="conn-key"
            />
            <input
              className="mono"
              type="password"
              autoComplete="new-password"
              aria-label={`Value of ${v.key || "it"}`}
              placeholder="Value"
              value={v.value}
              onChange={(e) => put(i, { value: e.target.value })}
              data-testid="conn-secret"
            />
            {values.length > 1 && (
              <IconButton
                icon="x"
                label={`Remove ${v.key || "this value"}`}
                size={14}
                onClick={() => setValues(values.filter((_, j) => j !== i))}
              />
            )}
          </div>
        ))}
        <Row
          label="Add a Value"
          onClick={() => setValues([...values, { key: "", value: "" }])}
          testId="conn-add-value"
        />
      </Rows>
      {values.some((v) => v.key.trim() && !keyOk(v.key.trim())) && (
        <p className="red" role="alert">
          A name is capitals, digits and _, like STRIPE_API_KEY.
        </p>
      )}
      <div className="rows">
        <InputRow
          label="Websites that get it"
          value={hosts}
          mono
          placeholder="api.stripe.com"
          onChange={setHosts}
          testId="conn-hosts"
        />
        <Row
          label="Machines"
          value={machineWords(machines)}
          go
          onClick={() => setWhere(true)}
          testId="conn-machines"
        />
      </div>
      {err && (
        <p className="red" role="alert">
          {err}
        </p>
      )}
    </Sheet>
  );
}
