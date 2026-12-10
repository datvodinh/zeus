import { ContextMenuHost } from "../components/menu/ContextMenu.tsx";
import { FileHost } from "../features/files/index.ts";
import { ForwardHost } from "../feed/actions/ForwardSheet.tsx";

/** What opens over any page: the file viewer, the Forward sheet and the glass menu, on top. */
export function Hosts() {
  return (
    <>
      <FileHost />
      <ForwardHost />
      <ContextMenuHost />
    </>
  );
}
