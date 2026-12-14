import { Icon } from "@app/ui";
import { Field } from "../form/Field.tsx";

/** One value of a connection as it is edited: its variable, and the value (empty keeps a stored one). */
export interface ValueRow {
  key: string;
  value: string;
  /** The last characters of the value stored now, for a row that has one. */
  hint?: string;
}

/** A variable name: capitals, digits and _, not starting with a digit. */
export const keyOk = (k: string) => /^[A-Z_][A-Z0-9_]{0,63}$/.test(k);

/** The hosts typed in one field, split on spaces and commas, lower case. */
export const hostsOf = (s: string) =>
  s
    .split(/[\s,]+/)
    .map((h) => h.trim().toLowerCase())
    .filter(Boolean);

/** Whether the fields make a connection the broker takes: a description and each row a variable with a value. */
export const connectionReady = (description: string, rows: ValueRow[]) =>
  description.trim() !== "" &&
  rows.length > 0 &&
  rows.every((r) => keyOk(r.key.trim()) && (r.value.trim() !== "" || r.hint !== undefined));

/** A connection's description, its values and, optionally, its hosts. Agents read the description, so it is never
 * a secret; each value reaches a run as its own variable. */
export function ConnectionFields({
  description,
  setDescription,
  rows,
  setRows,
  hosts,
  setHosts,
}: {
  description: string;
  setDescription: (d: string) => void;
  rows: ValueRow[];
  setRows: (r: ValueRow[]) => void;
  hosts: string;
  setHosts: (h: string) => void;
}) {
  const put = (i: number, patch: Partial<ValueRow>) =>
    setRows(rows.map((r, j) => (j === i ? { ...r, ...patch } : r)));
  return (
    <>
      <Field label="What it is for">
        <textarea
          className="field-in"
          style={{ height: 76, padding: 10 }}
          aria-label="What it is for"
          placeholder="Stripe, the shop's payment provider: refunds and test charges, in test mode only."
          value={description}
          onChange={(e) => setDescription(e.target.value)}
          data-testid="conn-description"
        />
      </Field>
      <p className="l2" style={{ fontSize: 12, margin: 0 }}>
        Agents read this to work out how to connect. Never put a secret in it.
      </p>
      <div className="col" style={{ gap: 8 }} data-testid="conn-values">
        {rows.map((r, i) => (
          // The row's place is its identity while it is edited: keys change as you type.
          // biome-ignore lint/suspicious/noArrayIndexKey: rows have no id of their own until saved
          <div className="row" style={{ gap: 8 }} key={i} data-testid="conn-value">
            <input
              className="field-in mono"
              style={{ width: 200 }}
              aria-label="Variable"
              autoComplete="off"
              placeholder="STRIPE_API_KEY"
              value={r.key}
              onChange={(e) => put(i, { key: e.target.value.toUpperCase() })}
              data-testid="conn-key"
            />
            <input
              className="field-in mono"
              style={{ flex: 1, minWidth: 0 }}
              type="password"
              autoComplete="new-password"
              aria-label={`Value of ${r.key || "the variable"}`}
              placeholder={r.hint !== undefined ? `Kept${r.hint ? ` (••••${r.hint})` : ""}` : "Value"}
              value={r.value}
              onChange={(e) => put(i, { value: e.target.value })}
              data-testid="conn-secret"
            />
            <button
              type="button"
              aria-label={`Remove ${r.key || "this value"}`}
              onClick={() => setRows(rows.filter((_, j) => j !== i))}
              style={{ color: "var(--l2)" }}
            >
              <Icon name="x" size="xs" />
            </button>
          </div>
        ))}
        {rows.some((r) => r.key.trim() && !keyOk(r.key.trim())) && (
          <p className="err">A variable is capitals, digits and _, like STRIPE_API_KEY.</p>
        )}
        <button
          type="button"
          className="mbtn"
          style={{ alignSelf: "flex-start" }}
          onClick={() => setRows([...rows, { key: "", value: "" }])}
          data-testid="conn-add-value"
        >
          Add a Value
        </button>
      </div>
      <Field label="Where it is used (optional)">
        <input
          className="field-in mono"
          aria-label="Where it is used (optional)"
          autoComplete="off"
          placeholder="api.stripe.com"
          value={hosts}
          onChange={(e) => setHosts(e.target.value)}
          data-testid="conn-hosts"
        />
      </Field>
      <p className="l2" style={{ fontSize: 12, margin: 0 }}>
        The hosts agents call with it. Once it is allowed in a thread, runs reach them without asking.
      </p>
    </>
  );
}
