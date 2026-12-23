import type { ArtifactVm, ThreadVm } from "@app/client";
import { Composer } from "@app/ui";
import { useEffect, useMemo, useState } from "react";
import { type At, anchorsOf, artifactPath, useBody } from "../../components/artifacts/index.ts";
import { Dock } from "../../components/chrome/Dock.tsx";
import { MoreMenu } from "../../components/chrome/MoreMenu.tsx";
import { NavButton } from "../../components/chrome/NavButton.tsx";
import { Page } from "../../components/chrome/Page.tsx";
import { usePlace } from "../../hooks/page/usePlace.ts";
import { useWideWindow } from "../../hooks/page/useWide.ts";
import { useClient, useView } from "../../hooks/useClient.ts";
import { useLook } from "../../hooks/useLook.ts";
import { backTo, navigate } from "../../lib/router.ts";
import { AboutSheet } from "./About.tsx";
import { Failed, PageView } from "./Body.tsx";
import { CommentPanel } from "./CommentPanel.tsx";
import { EditSheet, editable } from "./Edit.tsx";
import { KindBody } from "./Kinds.tsx";
import { AddPin, Pin } from "./Pin.tsx";
import { useSent } from "./useSent.ts";
import { openVersions } from "./versions.ts";

export interface ViewerProps {
  a: ArtifactVm;
  live: ArtifactVm;
  picked: boolean;
  threads: ThreadVm[];
  home: string;
  onShow: (v: ArtifactVm) => void;
}

export function Viewer({ a, live, picked, threads, home, onShow }: ViewerProps) {
  const { project, name } = a;
  const c = useClient();
  const wide = useWideWindow();
  const alone = usePlace() === "main" && wide;
  const look = useLook(project);
  const page = a.kind === "html";
  const late = !wide && !page && a.kind !== "deck";
  const { body, err, retry } = useBody(a, !page);
  const present = useMemo(() => anchorsOf(body), [body]);
  const said = useView([`chat:${project}`], (x) => x.core.artifactComments(project, name, present));
  const [over, setOver] = useState<"about" | "edit">();
  const [at, setAt] = useState<At>();
  const [follow, setFollow] = useState(false);
  const { sent, send } = useSent(a);

  const maker = threads.find((t) => t.id === a.thread);
  const thread = maker?.title || a.threadTitle || "The thread";
  const working = !!maker?.active;
  const newer = live.version > a.version;
  useEffect(() => {
    if (!follow || !newer) return;
    setFollow(false);
    onShow(live);
  }, [follow, newer, live, onShow]);

  const made = (anchor: string, label: string) => {
    const pin = said.pins.find((p) => p.anchor === anchor);
    const waits = working && said.comments.some((x) => x.pin === anchor && x.toAgent && !x.answered);
    return pin && <Pin pin={pin} look={waits ? look : undefined} at={{ anchor, label }} onOpen={setAt} />;
  };
  const pinOr = (anchor: string, label: string) =>
    made(anchor, label) ?? <AddPin at={{ anchor, label }} onOpen={setAt} />;

  const count = said.comments.length;
  const comments = (wide || count > 0) && (
    <NavButton
      icon="chat"
      label={count ? `${count} ${count === 1 ? "comment" : "comments"}` : "Comment"}
      onClick={(e) => setAt({ anchor: "", label: a.title, from: e.currentTarget })}
      testId="artifact-comments"
    >
      {count > 0 && <span className="tally num">{count}</span>}
    </NavButton>
  );
  const more = (
    <MoreMenu
      testId="artifact-more"
      items={[
        ...(late
          ? [
              {
                label: "Versions",
                value: `v${a.version}`,
                onClick: (from?: HTMLElement) => void (from && openVersions(c, a, live, from, onShow)),
                testId: "artifact-versions-open",
              },
            ]
          : []),
        { label: "Open Thread", onClick: () => navigate(`/t/${a.thread}`), testId: "artifact-thread" },
        ...(editable(a.kind) && !newer
          ? [{ label: "Edit", onClick: () => setOver("edit" as const), testId: "artifact-edit-open" }]
          : []),
        ...(page
          ? [
              {
                label: "What It Can Reach",
                onClick: () => setOver("about" as const),
                testId: "artifact-sandbox",
              },
            ]
          : []),
      ]}
    />
  );
  const version = <span data-testid="artifact-version">v{a.version}</span>;
  return (
    <Page
      kind={page ? "free" : "doc"}
      testId="artifact-viewer"
      className={alone ? "alone" : undefined}
      back={alone ? undefined : backTo(home, wide ? `/p/${project}` : "")}
      close={!wide}
      backLabel={wide ? "Back" : "Close"}
      title={a.title}
      sub={
        <>
          {version}, {thread}
        </>
      }
      extra={version}
      capsule
      late={late}
      onTitle={(e) => void openVersions(c, a, live, e.currentTarget, onShow)}
      titleLabel={`${a.title}, v${a.version}, versions`}
      titleTestId="artifact-cap"
      right={
        <>
          {comments}
          {wide && !alone && (
            <NavButton
              icon="window"
              label="Open in a New Tab"
              onClick={() => window.open(`${artifactPath(project, name)}/full`, "_blank", "noopener")}
              testId="artifact-window"
            />
          )}
          {more}
        </>
      }
      low={
        newer && (
          <button
            type="button"
            className="glass press cap plain newer"
            aria-label={
              picked
                ? `Viewing v${a.version} of ${live.version}. Back to v${live.version}`
                : `Updated to v${live.version}. Show it`
            }
            onClick={() => onShow(live)}
            data-testid={picked ? "artifact-looking-back" : "artifact-updated"}
          >
            {picked ? `Back to v${live.version}` : `Show v${live.version}`}
          </button>
        )
      }
      dock={
        !wide && (
          <Dock>
            <Composer placeholder={sent ? "Sent" : "Comment"} onSend={send} />
          </Dock>
        )
      }
    >
      {page ? (
        <div className="pic1" data-testid="artifact-page">
          <PageView key={a.version} a={a} rowsMs={live.rowsMs} />
        </div>
      ) : err ? (
        <Failed title={a.title} err={err} retry={retry} />
      ) : body?.error ? (
        <Failed title={a.title} err={body.error} />
      ) : (
        body && <KindBody b={body} v={a} m={{ comment: setAt, pin: pinOr, made }} />
      )}
      {at && (
        <CommentPanel
          at={at}
          a={a}
          live={live}
          comments={at.anchor ? said.comments.filter((x) => x.pin === at.anchor) : said.comments}
          thread={thread}
          look={working ? look : undefined}
          onShowLive={() => {
            setAt(undefined);
            onShow(live);
          }}
          onClose={() => setAt(undefined)}
        />
      )}
      {over === "about" && <AboutSheet onClose={() => setOver(undefined)} />}
      {over === "edit" && (
        <EditSheet
          a={a}
          onSaved={() => {
            setOver(undefined);
            setFollow(true);
          }}
          onClose={() => setOver(undefined)}
        />
      )}
    </Page>
  );
}
