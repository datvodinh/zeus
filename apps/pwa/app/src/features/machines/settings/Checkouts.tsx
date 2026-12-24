import type { Machine } from "@app/protocol";
import { Dots } from "@app/ui";
import { useState } from "react";
import { Grp } from "../../../components/form/Grp.tsx";
import { MCell } from "../../../components/form/MCell.tsx";
import { PasskeySheet } from "../../../components/form/PasskeySheet.tsx";
import type { Change } from "./WorkerSettings.tsx";

const change = (paths: string[]): Change => ({ checkouts: { checkouts: paths.map((path) => ({ path })) } });

/** The folders on a worker that threads in their repository work in. Adding one confirms with your passkey, since a
 * sandboxed script sees it too; removing one asks nothing. */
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
  // A daemon that takes other settings and is too old for checkouts says nothing of them.
  if (!s || !held) return null;
  if (s.locked || s.local.includes("checkouts")) {
    if (held.length === 0) return null;
    return (
      <Grp head="Checkouts" testId="machine-checkouts">
        {held.map((c) => (
          <MCell key={c.path} label={c.repo} sub={c.path} value="Set on this computer" />
        ))}
      </Grp>
    );
  }
  const paths = (s.chosen?.checkouts?.checkouts ?? []).map((c) => c.path);
  return (
    <Grp head="Checkouts" testId="machine-checkouts">
      {paths.map((path) => {
        const repo = held.find((c) => c.path === path)?.repo;
        const why = s.errors[`checkouts:${path}`];
        return (
          <MCell
            key={path}
            label={repo ?? path}
            sub={
              repo ? (
                path
              ) : why ? (
                <span className="err" style={{ whiteSpace: "normal" }}>
                  {why}
                </span>
              ) : (
                !m.online && "When it is back online"
              )
            }
            testId="checkout"
            right={
              <span className="v row" style={{ gap: 8 }}>
                {!repo && !why && m.online && <Dots small />}
                <button
                  type="button"
                  className="mbtn dest"
                  aria-label={`Remove ${repo ?? path}`}
                  onClick={() => set(change(paths.filter((p) => p !== path)))}
                >
                  Remove
                </button>
              </span>
            }
          />
        );
      })}
      <MCell label="Add Checkout…" onClick={() => setAdding(true)} testId="checkout-add" />
      {adding && (
        <AddCheckout
          name={m.name}
          send={(path) => send(change([...paths.filter((p) => p !== path), path]))}
          onClose={() => setAdding(false)}
        />
      )}
    </Grp>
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
      title={`Let agents work in a folder on ${name}?`}
      testId="checkout"
      ready={path !== ""}
      send={() => send(path)}
      onClose={onClose}
    >
      <input
        className="field-in mono"
        aria-label={`Folder on ${name}`}
        placeholder="/home/me/src/web"
        value={text}
        onChange={(e) => setText(e.target.value)}
        data-testid="checkout-path"
      />
      <p className="l2">The top folder of a git repository there. Sandboxed scripts can read it too.</p>
    </PasskeySheet>
  );
}
