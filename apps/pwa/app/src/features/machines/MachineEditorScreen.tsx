import { Page } from "../../components/chrome/Page.tsx";
import { EditorFrame } from "../../components/editor/EditorFrame.tsx";
import { useView } from "../../hooks/useClient.ts";
import { backTo } from "../../lib/router.ts";
import { machinePath } from "../../lib/window/desktop.ts";

export function MachineEditorScreen({ id }: { id: string }) {
  const name = useView(["fleet"], (c) => c.core.fleet().machines.find((m) => m.id === id)?.name);
  return (
    <Page
      kind="free"
      className="in-editor"
      title={name ?? "Machine"}
      sub="VS Code"
      capsule
      back={backTo(machinePath(id))}
    >
      <EditorFrame key={id} machine={id} />
    </Page>
  );
}
