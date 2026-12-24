import type { Machine } from "@app/protocol";
import { useState } from "react";
import { MCell } from "../../../components/form/MCell.tsx";
import { PasskeySheet } from "../../../components/form/PasskeySheet.tsx";
import { Popup } from "../../../components/form/Popup.tsx";
import { InstallEditorSheet, ServerEditorSheet } from "./EditorSheets.tsx";
import { SettingCell } from "./SettingCell.tsx";
import { editorName, standing, values } from "./settingRow.ts";
import type { Change } from "./WorkerSettings.tsx";

/** The editor a worker offers. On is a terminal there, so it confirms with your passkey; off asks nothing. */
export function EditorRow({
  m,
  send,
  set,
}: {
  m: Machine;
  send: (s: Change) => Promise<void>;
  set: (s: Change) => void;
}) {
  const [asking, setAsking] = useState("");
  const [help, setHelp] = useState<"" | "server" | "install">("");
  const { chosen, applied } = values(m, "editor");
  const now = String(chosen || applied);
  const row = standing(m, "editor");
  const found = m.settings?.editors ?? [];
  const mine = row !== "locked" && row !== "local";
  const testId = "setting-editor";

  if (mine && m.os === "windows")
    return <MCell label="Editor" value="Not available on Windows" testId={testId} />;
  if (mine && !m.settings?.editorAddress)
    return (
      <>
        <MCell
          label="Editor"
          value="Not set up on the server"
          onClick={() => setHelp("server")}
          testId={testId}
        />
        {help === "server" && <ServerEditorSheet onClose={() => setHelp("")} />}
      </>
    );
  if (mine && found.length === 0 && now === "off")
    return (
      <>
        <MCell label="Editor" value="Not installed" onClick={() => setHelp("install")} testId={testId} />
        {help === "install" && <InstallEditorSheet name={m.name} onClose={() => setHelp("")} />}
      </>
    );
  // One that you chose and that is gone from there stays in the menu, or the menu would show another as chosen.
  const names = ["off", ...found, ...(now === "off" || found.includes(now) ? [] : [now])];
  return (
    <>
      <SettingCell
        label="Editor"
        standing={row}
        error={m.settings?.errors.editor}
        value={editorName(String(applied))}
        testId={testId}
        control={
          <Popup
            label="Editor"
            value={now}
            options={names.map((n) => ({
              value: n,
              label: editorName(n),
              disabled: n !== "off" && !found.includes(n),
            }))}
            onChange={(n) => (n === "off" ? set({ editor: n }) : setAsking(n))}
            testId="setting-editor-pick"
          />
        }
      />
      {asking && (
        <PasskeySheet
          title={`Turn on the editor on ${m.name}?`}
          testId="editor-on"
          send={() => send({ editor: asking })}
          onClose={() => setAsking("")}
        >
          {asking === "vscode" && (
            <p className="l2">You accept Microsoft's license for the VS Code server.</p>
          )}
        </PasskeySheet>
      )}
    </>
  );
}
