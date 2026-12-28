import { Button, useDesk } from "@app/ui";
import { type MouseEvent, useState } from "react";
import { Gone } from "../../../components/chrome/Gone.tsx";
import { MoreMenu } from "../../../components/chrome/MoreMenu.tsx";
import { NavButton } from "../../../components/chrome/NavButton.tsx";
import { Nothing } from "../../../components/chrome/Nothing.tsx";
import { Page } from "../../../components/chrome/Page.tsx";
import { extOf } from "../../../components/files/kind.ts";
import {
  base,
  download,
  folder,
  line,
  madeBy,
  parent,
  readOnly,
  size,
} from "../../../components/files/words.ts";
import { openMenu, toggles } from "../../../components/menu/menu.ts";
import { AskBox } from "../../../components/upload/AskBox.tsx";
import { usePlace } from "../../../hooks/page/usePlace.ts";
import { useClient } from "../../../hooks/useClient.ts";
import { useProjectName } from "../../../hooks/useProjectName.ts";
import { filePath, useOpenedFile } from "../../../lib/fileOpen.ts";
import { dayTime } from "../../../lib/format.ts";
import { backTo } from "../../../lib/router.ts";
import { toast } from "../../../lib/toast.ts";
import { MarkdownDoc, PdfDoc, PictureDoc, TableDoc, TextDoc } from "./FileDocs.tsx";
import { MoveSheet } from "./MoveSheet.tsx";
import { NameField } from "./NameField.tsx";
import { type Raw, useRaw } from "./raw.ts";
import { useFile } from "./useFile.ts";

export function FilePage({ project, path }: { project: string; path: string }) {
  const c = useClient();
  const wide = useDesk();
  const main = usePlace() === "main" && wide;
  const made = useProjectName(project);
  const seed = useOpenedFile(project, path);
  const [version, setVersion] = useState(seed?.version ?? 0);
  const [over, setOver] = useState<"move" | "rename">();
  const home = `/p/${project}/files`;
  const back = backTo(home, wide ? `/p/${project}` : "");
  const f = useFile(project, path, seed?.entry, back);
  const { raw, err, retry } = useRaw(project, path, version, f.entry?.version ?? 0);
  if (f.gone && err) return <Gone what="File" home={home} />;

  const { entry, deleted } = f;
  const name = base(path);
  const v = version || (entry?.version ?? 0);
  const locked = readOnly({ path, readOnly: entry?.readOnly }) || deleted;
  const versions = async (from: HTMLElement) => {
    if (!toggles(from)) return;
    try {
      const { versions: all } = await c.call("fileVersions", { project, path }, "fileVersions");
      if (all.length < 2 && !locked) return setOver("rename");
      openMenu({
        from,
        testId: "file-versions-sheet",
        label: "Versions",
        items: all.map((x) => ({
          label: `v${x.version}`,
          value: dayTime(Number(x.atMs)),
          on: x.version === v,
          onSelect: () => setVersion(x.version === entry?.version ? 0 : x.version),
          testId: "file-version",
        })),
      });
    } catch (e) {
      toast((e as Error).message);
    }
  };
  const kept = !f.git && !deleted;
  const flat = raw?.kind === "picture" || raw?.kind === "pdf";
  const late = !wide && !flat && !over && !err;
  const more = (
    <MoreMenu
      testId="file-more"
      items={[
        ...(late && kept && v > 1
          ? [
              {
                label: "Versions",
                value: `v${v}`,
                onClick: (from?: HTMLElement) => void (from && versions(from)),
                testId: "file-versions",
              },
            ]
          : []),
        ...(locked
          ? []
          : [
              { label: "Rename", onClick: () => setOver("rename" as const), testId: "file-rename" },
              {
                label: "Move…",
                value: folder(parent(path)),
                onClick: () => setOver("move" as const),
                testId: "file-move",
              },
            ]),
        {
          label: "Download",
          value: entry && size(Number(entry.size)),
          onClick: () => download(project, path, version),
          testId: "file-download",
        },
        ...(locked
          ? []
          : [
              {
                label: "Delete",
                danger: true,
                divider: true,
                onClick: f.remove,
                testId: "file-delete",
              },
            ]),
      ]}
    />
  );
  const title =
    over === "rename" ? (
      <NameField
        name={name}
        onDone={(to) => {
          setOver(undefined);
          if (to !== name) void f.rename(to);
        }}
      />
    ) : (
      name
    );
  const press = (e: MouseEvent<HTMLElement>) =>
    kept ? void versions(e.currentTarget) : locked ? undefined : setOver("rename");
  return (
    <Page
      kind={flat ? "free" : "doc"}
      testId="file-viewer"
      className={main ? "alone" : undefined}
      back={main ? undefined : back}
      close={!wide}
      backLabel={wide ? "Back" : "Close"}
      title={title}
      sub={entry && line([v > 1 ? `v${v}` : "", madeBy(entry, made)])}
      extra={!wide && v > 1 && !over ? `v${v}` : undefined}
      capsule
      late={late}
      onTitle={over || (locked && !kept) ? undefined : press}
      titleLabel={`${name}, ${kept ? "versions" : "rename"}`}
      titleTestId="file-name"
      right={
        <>
          {wide && !main && (
            <NavButton
              icon="window"
              label="Open in a New Tab"
              onClick={() => window.open(`${filePath(project, path)}/full`, "_blank", "noopener")}
              testId="file-window"
            />
          )}
          {more}
        </>
      }
      dock={
        !wide && !deleted && !entry?.conflictOf ? (
          <AskBox
            project={project}
            about={{ path, size: Number(entry?.size ?? 0), mime: entry?.mime ?? "" }}
          />
        ) : undefined
      }
      foot={
        deleted ? (
          <Button wide main onClick={() => void f.restore()} testId="file-restore">
            Restore
          </Button>
        ) : entry?.conflictOf ? (
          <>
            <Button wide main onClick={() => void f.resolve("copy")} testId="file-use-copy">
              Use This One
            </Button>
            <Button wide onClick={() => void f.resolve("original")} testId="file-delete-copy">
              Delete This Copy
            </Button>
          </>
        ) : undefined
      }
    >
      {err ? (
        <Nothing words={`Couldn’t open ${name}`} mood="error" size={128}>
          <p className="t-sub t2">{err}</p>
          <Button onClick={retry} testId="try-again">
            Try Again
          </Button>
        </Nothing>
      ) : (
        raw && (
          <Body
            raw={raw}
            name={name}
            path={path}
            line={seed?.line}
            save={() => download(project, path, version)}
          />
        )
      )}
      {over === "move" && (
        <MoveSheet
          project={project}
          path={path}
          onClose={() => setOver(undefined)}
          onMove={(dir) => {
            setOver(undefined);
            void f.moveTo(dir);
          }}
        />
      )}
    </Page>
  );
}

function Body({
  raw,
  name,
  path,
  line: at,
  save,
}: {
  raw: Raw;
  name: string;
  path: string;
  line?: number;
  save: () => void;
}) {
  switch (raw.kind) {
    case "doc":
      return <MarkdownDoc name={name} text={raw.text} line={at} />;
    case "text":
      return <TextDoc name={name} text={raw.text} line={at} />;
    case "table":
      return at ? (
        <TextDoc name={name} text={raw.text} line={at} />
      ) : (
        <TableDoc name={name} text={raw.text} />
      );
    case "pdf":
      return <PdfDoc src={raw.url} name={name} />;
    case "picture":
      return <PictureDoc src={raw.url} name={name} />;
    case "archive":
    case "other":
      return (
        <Nothing
          words={`No preview for .${extOf(path) || "file"}`}
          item="magnifier"
          size={128}
          testId="file-no-preview"
        >
          <Button onClick={save}>Download</Button>
        </Nothing>
      );
  }
}
