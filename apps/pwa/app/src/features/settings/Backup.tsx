import { phrase } from "@app/client";
import { StatusMark } from "@app/ui";
import { useState } from "react";
import { PhraseSheet } from "../../components/backup/PhraseSheet.tsx";
import { Grp } from "../../components/form/Grp.tsx";
import { Mochi } from "../../components/mochi/Mochi.tsx";
import { useBackups } from "../../hooks/useBackups.ts";
import { useClient, useView } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { backupTime } from "../../lib/backup.ts";
import { toast } from "../../lib/toast.ts";

/**
 * Backup: a sealed copy of every project, kept by the broker and opened only by the recovery phrase. Off shows
 * Mochi and one button; on shows each project with its last backup, a new phrase, and turning it off, which
 * deletes the sealed copies. The phrase is made here, shown once and kept nowhere.
 */
export function Backup() {
  const c = useClient();
  const { on, loaded, backups, reload } = useBackups();
  const { projects } = useProjects();
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const [words, setWords] = useState("");
  const [asks, setAsks] = useState<"" | "new" | "off">("");
  // A new phrase: its public half goes to the broker, then the words are shown.
  const make = async () => {
    setAsks("");
    try {
      const made = phrase.make();
      await c.request("backupKeySet", { publicKey: phrase.publicKey(made) });
      setWords(made);
      reload();
    } catch (e) {
      toast((e as Error).message);
    }
  };
  const turnOff = async () => {
    setAsks("");
    try {
      await c.request("backupKeySet", { publicKey: "" });
      reload();
    } catch (e) {
      toast((e as Error).message);
    }
  };
  if (!loaded) return null;
  const sheet = words && <PhraseSheet words={words} onSaved={() => setWords("")} />;
  if (!on)
    return (
      <div
        className="col"
        style={{ alignItems: "center", gap: 12, padding: "48px 0" }}
        data-testid="backup-off"
      >
        <Mochi state="idle" size={150} />
        <div className="l2" style={{ textAlign: "center", fontSize: 19 }}>
          A sealed copy
          <br />
          of every project
        </div>
        <button
          type="button"
          className="mbtn pri lg"
          style={{ marginTop: 24, minWidth: 240 }}
          onClick={() => void make()}
          data-testid="backup-on"
        >
          Turn On Backup
        </button>
        {sheet}
      </div>
    );
  return (
    <>
      <Grp testId="backup-list">
        {backups.map((b) => {
          const waits = fleet.machines.find((m) => m.id === b.waitsFor);
          return (
            <div key={b.project} className="mcell" style={{ minHeight: 64 }} data-testid="backup-row">
              <b>{projects.find((p) => p.id === b.project)?.name ?? b.project}</b>
              <span className="v row" style={{ gap: 6 }}>
                {b.atMs ? (
                  backupTime(Number(b.atMs))
                ) : (
                  <>
                    <StatusMark kind="off" />
                    {waits ? `Waiting for ${waits.name}` : "Waiting"}
                  </>
                )}
              </span>
            </div>
          );
        })}
      </Grp>
      <Grp>
        <button
          type="button"
          className="mcell"
          style={{ width: "100%", justifyContent: "center" }}
          onClick={() => (asks === "new" ? void make() : setAsks("new"))}
          data-testid="backup-new-phrase"
        >
          {asks === "new" ? <b>Replace the Phrase</b> : "New Recovery Phrase"}
        </button>
      </Grp>
      <Grp>
        <button
          type="button"
          className="mcell red"
          style={{ width: "100%", justifyContent: "center" }}
          onClick={() => (asks === "off" ? void turnOff() : setAsks("off"))}
          data-testid="backup-turn-off"
        >
          {asks === "off" ? <b>Turn Off Backup</b> : "Turn Off Backup"}
        </button>
      </Grp>
      {sheet}
    </>
  );
}
