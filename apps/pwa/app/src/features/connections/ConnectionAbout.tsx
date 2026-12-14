import type { CredentialInfo } from "@app/protocol";
import { Sheet } from "@app/ui";
import { useState } from "react";
import {
  ConnectionFields,
  connectionReady,
  hostsOf,
  type ValueRow,
} from "../../components/connections/ConnectionFields.tsx";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { SheetFoot } from "../../components/form/SheetFoot.tsx";
import { useClient } from "../../hooks/useClient.ts";
import { toast } from "../../lib/toast.ts";

/** What a connection is for, the variables its values reach a run as and where it is used. Never a value. */
export function ConnectionAbout({
  c,
  editing,
  setEditing,
  onChanged,
}: {
  c: CredentialInfo;
  editing: boolean;
  setEditing: (v: boolean) => void;
  onChanged: () => void;
}) {
  return (
    <>
      <div data-testid="conn-about">
        <div className="mh">What it is for</div>
        <p style={{ margin: 0, whiteSpace: "pre-wrap", lineHeight: 1.45 }}>{c.description}</p>
      </div>
      <Grp head="Values" testId="conn-keys">
        {c.keys.map((k) => (
          <MCell
            key={k.key}
            label={k.key}
            value={k.hint ? `••••${k.hint}` : "••••"}
            mono
            testId="conn-key-row"
          />
        ))}
      </Grp>
      {c.hosts.length > 0 && (
        <Grp head="Where it is used" testId="conn-where">
          {c.hosts.map((h) => (
            <MCell key={h} label={h} mono />
          ))}
        </Grp>
      )}
      {editing && (
        <EditConnection
          c={c}
          onClose={() => setEditing(false)}
          onSaved={() => {
            setEditing(false);
            onChanged();
          }}
        />
      )}
    </>
  );
}

/** Change a connection: its description, and its values. A value left empty keeps the stored one. */
function EditConnection({
  c,
  onClose,
  onSaved,
}: {
  c: CredentialInfo;
  onClose: () => void;
  onSaved: () => void;
}) {
  const cl = useClient();
  const [description, setDescription] = useState(c.description);
  const [rows, setRows] = useState<ValueRow[]>(c.keys.map((k) => ({ key: k.key, value: "", hint: k.hint })));
  const [hosts, setHosts] = useState(c.hosts.join(", "));
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const save = async () => {
    setBusy(true);
    setErr("");
    try {
      await cl.request("credentialSet", {
        kind: c.kind,
        name: c.name,
        provider: c.provider,
        value: "",
        expiresMs: 0n,
        machines: c.machines,
        description: description.trim(),
        // A row you added has no hint: it needs its value. A kept row with an empty value keeps the stored one.
        values: rows.map((r) => ({ key: r.key.trim(), value: r.value.trim() })),
        hosts: hostsOf(hosts),
      });
      toast("Connection saved");
      onSaved();
    } catch (e) {
      setErr((e as Error).message);
    } finally {
      setBusy(false);
    }
  };
  return (
    <Sheet title={c.name} onClose={onClose}>
      <div className="col" style={{ gap: 14 }} data-testid="edit-connection">
        <ConnectionFields
          description={description}
          setDescription={setDescription}
          rows={rows}
          setRows={setRows}
          hosts={hosts}
          setHosts={setHosts}
        />
        {err && <p className="err">{err}</p>}
        <SheetFoot
          back="Cancel"
          onBack={onClose}
          primary="Save"
          busy={busy}
          disabled={!connectionReady(description, rows)}
          onPrimary={() => void save()}
        />
      </div>
    </Sheet>
  );
}
