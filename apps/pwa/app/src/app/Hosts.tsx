import { ContextMenuHost } from "../components/menu/ContextMenu.tsx";
import { PipHost } from "../components/pip/PipTile.tsx";
import { ProjectSettingsHost } from "../features/projects/index.ts";
import { ForwardHost } from "../feed/actions/ForwardSheet.tsx";

export function Hosts() {
  return (
    <>
      <PipHost />
      <ProjectSettingsHost />
      <ForwardHost />
      <ContextMenuHost />
    </>
  );
}
