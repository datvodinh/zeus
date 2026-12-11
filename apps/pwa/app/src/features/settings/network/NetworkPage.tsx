import { NetworkSettingsSchema, type Settings } from "@app/protocol";
import { Toggle } from "@app/ui";
import { create } from "@bufbuild/protobuf";
import { useState } from "react";
import { Grp } from "../../../components/form/Grp.tsx";
import { MCell } from "../../../components/form/MCell.tsx";
import { useClient } from "../../../hooks/useClient.ts";
import { toast } from "../../../lib/toast.ts";

const note = { padding: "6px 16px 0", margin: 0 } as const;

/** Settings > Network: hosts no agent reaches, and "Only Listed Hosts". Every change saves at once. */
export function NetworkPage({ s, reload }: { s: Settings; reload: () => void }) {
  const c = useClient();
  const blocked = s.network?.blocked ?? [];
  const listed = s.network?.onlyListedHosts ?? false;
  const [text, setText] = useState("");
  const [err, setErr] = useState("");
  const save = async (next: { blocked: string[]; onlyListedHosts: boolean }) => {
    await c.request("settingsSet", { ...s, network: create(NetworkSettingsSchema, next) });
    reload();
  };
  const add = async () => {
    const host = text.trim();
    if (!host) return;
    if (blocked.includes(host)) {
      setText("");
      return;
    }
    try {
      await save({ blocked: [...blocked, host], onlyListedHosts: listed });
      setText("");
      setErr("");
    } catch (e) {
      setErr((e as Error).message);
    }
  };
  const quietly = (next: { blocked: string[]; onlyListedHosts: boolean }) =>
    void save(next).catch((e: Error) => toast(e.message));
  return (
    <>
      <Grp head="Blocked hosts" testId="blocked-hosts">
        {blocked.map((h) => (
          <MCell
            key={h}
            mono
            label={h}
            testId="blocked-host"
            right={
              <button
                type="button"
                className="mbtn dest"
                style={{ marginLeft: "auto" }}
                aria-label={`Remove ${h}`}
                onClick={() => quietly({ blocked: blocked.filter((x) => x !== h), onlyListedHosts: listed })}
              >
                Remove
              </button>
            }
          />
        ))}
        <div className="mcell" style={{ gap: 10 }}>
          <input
            className="field-in mono"
            aria-label="Add a Host"
            placeholder="Add a Host: name, address or *.pattern"
            value={text}
            onChange={(e) => {
              setText(e.target.value);
              setErr("");
            }}
            onKeyDown={(e) => {
              if (e.key === "Enter") void add();
            }}
            data-testid="add-host"
          />
          <button
            type="button"
            className="mbtn"
            disabled={!text.trim()}
            onClick={() => void add()}
            data-testid="add-host-save"
          >
            Add
          </button>
        </div>
        {err && (
          <div className="mcell">
            <span className="err" data-testid="add-host-error">
              {err}
            </span>
          </div>
        )}
      </Grp>
      <p className="t-fn l3" style={note}>
        Cloud metadata and link-local addresses are always blocked.
      </p>
      <Grp>
        <MCell
          label={
            <span className="col" style={{ gap: 1 }}>
              <span>Only Listed Hosts</span>
              <span className="t-fn l2" style={{ whiteSpace: "normal" }}>
                Agents then reach only the model providers, code hosts and package registries, and the hosts a
                schedule names.
              </span>
            </span>
          }
          right={
            <Toggle
              on={listed}
              label="Only Listed Hosts"
              onChange={(v) => quietly({ blocked, onlyListedHosts: v })}
            />
          }
          testId="only-listed-hosts"
        />
      </Grp>
      <p className="t-fn l3" style={note}>
        Off by default: agents reach any host but the blocked ones.
      </p>
    </>
  );
}
