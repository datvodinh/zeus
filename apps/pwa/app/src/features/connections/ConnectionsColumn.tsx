import { IconButton } from "@app/ui";
import { useState } from "react";
import { SearchField } from "../../components/chrome/SearchField.tsx";
import { SideItem } from "../../components/list/SideItem.tsx";
import { SideList } from "../../components/list/SideList.tsx";
import { useConnections } from "../../hooks/useConnections.ts";
import { navigate } from "../../lib/router.ts";
import { arrowKeys } from "../../lib/window/arrowKeys.ts";
import { AddKey } from "./AddKey.tsx";
import { firstLine, keyPath, MANY, matching } from "./words.ts";

/** Every key, in the place of the projects. The open one fills the page beside (`ConnectionsDesk`). */
export function ConnectionsColumn({ name }: { name?: string }) {
  const { list } = useConnections();
  const [q, setQ] = useState("");
  const [adding, setAdding] = useState(false);
  const shown = name ?? list[0]?.name;
  return (
    <>
      <SideList
        title="Keys"
        stands
        onKeyDown={arrowKeys}
        testId="connection-list"
        right={
          <IconButton
            icon="plus"
            label="Add a Key"
            size={18}
            weight={2}
            onClick={() => setAdding(true)}
            testId="add-connection"
          />
        }
      >
        {list.length > MANY && <SearchField value={q} onChange={setQ} />}
        {matching(list, q).map((c) => (
          <SideItem
            key={c.name}
            title={c.name}
            line={c.hosts.join(", ") || firstLine(c.description)}
            on={c.name === shown}
            onClick={() => navigate(keyPath(c.name))}
            testId="connection-row"
          />
        ))}
      </SideList>
      {adding && <AddKey onClose={() => setAdding(false)} />}
    </>
  );
}
