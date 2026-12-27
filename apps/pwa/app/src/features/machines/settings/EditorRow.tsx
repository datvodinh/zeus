import type { Machine } from "@app/protocol";
import { Row } from "@app/ui";
import { useState } from "react";
import { PasskeySheet } from "../../../components/form/PasskeySheet.tsx";
import { Popup } from "../../../components/form/Popup.tsx";
import { InstallEditorSheet, ServerEditorSheet } from "./EditorSheets.tsx";
import { SettingCell } from "./SettingCell.tsx";
import { editorName, standing, values } from "./settingRow.ts";
import type { Change } from "./WorkerSettings.tsx";

const testId = "setting-editor";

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
  const installs = m.settings?.installs ?? [];
  const mine = row !== "locked" && row !== "local";

  if (mine && !m.settings?.editorAddress)
    return (
      <>
        <Row
          label="Editor"
          value="Not set up on the server"
          go
          onClick={() => setHelp("server")}
          testId={testId}
        />
        {help === "server" && <ServerEditorSheet onClose={() => setHelp("")} />}
      </>
    );
  if (mine && found.length === 0 && installs.length === 0 && now === "off")
    return (
      <>
        <Row label="Editor" value="Not installed" go onClick={() => setHelp("install")} testId={testId} />
        {help === "install" && (
          <InstallEditorSheet name={m.name} windows={m.os === "windows"} onClose={() => setHelp("")} />
        )}
      </>
    );
  const offered = [...found, ...installs];
  const names = ["off", ...offered, ...(now === "off" || offered.includes(now) ? [] : [now])];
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
            label={row === "applying" ? "Editor, on its way" : "Editor"}
            value={now}
            options={names.map((n) => ({
              value: n,
              label: installs.includes(n) && n !== now ? `Install ${editorName(n)}` : editorName(n),
              disabled: n !== "off" && !offered.includes(n),
            }))}
            onChange={(n) => (n === "off" ? set({ editor: n }) : setAsking(n))}
            testId="setting-editor-pick"
          />
        }
      />
      {asking && (
        <PasskeySheet
          title={m.name}
          question={
            installs.includes(asking)
              ? `Install ${editorName(asking)} and turn it on?`
              : "Turn on the editor?"
          }
          testId="editor-on"
          send={() => send({ editor: asking })}
          onClose={() => setAsking("")}
        >
          {asking === "vscode" && (
            <p className="lead t-sub t2">You accept Microsoft’s license for the VS Code server.</p>
          )}
        </PasskeySheet>
      )}
    </>
  );
}
