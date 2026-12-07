import { Back } from "../../components/chrome/Back.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { EditorFrame } from "../../components/editor/EditorFrame.tsx";
import { useView } from "../../hooks/useClient.ts";

/** Open VS Code on a worker: the editor fills the page, on the worker's work folder. */
export function MachineEditorScreen({ id }: { id: string }) {
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const m = fleet.machines.find((x) => x.id === id);
  return (
    <div className="edpage">
      <Tbar title={m?.name ?? "Machine"} sub="VS Code" left={<Back to={`/machines/${id}`} />} />
      <EditorFrame key={id} machine={id} />
    </div>
  );
}
