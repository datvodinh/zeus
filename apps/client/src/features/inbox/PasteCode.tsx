import { useState } from "react";
import { useClient } from "../../hooks/useClient.ts";

/** The code a sign-in page showed, pasted back into that sign-in. */
export function PasteCode({ id }: { id: string }) {
  const c = useClient();
  const [code, setCode] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const submit = async () => {
    setBusy(true);
    setErr("");
    try {
      await c.request("loginCode", { id, code: code.trim() });
      setCode("");
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  };
  return (
    <form
      style={{ display: "flex", gap: 8, padding: "0 16px 12px" }}
      onSubmit={(e) => {
        e.preventDefault();
        void submit();
      }}
    >
      <input
        className="field-in mono"
        aria-label="Code"
        value={code}
        onChange={(e) => setCode(e.target.value)}
        placeholder="Paste the code"
        autoComplete="off"
        data-testid="login-code"
        style={{ flex: 1 }}
      />
      <button type="submit" className="mbtn pri" disabled={busy || !code.trim()} data-testid="login-connect">
        Connect
      </button>
      {err && <p className="err">{err}</p>}
    </form>
  );
}
