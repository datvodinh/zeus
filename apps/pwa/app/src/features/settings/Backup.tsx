import { phrase } from "@app/client";
import { Button, Row, Rows } from "@app/ui";
import { useState } from "react";
import { PhraseSheet } from "../../components/backup/PhraseSheet.tsx";
import { Nothing } from "../../components/chrome/Nothing.tsx";
import { useBackups } from "../../hooks/useBackups.ts";
import { useClient, useView } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { backupTime } from "../../lib/settings/backup.ts";
import { toast } from "../../lib/toast.ts";

export function Backup() {
  const c = useClient();
  const { on, loaded, backups, reload } = useBackups();
  const { projects } = useProjects();
  const { machines } = useView(["fleet"], (x) => x.core.fleet());
  const [words, setWords] = useState("");
  const [asks, setAsks] = useState<"" | "new" | "off">("");
  const send = async (publicKey: string) => {
    setAsks("");
    try {
      await c.request("backupKeySet", { publicKey });
      reload();
      return true;
    } catch (e) {
      toast((e as Error).message);
      return false;
    }
  };
  const make = async () => {
    const made = phrase.make();
    if (await send(phrase.publicKey(made))) setWords(made);
  };
  if (!loaded) return null;
  const sheet = words && <PhraseSheet words={words} onSaved={() => setWords("")} />;
  if (!on)
    return (
      <Nothing words="An encrypted copy of every project" mood="sleep" size={170} testId="backup-off">
        <Button main onClick={() => void make()} testId="backup-on">
          Turn On Backup
        </Button>
        {sheet}
      </Nothing>
    );
  const waits = (id: string) => {
    const name = machines.find((m) => m.id === id)?.name;
    return name ? `Waits for ${name}` : "Waits";
  };
  return (
    <>
      <Rows testId="backup-list">
        {backups.map((b) => (
          <Row
            key={b.project}
            label={projects.find((p) => p.id === b.project)?.name ?? b.project}
            value={b.atMs ? backupTime(Number(b.atMs)) : waits(b.waitsFor)}
            testId="backup-row"
          />
        ))}
      </Rows>
      <Rows>
        <Row
          label={asks === "new" ? "Replace the Phrase" : "New Backup Phrase"}
          onClick={() => (asks === "new" ? void make() : setAsks("new"))}
          className="lone"
          testId="backup-new-phrase"
        />
      </Rows>
      <Rows>
        <Row
          label={asks === "off" ? "Turn Off for Every Project" : "Turn Off Backup"}
          danger
          onClick={() => (asks === "off" ? void send("") : setAsks("off"))}
          className="lone"
          testId="backup-turn-off"
        />
      </Rows>
      {sheet}
    </>
  );
}
