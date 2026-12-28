import { lookOf, useDesk } from "@app/ui";
import { useMemo, useRef, useState } from "react";
import { MoreMenu } from "../../components/chrome/MoreMenu.tsx";
import { NavButton } from "../../components/chrome/NavButton.tsx";
import { Page } from "../../components/chrome/Page.tsx";
import { stateOf } from "../../components/thread/state.ts";
import { ThreadsButton } from "../../components/thread/ThreadsButton.tsx";
import { useDropFiles } from "../../components/upload/AddFile.tsx";
import { outbox, usePosts } from "../../components/upload/outbox.ts";
import { uploads } from "../../components/upload/uploads.ts";
import { Feed } from "../../feed/Feed.tsx";
import { chatNow, says } from "../../feed/now.ts";
import { useOpenQuestions } from "../../feed/question/AskOr.tsx";
import { askingOf } from "../../feed/question/answers.ts";
import { InboxDock, type InInbox } from "../../feed/question/inInbox.tsx";
import { sizeOf } from "../../feed/rows.ts";
import { useAbout } from "../../hooks/chat/useAbout.ts";
import { useScrollDown } from "../../hooks/chat/useScrollDown.ts";
import { useStickToBottom } from "../../hooks/page/useStickToBottom.ts";
import { useClient, useConnection, useView } from "../../hooks/useClient.ts";
import { useNow } from "../../hooks/useNow.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { moodOf } from "../../lib/project.ts";
import { openProjectSettings } from "../../lib/projectSettings.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { ChatDock } from "./ChatDock.tsx";
import { ChooseRepository } from "./ChooseRepository.tsx";
import { hostOf } from "./host.ts";
import { First, NewChat, Starts } from "./NewChat.tsx";
import { Status, troubleOf } from "./Status.tsx";

export function ChatScreen({ project, inbox }: { project: string; inbox?: InInbox }) {
  const c = useClient();
  const wide = useDesk();
  const offline = useConnection() === "offline";
  const { projects, reload } = useProjects();
  const p = projects.find((x) => x.id === project);
  const chat = useView([`chat:${project}`], (c) => c.core.chat(project));
  const host = hostOf(
    p,
    useView(["fleet"], (c) => c.core.fleet()),
  );
  const posts = usePosts(project);
  const open = useOpenQuestions(chat.items);
  const about = useAbout(project);
  const drop = useDropFiles(project);
  const [listens, setListens] = useState(false);
  const last = chat.items.at(-1);
  const feed = useStickToBottom(`${chat.items.length} ${last?.tsMs ?? 0} ${posts.length}`, chat.loaded);
  const scroll = useScrollDown(
    feed,
    useMemo(() => sizeOf(chat.items, false), [chat.items]) + outbox.late(chat.items, posts).length,
  );
  const giveBack = useRef<(text: string) => void>(() => {});
  const look = lookOf(project, p?.avatar ?? "");
  const trouble = troubleOf({ p, host });
  const asking = askingOf(open);
  const busy = chat.threads.filter((t) => stateOf(t, asking.has(t.id)) === "busy").length;
  const waits = host.away && !!host.name && last?.type === "message" && last.author === "human";
  const blank = chat.loaded && chat.items.length === 0 && posts.length === 0;
  const send = (text: string, replyTo = "") => {
    if (about && wide) uploads.reference(project, about, 0, "");
    try {
      outbox.send(c, project, text, { replyTo, after: last?.id });
      return Promise.resolve();
    } catch (e) {
      toast((e as Error).message);
      return Promise.reject(e instanceof Error ? e : new Error(String(e)));
    }
  };
  const time = useNow();
  const ms = chat.workingSinceMs > 0 ? time - chat.workingSinceMs : 0;
  const sends = posts.some((x) => x.state === "sending" || x.state === "sent");
  const now =
    trouble && !offline
      ? says(trouble.words)
      : chatNow({ items: chat.items, working: chat.working, sends, listens, ms });
  return (
    <Page
      kind="feed"
      back={wide ? undefined : "/"}
      backLabel="Projects"
      title={p?.name ?? ""}
      face={look}
      mood={p && moodOf(p)}
      sub={<Status p={p} host={host} busy={busy} />}
      state={!wide && offline ? <span data-testid="offline">Connecting</span> : undefined}
      onTitle={() => (inbox ? navigate(`/p/${project}`) : openProjectSettings(project))}
      titleLabel={inbox ? `Open ${p?.name ?? ""}` : `${p?.name ?? ""}, settings`}
      titleTestId="project-name-capsule"
      right={
        inbox ? (
          <>
            <MoreMenu testId="item-more" items={inbox.menu} />
            {wide && (
              <NavButton
                icon="panel"
                label="Show Threads"
                onClick={() => navigate(`/p/${project}/threads`)}
                testId="open-threads"
              />
            )}
          </>
        ) : wide ? undefined : (
          <ThreadsButton project={project} busy={busy} />
        )
      }
      scrollRef={feed}
      className={drop.over ? "dropping" : undefined}
      onDragOver={drop.onDragOver}
      onDragLeave={drop.onDragLeave}
      onDrop={drop.onDrop}
      testId="chat-drop"
      dock={
        inbox ? (
          <InboxDock scroll={scroll} ask={inbox.ask} />
        ) : (
          <ChatDock
            {...{ project, p, open, scroll, send, giveBack, reload }}
            threads={chat.threads}
            onListen={setListens}
            over={
              blank &&
              p &&
              !p.lostWith &&
              !(p.repository && host.away) && (
                <First key={p.repository && "starts"}>
                  {p.repository ? (
                    <Starts onSend={(text) => void send(text)} />
                  ) : (
                    <ChooseRepository key={p.id} project={p} />
                  )}
                </First>
              )
            }
          />
        )
      }
    >
      <div className="feed end" data-testid="chat-feed">
        {blank ? (
          <NewChat name={p?.name ?? ""} look={look} away={host.away ? host.name : ""} />
        ) : (
          <Feed
            items={chat.items}
            stream={`chat:${project}`}
            project={project}
            look={look}
            now={now}
            live={{ inTurn: chat.working, blocked: false }}
            loaded={chat.loaded}
            threads={chat.threads}
            pulls={chat.pulls}
            posts={posts}
            onEdit={(text) => giveBack.current(text)}
            end={
              <>
                {waits && (
                  <p className="under" data-testid="chat-waits">
                    {host.restoring ? "Sends after the restore" : `Sends when ${host.name} is back`}
                  </p>
                )}
                {p && !p.lostWith && <ChooseRepository key={p.id} project={p} />}
              </>
            }
          />
        )}
      </div>
    </Page>
  );
}
