import { Sheet } from "@app/ui";
import { Command } from "../../../components/form/Command.tsx";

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
    <Sheet title="Install an Editor" onClose={onClose} width={460} testId="editor-install">
      <p className="lead t-sub t2">Run this on {name}. It shows here within the hour.</p>
      <Command
        text={
          windows
            ? "winget install Microsoft.VisualStudioCode"
            : "curl -fsSL https://code-server.dev/install.sh | sh"
        }
        copy
      />
      <p className="lead t-sub t2">
        {windows
          ? "Then sign out of Windows and in again, so the machine finds it."
          : "VS Code and OpenVSCode Server work too."}
      </p>
    </Sheet>
  );
}

export function ServerEditorSheet({ onClose }: { onClose: () => void }) {
  return (
    <Sheet title="Editors on the Server" onClose={onClose} width={460} testId="editor-server">
      <p className="lead t-sub t2">
        Point a second host name at the server and name it in the server’s .env.
      </p>
      <Command text={`EDITOR_HOST=editor.${location.hostname}`} copy />
      <p className="lead t-sub t2">Then restart it.</p>
      <Command text="mise run up" copy />
    </Sheet>
  );
}
