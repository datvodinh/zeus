// Project chat with the coordinator; the inspector shows threads that are working and ones that need you.
import type { ThreadVm } from "@app/client";
import { Composer } from "@app/ui";
import { useEffect, useLayoutEffect, useRef } from "react";
import { Back } from "../../components/chrome/Back.tsx";
import { Gb } from "../../components/chrome/Gb.tsx";
import { Mg } from "../../components/chrome/Mg.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { OpenSignIn } from "../../components/thread/OpenSignIn.tsx";
import { stateLine } from "../../components/thread/stateLine.ts";
import { ThreadFace } from "../../components/thread/ThreadFace.tsx";
import { Feed } from "../../feed/Feed.tsx";
import { useClient, useView } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { useWide } from "../../hooks/useWide.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";

/** Keeps a feed pinned to the bottom while you're at the bottom. */
export function useStickToBottom(dep: unknown) {
  const ref = useRef<HTMLDivElement>(null);
  const atBottom = useRef(true);
  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const f = () => {
      atBottom.current = el.scrollHeight - el.scrollTop - el.clientHeight < 80;
    };
    el.addEventListener("scroll", f, { passive: true });
    return () => el.removeEventListener("scroll", f);
  }, []);
  useLayoutEffect(() => {
    const el = ref.current;
    if (el && atBottom.current) el.scrollTop = el.scrollHeight;
  }, [dep]);
  return ref;
}

export function ThreadMiniCard({ t }: { t: ThreadVm }) {
  const card = (
    <button
      type="button"
      className="mcard"
      style={{ textAlign: "left" }}
      onClick={() => navigate(`/t/${t.id}`)}
      data-testid="thread-card"
    >
      <span className="face">
        <ThreadFace thread={t} />
      </span>
      <span className="t">
        <b style={{ whiteSpace: "nowrap", overflow: "hidden", textOverflow: "ellipsis" }}>{t.title}</b>
      </span>
      <small style={{ whiteSpace: "nowrap", overflow: "hidden", textOverflow: "ellipsis" }}>
        {stateLine(t)}
      </small>
    </button>
  );
  if (!(t.state === "needs_you" && t.signIn)) return card;
  return (
    <div className="col" style={{ gap: 8 }}>
      {card}
      <div className="chips">
        <OpenSignIn t={t} />
      </div>
    </div>
  );
}

export function ChatScreen({ project }: { project: string }) {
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
              <Feed items={chat.items} stream={`chat:${project}`} project={project} threads={chat.threads} />
            )}
          </div>
          <Composer onSend={send} />
        </div>
        {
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
        }
      </div>
    </>
  );
}
