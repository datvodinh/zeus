import { Button, cx, Row } from "@app/ui";
import { useState } from "react";
import { Nothing } from "../../components/chrome/Nothing.tsx";
import { SearchField } from "../../components/chrome/SearchField.tsx";
import { usePress } from "../../hooks/page/usePress.ts";
import { useWideWindow } from "../../hooks/page/useWide.ts";
import { useConnections } from "../../hooks/useConnections.ts";
import { navigate } from "../../lib/router.ts";
import { useOfferFirst } from "../../lib/window/inspector.ts";
import { AddConnectionSheet } from "./AddConnectionSheet.tsx";
import { allowedLine, firstLine } from "./words.ts";

const MANY = 12;

export const pageOf = (name: string) => `/machines/connections/${encodeURIComponent(name)}`;

export function ConnectionsScreen({ addPress = 0, on }: { addPress?: number; on?: string }) {
  const wide = useWideWindow();
  const { list, loaded } = useConnections();
  const [q, setQ] = useState("");
  const [open, setOpen] = useState(false);
  usePress(addPress, () => setOpen(true));
  const [first] = list;
  useOfferFirst("/machines/connections", first && pageOf(first.name));
  const word = q.trim().toLowerCase();
  const shown = list.filter((c) => `${c.name}\n${c.description}`.toLowerCase().includes(word));
  return (
    <>
      {list.length > MANY && (
        <div className="over-list">
          <SearchField value={q} onChange={setQ} />
        </div>
      )}
      {loaded && list.length === 0 && (
        <Nothing words="No connections yet" size={wide ? undefined : 150} testId="connections-empty">
          <Button main onClick={() => setOpen(true)} testId="empty-add-connection">
            Add a Connection
          </Button>
        </Nothing>
      )}
      {shown.length > 0 &&
        (wide ? (
          <div className="table ktable" data-testid="connection-list">
            <div className="thead">
              <span className="grow">Name</span>
              <span className="c3">Allowed in</span>
              <span className="c3">Goes to</span>
            </div>
            <div className="tbody">
              {shown.map((c) => (
                <button
                  key={c.name}
                  type="button"
                  className={cx(c.name === on && "on")}
                  title={firstLine(c.description)}
                  onClick={() => navigate(pageOf(c.name))}
                  data-testid="connection-row"
                >
                  <span className="grow t-strong one">{c.name}</span>
                  <span className="c3 one">{allowedLine(c)}</span>
                  <span className="c3 one mono">{c.hosts.join(", ")}</span>
                </button>
              ))}
            </div>
          </div>
        ) : (
          <div className="over-list">
            <div className="rows" data-testid="connection-list">
              {shown.map((c) => (
                <Row
                  key={c.name}
                  label={c.name}
                  value={allowedLine(c)}
                  go
                  onClick={() => navigate(pageOf(c.name))}
                  testId="connection-row"
                />
              ))}
            </div>
          </div>
        ))}
      {open && (
        <AddConnectionSheet
          onClose={() => setOpen(false)}
          onSaved={(name) => {
            setOpen(false);
            navigate(pageOf(name));
          }}
        />
      )}
    </>
  );
}
