import { Composer } from "@app/ui";
import { useClient } from "../../hooks/useClient.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { Dock } from "../chrome/Dock.tsx";
import { AttachPlus } from "./AttachPlus.tsx";
import { outbox } from "./outbox.ts";
import { Tray } from "./Tray.tsx";
import { uploads, useUploads } from "./uploads.ts";

export function AskBox({
  project,
  about,
}: {
  project: string;
  about: { path: string; size: number; mime: string };
}) {
  const c = useClient();
  const tray = useUploads(project);
  const send = (text: string) => {
    uploads.reference(project, about.path, about.size, about.mime);
    try {
      outbox.send(c, project, text);
    } catch (e) {
      toast((e as Error).message);
      return Promise.reject(e instanceof Error ? e : new Error(String(e)));
    }
    navigate(`/p/${project}`);
    return Promise.resolve();
  };
  return (
    <Dock>
      <Composer
        placeholder="Ask about it"
        onSend={send}
        plus={<AttachPlus project={project} />}
        tray={tray.length > 0 && <Tray project={project} items={tray} />}
      />
    </Dock>
  );
}
