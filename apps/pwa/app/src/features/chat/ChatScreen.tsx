import { Composer } from "@app/ui";
import { type ReactNode, useEffect, useRef } from "react";
import { Back } from "../../components/chrome/Back.tsx";
import { Gb } from "../../components/chrome/Gb.tsx";
import { ScrollDown } from "../../components/chrome/ScrollDown.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { ModelCapsule } from "../../components/form/ModelCapsule.tsx";
import { MochiAvatar } from "../../components/mochi/Avatar.tsx";
import { ThreadsButton } from "../../components/thread/ThreadsButton.tsx";
import { useDropFiles } from "../../components/upload/AddFile.tsx";
import { AttachPlus } from "../../components/upload/AttachPlus.tsx";
import { PendingSends } from "../../components/upload/Pending.tsx";
import { sendWithFiles } from "../../components/upload/send.ts";
import { Tray } from "../../components/upload/Tray.tsx";
import { uploads, useUploads } from "../../components/upload/uploads.ts";
import { useMessageBox } from "../../feed/actions/MessageBox.tsx";
import { Feed } from "../../feed/Feed.tsx";
import { useDock } from "../../hooks/chat/useDock.ts";
import { useScrollDown } from "../../hooks/chat/useScrollDown.ts";
import { useClient, useLoad, useView } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { useStickToBottom } from "../../hooks/useStickToBottom.ts";
import { useWide } from "../../hooks/useWide.ts";
import { hostHarnesses } from "../../lib/names.ts";
import { openProjectSettings } from "../../lib/projectSettings.ts";
import { usePath } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { ChooseRepository } from "./ChooseRepository.tsx";
import { Lost } from "./Lost.tsx";
import { NewChat } from "./NewChat.tsx";
import { StatusLine } from "./StatusLine.tsx";

/**
 * Project chat with the coordinator (design system 40): the project capsule centered on the bar with the threads
 * button at the right, the status line under it, the feed in the reading column and the one-row composer.
 */
export function ChatScreen({ project, pane }: { project: string; pane?: ReactNode }) {
  const c = useClient();
  const wide = useWide();
  // The pane beside the chat is open: its own bar carries the threads button at the window's edge.
  const paneOpen = usePath() !== `/p/${project}`;
  const { projects, reload } = useProjects();
  const p = projects.find((x) => x.id === project);
  const chat = useView([`chat:${project}`], (c) => c.core.chat(project));
  const feed = useStickToBottom(chat.items.length + (chat.items.at(-1)?.tsMs ?? 0));
  const scroll = useScrollDown(feed);
  const col = useRef<HTMLDivElement>(null);
  useDock(col);
  // The coordinator runs on one of your computers: while that one is off, the chat says so and messages wait.
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const host = fleet.machines.find((m) => m.id === p?.coordinatorMachine);
  const away = host ? !host.online : p?.coordinatorState === "away";
  // It runs on its standby until the computer it was taken for is back.
  const home = fleet.machines.find((m) => m.id === p?.standbyFor);
  // It is being restored from its backup on another computer: the chat says where, and messages wait for that.
  const restoring =
    p?.coordinatorState === "restoring" ? fleet.machines.find((m) => m.id === p.restoringOn) : undefined;
  // It is being carried to the computer chosen for it: the chat says where it goes.
  const moving = p?.coordinatorState === "moving" ? host : undefined;
  const last = chat.items.at(-1);
  const waits = away && !!host && last?.type === "message" && last.author === "human";
  // The coordinator's agent and model are the first entry of its order; a pick puts its entry first (design system 59).
  const settings = useLoad((c) => c.call("settingsGet", {}, "settings"), []);
  const first = settings.data?.coordinatorHosts[0];
  const pick = async (harness: string, model: string) => {
    const st = settings.data;
    if (!st) return;
    const host = {
      $typeName: "protocol.v1.CoordinatorHost" as const,
      harness,
      model,
      noLogin: false,
    };
    const rest = st.coordinatorHosts.filter((h) => h.harness !== harness);
    await c.request("settingsSet", {
      ...st,
      coordinatorHosts: [host, ...rest],
    });
    settings.reload();
  };
  const files = useUploads(project);
  const drop = useDropFiles(project);
  // A message that waited for its uploads and did not go: its words go back in the box.
  const giveBack = useRef<(text: string) => void>(() => {});
  const send = async (text: string, replyTo = "") => {
    try {
      await sendWithFiles(
        uploads,
        project,
        text,
        async (attachments) => {
          await c.request("chatSend", {
            project,
            text,
            ...(attachments.length > 0 && { attachments }),
            ...(replyTo && { replyTo }),
          });
        },
        (t, why) => {
          toast(why);
          giveBack.current(t);
        },
      );
    } catch (e) {
      toast((e as Error).message);
      throw e;
    }
  };
  const box = useMessageBox(`chat:${project}`, send);
  useEffect(() => {
    giveBack.current = box.onText;
  });
  return (
    <>
      {wide ? (
        <div className="tbar chatbar">
          <span className="tl" />
          <span className="tt">
            <button
              type="button"
              className="pcap glass"
              onClick={() => openProjectSettings(project)}
              data-testid="project-name-capsule"
            >
              {p && <MochiAvatar id={p.id} avatar={p.avatar} size={27} />}
              <b data-testid="project-title">{p?.name ?? ""}</b>
            </button>
          </span>
          <span className="tr">{!paneOpen && <ThreadsButton project={project} />}</span>
        </div>
      ) : (
        <Tbar
          title={p?.name ?? ""}
          left={<Back to="/" label="Projects" />}
          right={
            <>
              <Gb
                icon="gear"
                label="Project Settings"
                onClick={() => openProjectSettings(project)}
                testId="open-project-settings"
              />
              <ThreadsButton project={project} />
            </>
          }
        />
      )}
      <StatusLine
        chat={chat}
        lost={!!p?.lostWith}
        away={away && host ? host.name : ""}
        standby={host && home ? `On ${host.name} until ${home.name} is back` : ""}
        restoring={restoring?.name ?? ""}
        moving={moving?.name ?? ""}
      />
      <div className="mcols">
        <div
          className={drop.over ? "mdet mchat dropping" : "mdet mchat"}
          ref={col}
          onDragOver={drop.onDragOver}
          onDragLeave={drop.onDragLeave}
          onDrop={drop.onDrop}
          data-testid="chat-drop"
        >
          {p && <ChooseRepository project={p} onChosen={reload} />}
          <div className="feed" ref={feed} data-testid="chat-feed">
            {chat.loaded && chat.items.length === 0 ? (
              <NewChat
                name={p?.name ?? ""}
                repos={p?.repos ?? []}
                host={host?.name ?? ""}
                away={away}
                onSend={(text) => void send(text).catch(() => undefined)}
              />
            ) : (
              <Feed
                items={chat.items}
                stream={`chat:${project}`}
                project={project}
                threads={chat.threads}
                pulls={chat.pulls}
                working={chat.working}
              />
            )}
            <PendingSends project={project} pending={files.pending} />
            {waits && (
              <p
                className="t-fn l3"
                style={{ textAlign: "right", padding: "4px 16px 0" }}
                data-testid="chat-waits"
              >
                {restoring ? "Sends after the restore" : `Sends when ${host.name} is back`}
              </p>
            )}
          </div>
          <ScrollDown shown={scroll.away} onClick={scroll.down} />
          {p?.lostWith ? (
            <Lost project={p} onArchived={reload} />
          ) : (
            <Composer
              onSend={box.onSend}
              text={box.text}
              onText={box.onText}
              above={box.above}
              focusKey={box.focusKey}
              onEscape={box.onEscape}
              plus={<AttachPlus project={project} />}
              tray={files.tray.length > 0 && <Tray project={project} items={files.tray} />}
              ready={files.tray.length > 0}
              accessory={
                first && (
                  <ModelCapsule
                    harness={first.harness}
                    model={first.model}
                    agents={hostHarnesses}
                    onPick={pick}
                  />
                )
              }
            />
          )}
        </div>
        {pane}
      </div>
    </>
  );
}
