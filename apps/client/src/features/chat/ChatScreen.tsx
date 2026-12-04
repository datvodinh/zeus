import { Composer } from "@app/ui";
import type { ReactNode } from "react";
import { Back } from "../../components/chrome/Back.tsx";
import { Gb } from "../../components/chrome/Gb.tsx";
import { Mg } from "../../components/chrome/Mg.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { ModelCapsule } from "../../components/form/ModelCapsule.tsx";
import { ThreadMiniCard } from "../../components/thread/ThreadMiniCard.tsx";
import { Feed } from "../../feed/Feed.tsx";
import { useClient, useLoad, useView } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { useStickToBottom } from "../../hooks/useStickToBottom.ts";
import { useWide } from "../../hooks/useWide.ts";
import { hostHarnesses } from "../../lib/names.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { NewChat } from "./NewChat.tsx";

// Project chat with the coordinator; the inspector shows threads that are working and ones that need you.
/** Keeps a feed pinned to the bottom while you're at the bottom. */
export function ChatScreen({ project, pane }: { project: string; pane?: ReactNode }) {
  const c = useClient();
  const wide = useWide();
  const { projects } = useProjects();
  const p = projects.find((x) => x.id === project);
  const chat = useView([`chat:${project}`], (c) => c.core.chat(project));
  const feed = useStickToBottom(chat.items.length + (chat.items.at(-1)?.tsMs ?? 0));
  // The coordinator runs on one of your computers: while that one is off, the chat says so and messages wait.
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const host = fleet.machines.find((m) => m.id === p?.coordinatorMachine);
  const away = host ? !host.online : p?.coordinatorState === "away";
  // It runs on its standby until the computer it was taken for is back.
  const home = fleet.machines.find((m) => m.id === p?.standbyFor);
  // It is being restored from its backup on another computer: the chat says where, and messages wait for that.
  const restoring =
    p?.coordinatorState === "restoring" ? fleet.machines.find((m) => m.id === p.restoringOn) : undefined;
  const last = chat.items.at(-1);
  const waits = away && !!host && last?.type === "message" && last.author === "human";
  const working = chat.threads.filter((t) => t.state === "working");
  const needs = chat.threads.filter(
    (t) => t.state === "needs_you" || t.state === "paused" || t.state === "failed",
  );
  // The coordinator's agent and model are the first entry of its order; a pick puts its entry first (design system 59).
  const settings = useLoad((c) => c.call("settingsGet", {}, "settings"), []);
  const first = settings.data?.coordinatorHosts[0];
  const pick = async (harness: string, model: string) => {
    const st = settings.data;
    if (!st) return;
    const kept = st.coordinatorHosts.find((h) => h.harness === harness);
    const login =
      kept?.login ?? (harness === "opencode" && !model.startsWith("openai/") ? "api_key" : "subscription");
    const host = { $typeName: "protocol.v1.CoordinatorHost" as const, harness, model, login, noLogin: false };
    const rest = st.coordinatorHosts.filter((h) => h.harness !== harness);
    await c.request("settingsSet", { ...st, coordinatorHosts: [host, ...rest] });
    settings.reload();
  };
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
        sub={
          restoring ? (
            <span data-testid="coordinator-restoring">Restoring on {restoring.name}</span>
          ) : away && host ? (
            <span data-testid="coordinator-away">{host.name} is offline</span>
          ) : host && home ? (
            <span data-testid="coordinator-standby-line">
              On {host.name} until {home.name} is back
            </span>
          ) : undefined
        }
        left={!wide && <Back to="/" label="Projects" />}
        right={
          wide ? (
            <Mg
              items={[
                {
                  icon: "cpu",
                  label: "Coordinator",
                  onClick: () => navigate(`/p/${project}/coordinator`),
                  testId: "open-coordinator",
                },
                {
                  icon: "grid",
                  label: "Threads",
                  onClick: () => navigate(`/p/${project}/threads`),
                  testId: "open-threads",
                },
              ]}
            />
          ) : (
            <>
              <Gb
                icon="cpu"
                label="Coordinator"
                onClick={() => navigate(`/p/${project}/coordinator`)}
                testId="open-coordinator"
              />
              <Gb
                icon="grid"
                label="Threads"
                onClick={() => navigate(`/p/${project}/threads`)}
                testId="open-threads"
              />
            </>
          )
        }
      />
      <div className="mcols">
        <div className="mdet mchat">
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
          <Composer
            onSend={send}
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
