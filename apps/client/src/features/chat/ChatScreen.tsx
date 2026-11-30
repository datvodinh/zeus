import { Composer } from "@app/ui";
import type { ReactNode } from "react";
import { Back } from "../../components/chrome/Back.tsx";
import { Gb } from "../../components/chrome/Gb.tsx";
import { Mg } from "../../components/chrome/Mg.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { ThreadMiniCard } from "../../components/thread/ThreadMiniCard.tsx";
import { Feed } from "../../feed/Feed.tsx";
import { useClient, useView } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { useStickToBottom } from "../../hooks/useStickToBottom.ts";
import { useWide } from "../../hooks/useWide.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";

// Project chat with the coordinator; the inspector shows threads that are working and ones that need you.
/** Keeps a feed pinned to the bottom while you're at the bottom. */
export function ChatScreen({ project, pane }: { project: string; pane?: ReactNode }) {
  const c = useClient();
  const wide = useWide();
  const { projects } = useProjects();
  const p = projects.find((x) => x.id === project);
  const chat = useView([`chat:${project}`], (c) => c.core.chat(project));
  const feed = useStickToBottom(chat.items.length + (chat.items.at(-1)?.tsMs ?? 0));
  const working = chat.threads.filter((t) => t.state === "working");
  const needs = chat.threads.filter(
    (t) => t.state === "needs_you" || t.state === "paused" || t.state === "failed",
  );
  const send = async (text: string) => {
    try {
      await c.request("chatSend", { project, text });
    } catch (e) {
      toast((e as Error).message);
      throw e;
    }
  };
  return (
    <>
      <Tbar
        title={p?.name ?? ""}
        left={!wide && <Back to="/" label="Projects" />}
        right={
          wide ? (
            <Mg
              items={[
                {
                  icon: "grid",
                  label: "Threads",
                  onClick: () => navigate(`/p/${project}/threads`),
                  testId: "open-threads",
                },
              ]}
            />
          ) : (
            <Gb
              icon="grid"
              label="Threads"
              onClick={() => navigate(`/p/${project}/threads`)}
              testId="open-threads"
            />
          )
        }
      />
      <div className="mcols">
        <div className="mdet mchat">
          <div className="feed" ref={feed} data-testid="chat-feed">
            {chat.loaded && chat.items.length === 0 ? (
              <div
                className="col"
                style={{ alignItems: "center", justifyContent: "center", height: "100%", paddingBottom: 120 }}
              >
                <b style={{ fontSize: 20 }}>{p?.name}</b>
              </div>
            ) : (
              <Feed
                items={chat.items}
                stream={`chat:${project}`}
                project={project}
                threads={chat.threads}
                pulls={chat.pulls}
              />
            )}
          </div>
          <Composer onSend={send} />
        </div>
        {pane ?? (
          <aside className="insp hide-mob" style={{ gap: 10 }} data-testid="chat-inspector">
            {working.length > 0 && (
              <>
                <div className="mh" style={{ padding: 0 }}>
                  Working
                </div>
                <div className="grid2" style={{ gap: 10 }}>
                  {working.map((t) => (
                    <ThreadMiniCard key={t.id} t={t} />
                  ))}
                </div>
              </>
            )}
            {needs.length > 0 && (
              <>
                <div className="mh" style={{ padding: "8px 0 0" }}>
                  Needs you
                </div>
                <div className="grid2" style={{ gap: 10 }}>
                  {needs.map((t) => (
                    <ThreadMiniCard key={t.id} t={t} />
                  ))}
                </div>
              </>
            )}
          </aside>
        )}
      </div>
    </>
  );
}
