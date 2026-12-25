import type { QuestionVm, ThreadVm } from "@app/client";
import type { Project } from "@app/protocol";
import { useDesk } from "@app/ui";
import type { ReactNode, RefObject } from "react";
import { Dock, type Down } from "../../components/chrome/Dock.tsx";
import { ModelCapsule } from "../../components/form/ModelChoice.tsx";
import { AttachPlus } from "../../components/upload/AttachPlus.tsx";
import { Tray } from "../../components/upload/Tray.tsx";
import { useUploads } from "../../components/upload/uploads.ts";
import { MessageBox } from "../../feed/actions/MessageBox.tsx";
import { AskOr } from "../../feed/question/AskOr.tsx";
import { useAbout } from "../../hooks/chat/useAbout.ts";
import { Lost } from "./Lost.tsx";
import { useCoordinatorModel } from "./useCoordinatorModel.ts";

interface ChatDockProps {
  project: string;
  p?: Project;
  open: QuestionVm[];
  threads: ThreadVm[];
  scroll: Down;
  over?: ReactNode;
  send: (text: string, replyTo: string) => Promise<void>;
  giveBack: RefObject<(text: string) => void>;
  onListen: (on: boolean) => void;
  reload: () => void;
}

export function ChatDock(props: ChatDockProps) {
  const { project, p, open, threads, scroll, over, reload } = props;
  const q = open[0];
  const asker = q && q.from !== "coordinator" && q.thread;
  const who = asker ? threads.find((t) => t.id === asker)?.title || q.threadTitle : undefined;
  return (
    <Dock scroll={scroll}>
      {over}
      {p?.lostWith ? (
        <Lost project={p} onArchived={reload} />
      ) : (
        <AskOr open={open} stream={`chat:${project}`} project={project} from="chat" who={who}>
          {(tucked) => <Box {...props} tucked={tucked} />}
        </AskOr>
      )}
    </Dock>
  );
}

function Box({ project, send, giveBack, onListen, tucked }: ChatDockProps & { tucked: ReactNode }) {
  const wide = useDesk();
  const tray = useUploads(project);
  const about = useAbout(project);
  const pick = useCoordinatorModel();
  return (
    <MessageBox
      stream={`chat:${project}`}
      placeholder={wide && about ? "Ask about it" : "Message"}
      send={send}
      lead={tucked}
      giveBackRef={giveBack}
      onListen={onListen}
      plus={<AttachPlus project={project} />}
      tray={tray.length > 0 && <Tray project={project} items={tray} />}
      ready={tray.length > 0}
      accessory={pick && <ModelCapsule {...pick} />}
    />
  );
}
