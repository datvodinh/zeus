import { useState } from "react";
import { NavButton } from "../../components/chrome/NavButton.tsx";
import { Page } from "../../components/chrome/Page.tsx";
import { useConnections } from "../../hooks/useConnections.ts";
import { AddKey } from "./AddKey.tsx";
import { ConnectionScreen } from "./ConnectionScreen.tsx";
import { NoKeys } from "./NoKeys.tsx";

/** The key that is open of the list beside the strip, the first one until you pick. */
export function ConnectionsDesk({ name }: { name?: string }) {
  const { list, loaded } = useConnections();
  const [adding, setAdding] = useState(false);
  const add = () => setAdding(true);
  const open = name ?? list[0]?.name;
  if (open) return <ConnectionScreen key={open} name={open} />;
  if (!loaded) return null;
  return (
    <Page
      kind="list"
      title="Keys"
      right={<NavButton icon="plus" label="Add a Key" onClick={add} testId="add-connection" />}
      testId="keys-page"
    >
      <NoKeys onAdd={add} />
      {adding && <AddKey onClose={() => setAdding(false)} />}
    </Page>
  );
}
