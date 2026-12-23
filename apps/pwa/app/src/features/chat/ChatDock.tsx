import type { QuestionVm, ThreadVm } from "@app/client";
import type { Project } from "@app/protocol";
import { type ReactNode, type RefObject, useState } from "react";
import { Dock, type Down } from "../../components/chrome/Dock.tsx";
import {
  ModelCapsule,
  ModelChoice,
  type ModelPick,
  useModelLabel,
} from "../../components/form/ModelChoice.tsx";
import { AttachPlus } from "../../components/upload/AttachPlus.tsx";
import { Tray } from "../../components/upload/Tray.tsx";
import { useUploads } from "../../components/upload/uploads.ts";
import { MessageBox } from "../../feed/actions/MessageBox.tsx";
import { AskOr } from "../../feed/question/AskOr.tsx";
import { useAbout } from "../../hooks/chat/useAbout.ts";
import { useWideWindow } from "../../hooks/page/useWide.ts";
import { Lost } from "./Lost.tsx";
import { useCoordinatorModel } from "./useCoordinatorModel.ts";

export interface ChatDockProps {
  project: string;
  p?: Project;
  open: QuestionVm[];
  threads: ThreadVm[];
  scroll: Down;
  send: (text: string, replyTo: string) => Promise<void>;
  giveBack: RefObject<(text: string) => void>;
  onListen: (on: boolean) => void;
  reload: () => void;
}

export function ChatDock(props: ChatDockProps) {
  const { project, p, open, threads, scroll, reload } = props;
  const q = open[0];
  const asker = q && q.from !== "coordinator" && q.thread;
  const who = asker ? threads.find((t) => t.id === asker)?.title || q.threadTitle : undefined;
  return (
    <Dock scroll={scroll}>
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
  const wide = useWideWindow();
  const tray = useUploads(project);
  const about = useAbout(project);
  const pick = useCoordinatorModel();
  const [choosing, setChoosing] = useState(false);
  return (
    <>
      <MessageBox
        stream={`chat:${project}`}
        placeholder={wide && about ? "Ask about it" : "Message"}
        send={send}
        lead={tucked}
        giveBackRef={giveBack}
        onListen={onListen}
        plus={
          !wide && pick ? (
            <PlusWithModel project={project} pick={pick} onModel={() => setChoosing(true)} />
          ) : (
            <AttachPlus project={project} />
          )
        }
        tray={tray.length > 0 && <Tray project={project} items={tray} />}
        ready={tray.length > 0}
        accessory={wide && pick && <ModelCapsule {...pick} />}
      />
      {choosing && pick && <ModelChoice {...pick} onClose={() => setChoosing(false)} />}
    </>
  );
}

function PlusWithModel({
  project,
  pick,
  onModel,
}: {
  project: string;
  pick: ModelPick;
  onModel: () => void;
}) {
  const label = useModelLabel(pick);
  return (
    <AttachPlus
      project={project}
      more={[{ label: "Model", value: label, divider: true, onSelect: onModel, testId: "attach-model" }]}
    />
  );
}
