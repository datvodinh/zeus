import type { Machine } from "@app/protocol";
import { cx, Icon, Row, Rows } from "@app/ui";
import { useState } from "react";
import { PasskeySheet } from "../../../components/form/PasskeySheet.tsx";
import type { Change } from "./WorkerSettings.tsx";

const change = (paths: string[]): Change => ({ checkouts: { checkouts: paths.map((path) => ({ path })) } });

export function Checkouts({
  m,
  send,
  set,
}: {
  m: Machine;
  send: (s: Change) => Promise<void>;
  set: (s: Change) => void;
}) {
  const [adding, setAdding] = useState(false);
  const s = m.settings;
  const held = s?.applied?.checkouts?.checkouts;
  if (!s || !held) return null;
  if (s.locked || s.local.includes("checkouts")) {
    if (held.length === 0) return null;
    return (
      <Rows head="Code folders" note="Set on the machine itself." testId="machine-checkouts">
        {held.map((c) => (
          <Row key={c.path} label={c.repo} sub={<span className="mono">{c.path}</span>} testId="checkout" />
        ))}
      </Rows>
    );
  }
  const paths = (s.chosen?.checkouts?.checkouts ?? []).map((c) => c.path);
  return (
    <Rows head="Code folders" testId="machine-checkouts">
      {paths.map((path) => {
        const repo = held.find((c) => c.path === path)?.repo;
        const why = s.errors[`checkouts:${path}`];
        const waits = !repo && !why;
        return (
          <Row
            key={path}
            label={repo ?? path}
            sub={
              repo ? (
                <span className="mono">{path}</span>
              ) : why ? (
                <span className="red in-full">{why}</span>
              ) : (
                !m.online && "When it is back online"
              )
            }
            className={cx("k-word", waits && m.online && "going")}
            right={
              <button
                type="button"
                className="ib press"
                aria-label={`Remove ${repo ?? path}`}
                onClick={() => set(change(paths.filter((p) => p !== path)))}
              >
                <Icon name="x" size={14} />
              </button>
            }
            testId="checkout"
          />
        );
      })}
      <Row label="Add a Folder" onClick={() => setAdding(true)} testId="checkout-add" />
      {adding && (
        <AddCheckout
          name={m.name}
          send={(path) => send(change([...paths.filter((p) => p !== path), path]))}
          onClose={() => setAdding(false)}
        />
      )}
    </Rows>
  );
}

function AddCheckout({
  name,
  send,
  onClose,
}: {
  name: string;
  send: (path: string) => Promise<void>;
  onClose: () => void;
}) {
  const [text, setText] = useState("");
  const path = text.trim().replace(/(?<=.)[\\/]+$/, "");
  return (
    <PasskeySheet
      title={name}
      question="Let agents work in a folder here?"
      testId="checkout"
      ready={path !== ""}
      send={() => send(path)}
      onClose={onClose}
    >
      <input
        className="field mono"
        aria-label={`Folder on ${name}`}
        placeholder="/home/me/src/web"
        autoComplete="off"
        autoCapitalize="none"
        spellCheck={false}
        value={text}
        onChange={(e) => setText(e.target.value)}
        autoFocus
        data-testid="checkout-path"
      />
      <p className="note">The top folder of a git repository. Sandboxed scripts can read it too.</p>
    </PasskeySheet>
  );
}
