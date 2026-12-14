import { useState } from "react";
import { Back } from "../../components/chrome/Back.tsx";
import { Gb } from "../../components/chrome/Gb.tsx";
import { Mg } from "../../components/chrome/Mg.tsx";
import { SearchField } from "../../components/chrome/SearchField.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { AddConnectionSheet } from "../../components/connections/AddConnectionSheet.tsx";
import { Mochi } from "../../components/mochi/Mochi.tsx";
import { useLoad } from "../../hooks/useClient.ts";
import { usePress } from "../../hooks/usePress.ts";
import { useWide } from "../../hooks/useWide.ts";
import { navigate } from "../../lib/router.ts";
import { ConnectionDetail } from "./ConnectionDetail.tsx";
import { allowedLine, connectionsOf, firstLine } from "./words.ts";

const oneLine = { overflow: "hidden", whiteSpace: "nowrap", textOverflow: "ellipsis" } as const;

const pageOf = (name: string) => `/machines/connections/${encodeURIComponent(name)}`;

// Connections: each outside system, what it is for and where it is allowed; its page, and Add Connection.
export function ConnectionsScreen({ sel, adding = 0 }: { sel?: string; adding?: number }) {
  const conns = useLoad((c) => c.call("credentialList", {}, "credentials"), [sel]);
  const [q, setQ] = useState("");
  const [open, setOpen] = useState(false);
  // The Machines page's plus, outside this page.
  usePress(adding, () => setOpen(true));
  const wide = useWide();
  const all = connectionsOf(conns.data?.credentials ?? []);
  const needle = q.toLowerCase();
  const list = all.filter((c) => `${c.name}\n${c.description}`.toLowerCase().includes(needle));
  const cur = sel ? list.find((c) => c.name === sel) : wide ? list[0] : undefined;
  const add = () => setOpen(true);
  const toolbar = (
    <>
      <Mg
        items={[
          { icon: "plus", label: "Add Connection", show: wide, onClick: add, testId: "add-connection" },
        ]}
      />
      <SearchField value={q} onChange={setQ} />
    </>
  );
  return (
    <>
      <Tbar
        title={!wide && cur ? cur.name : "Connections"}
        left={!wide && <Back to={cur ? "/machines/connections" : "/machines"} />}
        right={
          wide
            ? toolbar
            : !cur && <Gb icon="plus" label="Add Connection" onClick={add} testId="add-connection" />
        }
      />
      {conns.data && all.length === 0 ? (
        <div className="empty-scene" data-testid="connections-empty">
          <Mochi state="idle" size={160} />
          <b>No connections yet</b>
          <p className="l2">
            A connection is an outside system your agents use: what it is for, and its values.
          </p>
          <button type="button" className="mbtn" onClick={add} data-testid="empty-add-connection">
            Add Connection
          </button>
        </div>
      ) : (
        <div className="mcols">
          <div
            className={`mlist ${cur && !wide ? "hide-mob" : ""}`}
            style={{ width: 300 }}
            data-testid="connection-list"
          >
            <div className={wide ? undefined : "mrows"}>
              {list.map((c) => (
                <button
                  type="button"
                  key={c.name}
                  className={`mrow ${cur?.name === c.name ? "on" : ""}`}
                  style={{ alignItems: "center", width: "100%", textAlign: "left" }}
                  onClick={() => navigate(pageOf(c.name))}
                  data-testid="connection-row"
                >
                  <span className="col" style={{ minWidth: 0 }}>
                    <b>{c.name}</b>
                    {c.description && <small style={oneLine}>{firstLine(c.description)}</small>}
                    <small className="l3">{allowedLine(c)}</small>
                  </span>
                </button>
              ))}
            </div>
          </div>
          {cur && (
            <div className={`mdet ${!sel && !wide ? "hide-mob" : ""}`}>
              <ConnectionDetail c={cur} onChanged={conns.reload} />
            </div>
          )}
        </div>
      )}
      {open && (
        <AddConnectionSheet
          onClose={() => setOpen(false)}
          onSaved={(name) => {
            setOpen(false);
            conns.reload();
            navigate(pageOf(name));
          }}
        />
      )}
    </>
  );
}
