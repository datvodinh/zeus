import type { Project } from "@app/protocol";
import { cx, IconButton, useDesk } from "@app/ui";
import { type CSSProperties, useLayoutEffect, useState } from "react";
import { LookPicker } from "../../../components/look/index.ts";
import { Popover } from "../../../components/overlays/Popover.tsx";
import { useProjects } from "../../../hooks/useProjects.ts";
import {
  closeProjectSettings,
  openProjectSettings,
  useProjectSettings,
} from "../../../lib/projectSettings.ts";
import { match, navigate, usePath } from "../../../lib/router.ts";
import { Machines } from "./Machines.tsx";
import { Main, type Part } from "./Main.tsx";
import { Reads } from "./Reads.tsx";
import { useProjectEdit } from "./useProjectEdit.ts";

const titles: Record<Part, string> = { look: "Appearance", machines: "Machines", reads: "Also reads" };

export function ProjectSettingsHost() {
  const project = useProjectSettings();
  const path = usePath();
  const p = useProjects().projects.find((x) => x.id === project);
  const [from, setFrom] = useState<HTMLElement | null>(null);
  const [first, setFirst] = useState<Part>();
  const address = match("/p/:project/settings", path) ?? match("/p/:project/settings/:part", path);
  const asked = useDesk() ? address?.project : undefined;
  const part = address?.part === "machines" || address?.part === "reads" ? address.part : undefined;
  useLayoutEffect(() => {
    if (!asked) return;
    setFirst(part);
    navigate(`/p/${asked}`, true);
    openProjectSettings(asked);
  }, [asked, part]);
  useLayoutEffect(() => (project ? () => setFirst(undefined) : undefined), [project]);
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
      <Parts key={p.id} p={p} first={first} />
    </Popover>
  );
}

function Parts({ p, first }: { p: Project; first: Part | undefined }) {
  const [part, setPart] = useState(first);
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
      {part === "machines" && <Machines p={p} />}
      {part === "reads" && <Reads p={p} />}
    </div>
  );
}
