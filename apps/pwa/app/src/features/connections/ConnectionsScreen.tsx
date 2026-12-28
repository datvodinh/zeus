import { Row } from "@app/ui";
import { useState } from "react";
import { SearchField } from "../../components/chrome/SearchField.tsx";
import { usePress } from "../../hooks/page/usePress.ts";
import { useConnections } from "../../hooks/useConnections.ts";
import { navigate } from "../../lib/router.ts";
import { AddKey } from "./AddKey.tsx";
import { NoKeys } from "./NoKeys.tsx";
import { allowedLine, keyPath, MANY, matching } from "./words.ts";

/** The keys on a phone. On the desk they are the list beside the strip (`ConnectionsColumn`). */
export function ConnectionsScreen({ addPress = 0 }: { addPress?: number }) {
  const { list, loaded } = useConnections();
  const [q, setQ] = useState("");
  const [open, setOpen] = useState(false);
  usePress(addPress, () => setOpen(true));
  const shown = matching(list, q);
  return (
    <>
      {list.length > MANY && (
        <div className="over-list">
          <SearchField value={q} onChange={setQ} />
        </div>
      )}
      {loaded && list.length === 0 && <NoKeys size={150} onAdd={() => setOpen(true)} />}
      {shown.length > 0 && (
        <div className="over-list">
          <div className="rows" data-testid="connection-list">
            {shown.map((c) => (
              <Row
                key={c.name}
                label={c.name}
                value={allowedLine(c)}
                go
                onClick={() => navigate(keyPath(c.name))}
                testId="connection-row"
              />
            ))}
          </div>
        </div>
      )}
      {open && <AddKey onClose={() => setOpen(false)} />}
    </>
  );
}
