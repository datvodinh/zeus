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

/**
 * Whether the fields make a connection the broker takes: a description, hosts unless agents may see the values, and
 * each row a variable with a value.
 */
export const connectionReady = (description: string, rows: ValueRow[], hosts: string, plain: boolean) =>
  description.trim() !== "" &&
  (plain || hostsOf(hosts).length > 0) &&
  rows.length > 0 &&
  rows.every((r) => keyOk(r.key.trim()) && (r.value.trim() !== "" || r.hint !== undefined));

/**
 * A connection's description and its values. The description says what outside system it connects to and what for;
 * agents read it, so it is never a secret. Each value reaches a run as its own variable, holding a stand-in: the run's
 * proxy puts the value in only on the way to the hosts named here. Plain: the run gets the values as they are.
 */
export function ConnectionFields({
  description,
  setDescription,
  rows,
  setRows,
  hosts,
  setHosts,
  plain,
  setPlain,
}: {
  description: string;
  setDescription: (d: string) => void;
  rows: ValueRow[];
  setRows: (r: ValueRow[]) => void;
  hosts: string;
  setHosts: (h: string) => void;
  plain: boolean;
  setPlain: (p: boolean) => void;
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
              placeholder="STRIPE_API_KEY"
              value={r.key}
              onChange={(e) => put(i, { key: e.target.value.toUpperCase() })}
              data-testid="conn-key"
            />
            <input
              className="field-in mono"
              style={{ flex: 1, minWidth: 0 }}
              type="password"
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
      {!plain && (
        <>
          <Field label="Where it is used">
            <input
              className="field-in mono"
              aria-label="Where it is used"
              placeholder="api.stripe.com"
              value={hosts}
              onChange={(e) => setHosts(e.target.value)}
              data-testid="conn-hosts"
            />
          </Field>
          <p className="l2" style={{ fontSize: 12, margin: 0 }}>
            Agents get a stand-in for each value. It becomes the value only on the way to these hosts.
          </p>
        </>
      )}
      <label className="row" style={{ gap: 8, fontSize: 13 }}>
        <input
          type="checkbox"
          checked={plain}
          onChange={(e) => setPlain(e.target.checked)}
          data-testid="conn-plain"
        />
        Agents see the values (for a database password or a key that signs requests)
      </label>
    </>
  );
}
