import { Sheet } from "@app/ui";
import { CommandBox } from "../../../components/form/CommandBox.tsx";

/** What to run on a worker that has no editor the daemon knows. */
export function InstallEditorSheet({
  name,
  windows,
  onClose,
}: {
  name: string;
  windows: boolean;
  onClose: () => void;
}) {
  return (
    <Sheet title={`Install an editor on ${name}`} onClose={onClose} detent="partial">
      <div className="col rsheet" data-testid="editor-install">
        <CommandBox
          command={
            windows
              ? "winget install Microsoft.VisualStudioCode"
              : "curl -fsSL https://code-server.dev/install.sh | sh"
          }
        />
        <p className="l2">
          {windows
            ? "Then sign out of Windows and in again, so the worker finds it."
            : "VS Code and OpenVSCode Server work too. The worker looks for them every hour."}
        </p>
        <button type="button" className="mbtn pri lg" onClick={onClose}>
          Done
        </button>
      </div>
    </Sheet>
  );
}

/** What whoever runs the server does before any worker's editor can open: editors need a host name of their own. */
export function ServerEditorSheet({ onClose }: { onClose: () => void }) {
  return (
    <Sheet title="Set up editors on the server" onClose={onClose} detent="partial">
      <div className="col rsheet" data-testid="editor-server">
        <p className="l2">
          Point a second host name at the server, name it in the server's .env, then restart.
        </p>
        <CommandBox command={`EDITOR_HOST=editor.${location.hostname}`} />
        <CommandBox command="mise run up" />
        <button type="button" className="mbtn pri lg" onClick={onClose}>
          Done
        </button>
      </div>
    </Sheet>
  );
}
