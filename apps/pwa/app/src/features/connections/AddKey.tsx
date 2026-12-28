import { navigate } from "../../lib/router.ts";
import { AddConnectionSheet } from "./AddConnectionSheet.tsx";
import { keyPath } from "./words.ts";

/** The sheet for a new key, which opens the key once it is saved. */
export function AddKey({ onClose }: { onClose: () => void }) {
  return (
    <AddConnectionSheet
      onClose={onClose}
      onSaved={(name) => {
        onClose();
        navigate(keyPath(name));
      }}
    />
  );
}
