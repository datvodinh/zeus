import { Icon, Segmented, Sheet } from "@app/ui";
import { useState } from "react";
import { Back } from "../../components/chrome/Back.tsx";
import { Field } from "../../components/form/Field.tsx";
import { Grp } from "../../components/form/Grp.tsx";
import { PickCell } from "../../components/form/PickCell.tsx";
import { SheetFoot } from "../../components/form/SheetFoot.tsx";
import { useClient } from "../../hooks/useClient.ts";
import { toast } from "../../lib/toast.ts";
import { type Scope, ScopeFields, types } from "./ScopeSheet.tsx";

/** Add a Credential: type and environment, name and value, then who can lease it. */
export function AddCredentialSheet({
  initialKind,
  onClose,
  onSaved,
}: {
  initialKind?: string;
  onClose: () => void;
  onSaved: (key: string) => void;
}) {
  const cl = useClient();
  const [step, setStep] = useState(0);
  const [env, setEnv] = useState(1);
  const [kind, setKind] = useState(initialKind ?? "api_key");
  const [name, setName] = useState("");
  const [value, setValue] = useState("");
  const [user, setUser] = useState("");
  const [show, setShow] = useState(false);
  const [scope, setScope] = useState<Scope>({ machines: [], agents: [], leaseS: 3600, askEachTime: false });
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const envValue = ["dev", "staging", "prod"][env - 1] ?? "dev";
  const save = async () => {
    setBusy(true);
    setErr("");
    try {
      const v = kind === "login" ? `${user}\n${value}` : value;
      await cl.request("credentialSet", {
        kind,
        name: name.trim(),
        env: envValue,
        provider: "",
        value: v,
        expiresMs: 0n,
        ...scope,
      });
      toast("Credential saved");
      onSaved(`${kind}:${name.trim()}:${envValue}`);
    } catch (e) {
      setErr((e as Error).message);
    } finally {
      setBusy(false);
    }
  };
  return (
    <Sheet title="Add a Credential" onClose={onClose} steps={{ count: 3, current: step }}>
      <div className="col" style={{ gap: 14 }} data-testid="add-credential-sheet">
        {step === 0 && (
          <>
            <Field label="Environment">
              <div style={{ width: 300 }}>
                <Segmented
                  options={["Dev", "Staging", "Prod"]}
                  selected={env - 1}
                  onSelect={(i) => setEnv(i + 1)}
                  label="Environment"
                />
              </div>
            </Field>
            <Grp head="Type">
              {types.map((t) => (
                <PickCell
                  key={t.kind}
                  label={
                    <span className="row" style={{ gap: 10 }}>
                      <Icon name={t.icon} size="s" />
                      {t.label}
                    </span>
                  }
                  on={kind === t.kind}
                  onPick={() => setKind(t.kind)}
                  testId={`type-${t.kind}`}
                />
              ))}
            </Grp>
          </>
        )}
        {step === 1 && (
          <>
            <Field label="Name">
              <input
                className="field-in mono"
                aria-label="Name"
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder={
                  kind === "api_key" ? "openrouter/api-key" : kind === "env_var" ? "GITHUB_TOKEN" : ""
                }
                data-testid="cred-name"
                // biome-ignore lint/a11y/noAutofocus: first field of the step
                autoFocus
              />
            </Field>
            {kind === "login" && (
              <Field label="Username">
                <input
                  className="field-in"
                  aria-label="Username"
                  value={user}
                  onChange={(e) => setUser(e.target.value)}
                />
              </Field>
            )}
            <Field
              label={
                kind === "api_key"
                  ? "Key"
                  : kind === "login"
                    ? "Password"
                    : kind === "ssh_key"
                      ? "Private key"
                      : "Value"
              }
            >
              {kind === "ssh_key" ? (
                <textarea
                  className="field-in mono"
                  style={{ height: 120, padding: 10 }}
                  aria-label="Private key"
                  value={value}
                  onChange={(e) => setValue(e.target.value)}
                  data-testid="cred-value"
                />
              ) : (
                <span className="field-in row" style={{ display: "flex", alignItems: "center", gap: 8 }}>
                  <input
                    className="mono"
                    style={{ flex: 1, minWidth: 0 }}
                    type={show ? "text" : "password"}
                    aria-label="Value"
                    value={value}
                    onChange={(e) => setValue(e.target.value)}
                    data-testid="cred-value"
                  />
                  <button
                    type="button"
                    aria-label={show ? "Hide" : "Show"}
                    onClick={() => setShow(!show)}
                    style={{ color: "var(--l2)" }}
                  >
                    <Icon name="eye" size="xs" />
                  </button>
                </span>
              )}
            </Field>
          </>
        )}
        {step === 2 && <ScopeFields scope={scope} set={setScope} />}
        {err && <p className="err">{err}</p>}
        <SheetFoot
          back={step ? "Back" : "Cancel"}
          onBack={() => (step ? setStep(step - 1) : onClose())}
          primary={step === 2 ? "Save Credential" : "Continue"}
          disabled={step === 1 && (!name.trim() || !value.trim())}
          busy={busy}
          onPrimary={() => (step === 2 ? void save() : setStep(step + 1))}
        />
      </div>
    </Sheet>
  );
}
