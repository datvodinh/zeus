import type { ArtifactBodyVm, ArtifactVm, ThreadVm } from "@app/client";
import type { ArtifactVersionInfo } from "@app/protocol";
import { Icon, Sheet } from "@app/ui";
import { useEffect, useMemo, useState } from "react";
import { anchorsOf, kindIcon, markSeen, useBody } from "../../components/artifacts/index.ts";
import { Back } from "../../components/chrome/Back.tsx";
import { useView } from "../../hooks/useClient.ts";
import { useWideWindow } from "../../hooks/useWide.ts";
import { mark } from "../../lib/format.ts";
import { navigate } from "../../lib/router.ts";
import { AboutSheet } from "./About.tsx";
import { BottomBar, PickBar, TopBar } from "./Bars.tsx";
import { Failed, PageView } from "./Body.tsx";
import { type Anchor, CommentThread, Composer, Pin } from "./Comments.tsx";
import { EditSheet, editable } from "./Edit.tsx";
import { Block, KindBody, type Marks } from "./Kinds.tsx";
import { VersionsMenu, VersionsSheet } from "./Versions.tsx";

/** An older version, drawn from its own kind and entry. */
const older = (live: ArtifactVm, v: ArtifactVersionInfo): ArtifactVm => ({
  ...live,
  version: v.version,
  kind: v.kind || live.kind,
  entry: v.entry || live.entry,
  title: v.title || live.title,
  note: v.note,
  thread: v.thread || live.thread,
  threadTitle: v.threadTitle || live.threadTitle,
  updatedMs: Number(v.createdMs),
  excerpt: "",
});

/** What a part is called, by its anchor: "Slide 2 · Revenue", a row's first cell, a box's words. */
function labelOf(b: ArtifactBodyVm | null, anchor: string, title: string): string {
  const parts = [
    ...(b?.slides ?? []),
    ...(b?.table?.rows ?? []),
    ...(b?.diagram?.nodes ?? []),
    ...(b?.items ?? []),
    ...(b?.sections ?? []),
  ];
  return (anchor && parts.find((p) => p.anchor === anchor)?.label) || title;
}

type Over = "about" | "versions" | "edit" | null;

// It holds the version it opened on, so a newer one waits behind "Updated to vN · Show" instead of replacing what
// is being read; one picked from the versions waits behind "Viewing v3 of 4 · Back to v4".
export function ArtifactScreen({ project, name }: { project: string; name: string }) {
  const { live, loaded, threads } = useView([`chat:${project}`], (c) => {
    const l = c.core.artifact(project, name) ?? undefined;
    return { live: l, loaded: !!l || c.core.chat(project).loaded, threads: c.core.threads(project) };
  });
  const [held, setHeld] = useState<ArtifactVm | undefined>();
  const [picked, setPicked] = useState(false);
  useEffect(() => {
    if (live && !held) setHeld(live);
  }, [live, held]);
  const a = held ?? live;
  const version = a?.version ?? 0;
  useEffect(() => {
    if (version) markSeen(project, name, version);
  }, [project, name, version]);
  const base = `/p/${encodeURIComponent(project)}`;
  if (!a || !live)
    return (
      <div className="aview" data-testid="artifact-viewer">
        <div className="thbar">
          <Back to={`${base}/threads`} />
        </div>
        {loaded && (
          <div className="fempty" data-testid="artifact-gone">
            <b>It’s no longer here</b>
            <button type="button" className="mbtn" onClick={() => navigate(`${base}/artifacts`)}>
              See all artifacts
            </button>
          </div>
        )}
      </div>
    );
  return (
    <Viewer
      a={a}
      live={live}
      picked={picked}
      threads={threads}
      back={`${base}/threads`}
      onShow={(v, look) => {
        setHeld(v);
        setPicked(look);
      }}
    />
  );
}

function Viewer({
  a,
  live,
  picked,
  threads,
  back,
  onShow,
}: {
  a: ArtifactVm;
  live: ArtifactVm;
  picked: boolean;
  threads: ThreadVm[];
  back: string;
  onShow: (v: ArtifactVm, look: boolean) => void;
}) {
  const { project, name } = a;
  const wide = useWideWindow();
  const [full, setFull] = useState(false);
  const [over, setOver] = useState<Over>(null);
  const [commenting, setCommenting] = useState(false);
  const [draft, setDraft] = useState<Anchor | null>(null);
  const [open, setOpen] = useState<Anchor | null>(null);
  const [follow, setFollow] = useState(false);
  const page = a.kind === "html";
  const { body, err, retry } = useBody(a, !page);
  const present = useMemo(() => anchorsOf(body), [body]);
  const cv = useView([`chat:${project}`], (c) => c.core.artifactComments(project, name, present));
  const th = threads.find((t) => t.id === a.thread);
  const thread = th?.title || a.threadTitle || "Thread";
  const working = !!th?.active;
  useEffect(() => {
    setDraft(null);
    setOpen(null);
    setCommenting(false);
  }, [a.version]);
  useEffect(() => {
    const k = (e: KeyboardEvent) => {
      if (e.key !== "Escape" || over) return;
      if (draft) setDraft(null);
      else if (commenting) setCommenting(false);
      else if (open) setOpen(null);
      else setFull(false);
    };
    window.addEventListener("keydown", k);
    return () => window.removeEventListener("keydown", k);
  }, [over, draft, commenting, open]);

  const toLive = () => onShow(live, false);
  useEffect(() => {
    if (follow && live.version > a.version) {
      setFollow(false);
      onShow(live, false);
    }
  }, [follow, live, a.version, onShow]);
  const edit = editable(a.kind) && a.version === live.version ? () => setOver("edit") : undefined;
  const waiting = new Set(cv.comments.filter((c) => c.toAgent && !c.answered).map((c) => c.pin));
  const openPin = (anchor: string) => {
    setDraft(null);
    setCommenting(false);
    setOpen(wide && open?.anchor === anchor ? null : { anchor, label: labelOf(body, anchor, a.title) });
  };
  const composer = (at: Anchor) => (
    <Composer
      project={project}
      name={name}
      version={a.version}
      at={at}
      icon={kindIcon(a.kind)}
      thread={thread}
      sheet={!wide}
      onSent={() => {
        setDraft(null);
        if (wide) setOpen(at);
      }}
      onCancel={() => setDraft(null)}
    />
  );
  const threadOf = (at: Anchor) => (
    <CommentThread
      comments={cv.comments.filter((c) => c.pin === at.anchor)}
      thread={thread}
      working={working}
      shown={a.version}
      live={live.version}
      sheet={!wide}
      onShowLive={toLive}
    />
  );
  const marks: Marks = {
    picking: commenting,
    pick: (anchor, label) => {
      setCommenting(false);
      setOpen(null);
      setDraft({ anchor, label });
    },
    pins: new Map(
      cv.pins.map((p) => [
        p.anchor,
        <Pin
          key={p.anchor}
          count={p.count}
          done={p.done}
          busy={working && waiting.has(p.anchor)}
          onOpen={() => openPin(p.anchor)}
        />,
      ]),
    ),
    inline: !wide
      ? null
      : draft
        ? { anchor: draft.anchor, node: composer(draft) }
        : open
          ? { anchor: open.anchor, node: threadOf(open) }
          : null,
  };
  const content = page ? (
    <Block anchor="" label={a.title} m={marks}>
      <PageView key={a.version} a={a} rowsMs={live.rowsMs} />
    </Block>
  ) : err ? (
    <Failed title={a.title} err={err} retry={retry} />
  ) : body?.error ? (
    <Failed title={a.title} err={body.error} />
  ) : body ? (
    <KindBody b={body} v={a} m={marks} />
  ) : null;
  const versions = {
    project,
    name,
    live: live.version,
    shown: a.version,
    onPick: (v: ArtifactVersionInfo) => {
      setOver(null);
      onShow(v.version === live.version ? live : older(live, v), v.version < live.version);
    },
    onClose: () => setOver(null),
  };
  return (
    <div className={full ? "aview full" : "aview"} data-testid="artifact-viewer">
      <TopBar
        a={a}
        back={back}
        wide={wide}
        full={full}
        commenting={commenting}
        menu={wide && over === "versions" ? <VersionsMenu {...versions} /> : null}
        onVersions={() => setOver(over === "versions" ? null : "versions")}
        onEdit={edit}
        onComment={() => {
          setCommenting(!commenting);
          setDraft(null);
        }}
        onFill={() => setFull(!full)}
      />
      <div className="astatus">
        <button
          type="button"
          className="athread"
          onClick={() => navigate(`/t/${encodeURIComponent(a.thread)}`)}
          data-testid="artifact-thread"
        >
          {thread} · <span className="mono">{mark(a.updatedMs)}</span>
        </button>
        {page && (
          <button
            type="button"
            className="asafe"
            onClick={() => setOver("about")}
            data-testid="artifact-sandbox"
          >
            <Icon name="shield" size="xs" />
            Made by an agent · runs offline
          </button>
        )}
      </div>
      {live.version > a.version &&
        (picked ? (
          <button type="button" className="aupd glass" onClick={toLive} data-testid="artifact-looking-back">
            Viewing v{a.version} of {live.version}
            <b>Back to v{live.version}</b>
          </button>
        ) : (
          <button type="button" className="aupd glass" onClick={toLive} data-testid="artifact-updated">
            Updated to v{live.version}
            <b>Show</b>
          </button>
        ))}
      <div className={page ? "abody apage" : "abody"}>{content}</div>
      {commenting ? (
        <PickBar kind={a.kind} wide={wide} onCancel={() => setCommenting(false)} />
      ) : (
        !wide && (
          <BottomBar
            a={a}
            count={cv.comments.length}
            onComment={() => setCommenting(true)}
            onEdit={edit}
            onVersions={() => setOver("versions")}
          />
        )
      )}
      {!wide && over === "versions" && <VersionsSheet {...versions} />}
      {!wide && draft && (
        <Sheet title="Comment" detent="partial" onClose={() => setDraft(null)}>
          {composer(draft)}
        </Sheet>
      )}
      {!wide && open && (
        <Sheet title={open.label} onClose={() => setOpen(null)}>
          {threadOf(open)}
        </Sheet>
      )}
      {over === "about" && <AboutSheet onClose={() => setOver(null)} />}
      {over === "edit" && (
        <EditSheet
          a={a}
          onSaved={() => {
            setOver(null);
            setFollow(true);
          }}
          onClose={() => setOver(null)}
        />
      )}
    </div>
  );
}
