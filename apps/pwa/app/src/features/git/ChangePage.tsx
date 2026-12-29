import { Button, Segmented, useDesk } from "@app/ui";
import { type MouseEvent, useEffect, useRef, useState } from "react";
import { Gone } from "../../components/chrome/Gone.tsx";
import { MoreMenu } from "../../components/chrome/MoreMenu.tsx";
import { NavButton } from "../../components/chrome/NavButton.tsx";
import { Nothing } from "../../components/chrome/Nothing.tsx";
import { Page } from "../../components/chrome/Page.tsx";
import { openMenu, toggles } from "../../components/menu/menu.ts";
import { usePlace } from "../../hooks/page/usePlace.ts";
import { useLook } from "../../hooks/useLook.ts";
import { count } from "../../lib/format.ts";
import { counts } from "../../lib/git.ts";
import { backTo, navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { Checks } from "./Checks.tsx";
import { FileDiff } from "./FileDiff.tsx";
import { MergeButton, useMerge } from "./MergeButton.tsx";
import { type Place, page } from "./places.ts";
import { type Change, useChange } from "./useChange.ts";
import { checksWords, isLive, openAtFirst, pullWords, shortNames, workWords } from "./words.ts";

const threadOf = (c: Change) => c.thread?.id ?? c.pull?.thread ?? "";

const copy = (text: string) =>
  void navigator.clipboard.writeText(text).then(
    () => toast("Copied"),
    () => toast("Couldn’t copy"),
  );

function More({ change, base }: { change: Change; base: string }) {
  const { pull, work } = change;
  const thread = threadOf(change);
  const branch = pull?.head ?? work?.branch;
  if (!pull && !work) return null;
  return (
    <MoreMenu
      testId="change-more"
      items={[
        ...(thread && base !== `/t/${thread}`
          ? [{ label: "Open Thread", onClick: () => navigate(`/t/${thread}`), testId: "change-thread" }]
          : []),
        ...(pull
          ? [
              { label: "Open on GitHub", onClick: () => void window.open(pull.url, "_blank", "noreferrer") },
              { label: "Copy Link", onClick: () => copy(pull.url) },
            ]
          : []),
        ...(branch ? [{ label: "Copy Branch", onClick: () => copy(branch) }] : []),
      ]}
    />
  );
}

function Head({ change, just }: { change: Change; just: boolean }) {
  const { pull, work, thread, checks, denied } = change;
  const [open, setOpen] = useState<boolean>();
  const says = pull && isLive(pull.state) && !denied ? checksWords(pull.checks, checks) : "";
  const shown = says !== "" && checks.length > 0 && (open ?? pull?.checks === "failed");
  const said = pull ? pullWords(pull, just) : work ? workWords(work) : "";
  // The pull request's own word: its files come bit by bit, and of the largest only the first ones.
  const many = pull?.files || change.files.length;
  return (
    <>
      <div className="change-head" data-testid="change-head">
        <h1 className="t-title" data-testid="change-title">
          {pull ? pull.title : thread?.title}
        </h1>
        <p className="t-sub t2" data-testid="change-state">
          {said}
          {says && (pull?.state === "draft" ? ", " : " ")}
          {says &&
            (checks.length ? (
              <button
                type="button"
                className="quiet-link"
                aria-expanded={shown}
                onClick={() => setOpen(!shown)}
                data-testid="checks-row"
              >
                {pull?.state === "draft" ? says.toLowerCase() : says}
              </button>
            ) : (
              <span data-testid="checks-row">{says}</span>
            ))}
          {many > 1 && (
            <span data-testid="change-counts">
              {(says || !said.endsWith(".")) && "."} {count(many, "file")}{" "}
              <span className="num">{counts(change)}</span>
            </span>
          )}
        </p>
      </div>
      {shown && <Checks checks={checks} />}
    </>
  );
}

function Loading() {
  return (
    <div className="card bones" role="status" aria-label="Loading the changes" data-testid="change-loading">
      {["38%", "82%", "64%", "74%", "46%"].map((width) => (
        <span key={width} className="bone" style={{ width }} />
      ))}
    </div>
  );
}

/** What stands after the files that are there: nothing once it is all of them. */
function Rest({ change }: { change: Change }) {
  const some = change.files.length > 0;
  if (change.loaded && some) return null;
  if (change.loaded)
    return (
      <p className="note">{change.work?.source === "none" ? "Nothing was saved" : "No changed files"}</p>
    );
  if (!change.error) return <Loading />;
  return (
    <Nothing
      words={some ? "Couldn’t load the other files" : "Couldn’t load the changes"}
      mood="error"
      size={128}
      testId="change-failed"
    >
      <p className="t-sub t2">{change.error}</p>
      <Button onClick={change.retry} testId="try-again">
        Try Again
      </Button>
    </Nothing>
  );
}

const views = ["One Column", "Side by Side"] as const;

export function ChangePage({ place, path }: { place: Place; path?: string }) {
  const { target } = place;
  const change = useChange(target, place.stream);
  const { project, pull, files, thread } = change;
  const wide = useDesk();
  const alone = usePlace() === "main" && wide;
  const look = useLook(project);
  const [view, setView] = useState<(typeof views)[number]>("One Column");
  const [folds, setFolds] = useState<ReadonlyMap<string, boolean>>(new Map());
  const box = useRef<HTMLDivElement>(null);
  const merge = useMerge(pull, change.reload);

  const first = openAtFirst(files, path);
  const isOpen = (p: string) => folds.get(p) ?? first.has(p);
  const fold = (p: string, open: boolean) => setFolds((m) => new Map(m).set(p, open));
  const names = shortNames(files);

  const jump = (p: string, behavior?: ScrollBehavior) =>
    box.current
      ?.querySelector(`[data-path="${CSS.escape(p)}"]`)
      ?.scrollIntoView({ block: "start", behavior });
  const there = path && files.some((f) => f.path === path) ? path : "";
  useEffect(() => {
    if (there) jump(there);
  }, [there]);

  const list = (e: MouseEvent<HTMLElement>) => {
    const from = e.currentTarget;
    if (!toggles(from)) return;
    openMenu({
      from,
      label: "Files",
      testId: "change-files",
      items: files.map((f) => ({
        label: names.get(f.path) ?? f.path,
        value: counts(f),
        testId: "change-file",
        onSelect: () => {
          fold(f.path, true);
          requestAnimationFrame(() => jump(f.path, "smooth"));
        },
      })),
    });
  };

  if (change.gone) return <Gone what="Thread" home="/" />;
  const number = project && target.kind === "pull" ? `#${target.number}` : "";
  const about = thread?.title || pull?.threadTitle || number;
  return (
    <Page
      testId="change"
      className={alone ? "alone" : undefined}
      back={alone ? undefined : backTo(place.base)}
      title={wide ? "What Changed" : about}
      sub={about}
      face={wide ? undefined : look}
      onTitle={files.length > 1 ? list : undefined}
      titleLabel={`${wide ? "What changed" : about}, ${count(files.length, "file")}`}
      right={
        <>
          {alone && (
            <Segmented
              options={views}
              value={view}
              onChange={setView}
              label="Lines"
              testIds={(v) => (v === "Side by Side" ? "view-split" : "view-column")}
            />
          )}
          {wide && !alone && (
            <NavButton
              icon="window"
              label="Open in a New Tab"
              onClick={() => window.open(`${page(place)}/files`, "_blank", "noopener")}
              testId="expand"
            />
          )}
          <More change={change} base={place.base} />
        </>
      }
      foot={pull && merge.stage !== "none" ? <MergeButton pull={pull} {...merge} /> : undefined}
    >
      <Head change={change} just={merge.stage === "merged"} />
      {files.length > 0 && (
        <div className="diffs" ref={box} data-testid="files">
          {files.map((f) => (
            <FileDiff
              key={f.path}
              file={f}
              name={names.get(f.path) ?? f.path}
              open={isOpen(f.path)}
              onOpen={(open) => fold(f.path, open)}
              split={alone && view === "Side by Side"}
              thread={threadOf(change)}
            />
          ))}
        </div>
      )}
      <Rest change={change} />
    </Page>
  );
}
