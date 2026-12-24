import { Button, Row, Sheet } from "@app/ui";
import { useState } from "react";
import { InputRow } from "../../components/form/InputRow.tsx";
import { keyOk, type Value } from "./words.ts";

export function ValueSheet({
  keys,
  name,
  onSave,
  onClose,
}: {
  keys: string[];
  name: string;
  onSave: (values: Value[]) => Promise<void>;
  onClose: () => void;
}) {
  const [key, setKey] = useState(name);
  const [value, setValue] = useState("");
  const [err, setErr] = useState("");
  const kept = keys.filter((k) => k !== name).map((k) => ({ key: k, value: "" }));
  const send = async (values: Value[]) => {
    try {
      await onSave(values);
      onClose();
    } catch (e) {
      setErr((e as Error).message);
    }
  };
  const called = key.trim();
  const taken = !name && keys.includes(called);
  const fine = keyOk(called) && !taken && value.trim() !== "";
  const save = () => void send([...kept, { key: called, value: value.trim() }]);
  return (
    <Sheet
      title={name || "New Value"}
      onClose={onClose}
      testId="value-sheet"
      foot={
        <Button main wide disabled={!fine} onClick={save} testId="sheet-primary">
          Save
        </Button>
      }
    >
      <div className="rows">
        {!name && (
          <InputRow
            label="Name"
            value={key}
            mono
            autoFocus
            placeholder="STRIPE_API_KEY"
            onChange={(k) => setKey(k.toUpperCase())}
            testId="conn-key"
          />
        )}
        <InputRow
          label={name ? "New value" : "Value"}
          type="password"
          autoComplete="new-password"
          value={value}
          autoFocus={!!name}
          onChange={setValue}
          onEnter={() => fine && save()}
          testId="conn-secret"
        />
      </div>
      {called !== "" && !keyOk(called) && (
        <p className="red" role="alert">
          A name is capitals, digits and _, like STRIPE_API_KEY.
        </p>
      )}
      {(err || taken) && (
        <p className="red" role="alert">
          {err || `${called} is here already.`}
        </p>
      )}
      {name && kept.length > 0 && (
        <div className="rows">
          <Row label="Remove" danger onClick={() => void send(kept)} testId="conn-remove-value" />
        </div>
      )}
    </Sheet>
  );
}
