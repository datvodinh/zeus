import type { Project } from "@app/protocol";
import { cx, IconButton } from "@app/ui";
import { type CSSProperties, useLayoutEffect, useState } from "react";
import { LookPicker } from "../../../components/look/index.ts";
import { Popover } from "../../../components/overlays/Popover.tsx";
import { useWideWindow } from "../../../hooks/page/useWide.ts";
import { useProjects } from "../../../hooks/useProjects.ts";
import {
  closeProjectSettings,
  openProjectSettings,
  useProjectSettings,
} from "../../../lib/projectSettings.ts";
import { match, navigate, usePath } from "../../../lib/router.ts";
import { MachineAccess } from "./MachineAccess.tsx";
import { Main, type Part } from "./Main.tsx";
import { RunsOn } from "./RunsOn.tsx";
import { useProjectEdit } from "./useProjectEdit.ts";

const titles: Record<Part, string> = { look: "Look", machines: "Machines", host: "Runs on" };

export function ProjectSettingsHost() {
  const project = useProjectSettings();
  const path = usePath();
  const p = useProjects().projects.find((x) => x.id === project);
  const [from, setFrom] = useState<HTMLElement | null>(null);
  const asked = useWideWindow() ? match("/p/:project/settings", path)?.project : undefined;
  useLayoutEffect(() => {
    if (!asked) return;
    navigate(`/p/${asked}`, true);
    openProjectSettings(asked);
  }, [asked]);
  useLayoutEffect(() => {
    const at = project && path.startsWith(`/p/${project}`);
    setFrom(at ? document.querySelector<HTMLElement>('[data-testid="project-name-capsule"]') : null);
    if (project && !at) closeProjectSettings();
  }, [project, path]);
  if (!p || !from) return null;
  return (
    <Popover
      from={from}
      label={`${p.name}, settings`}
      onClose={closeProjectSettings}
      testId="project-settings"
    >
      <Parts key={p.id} p={p} />
    </Popover>
  );
}

function Parts({ p }: { p: Project }) {
  const [part, setPart] = useState<Part>();
  const [moved, setMoved] = useState(false);
  const edit = useProjectEdit(p);
  const go = (to: Part | undefined) => {
    setPart(to);
    setMoved(true);
  };
  return (
    <div
      key={part ?? ""}
      className={cx("pop-part", moved && "moved")}
      style={{ "--way": part ? 1 : -1 } as CSSProperties}
    >
      {part ? (
        <div className="pback">
          <IconButton
            icon="chevL"
            label="Back"
            size={16}
            weight={2.2}
            onClick={() => go(undefined)}
            testId="settings-back"
          />
          <b className="t-strong one">{titles[part]}</b>
        </div>
      ) : (
        <Main p={p} edit={edit} onOpen={go} onClose={closeProjectSettings} />
      )}
      {part === "look" && <LookPicker look={edit.look} onLook={edit.wear} />}
      {part === "machines" && <MachineAccess p={p} />}
      {part === "host" && <RunsOn project={p.id} />}
    </div>
  );
}
