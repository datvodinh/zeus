import type { Project } from "@app/protocol";
import { Row, Rows, Toggle } from "@app/ui";
import { useState } from "react";
import { Popup } from "../../../components/form/Popup.tsx";
import { SavedTitle, SavedWords } from "../../../components/form/SavedField.tsx";
import { Face } from "../../../components/glass/index.ts";
import { countWord } from "../../../components/machines/ApproveGroups.tsx";
import { accessOf } from "../../../components/machines/machineAccess.ts";
import { flagProject } from "../../../components/menu/rows.ts";
import { RepositorySheet } from "../../../components/repository/RepositorySheet.tsx";
import { useClient, useView } from "../../../hooks/useClient.ts";
import { useProjects } from "../../../hooks/useProjects.ts";
import { navigate } from "../../../lib/router.ts";
import type { ProjectEdit } from "./useProjectEdit.ts";

export type Part = "look" | "machines" | "host";

const seen = [
  { value: "project", label: "The whole project" },
  { value: "tree", label: "Their own work" },
];

export function Main({
  p,
  edit,
  onOpen,
  onClose,
}: {
  p: Project;
  edit: ProjectEdit;
  onOpen: (part: Part) => void;
  onClose: () => void;
}) {
  const c = useClient();
  const { reload } = useProjects();
  const [choosing, setChoosing] = useState(false);
  const { machines } = useView(["fleet"], (x) => x.core.fleet());
  const computers = machines.filter((m) => m.status === "approved" && m.role !== "capability");
  const open = computers.filter((m) => accessOf(p, m.id) === "always").length;
  const host = machines.find((m) => m.id === p.coordinatorMachine)?.name || p.lostWith || "None";
  const code =
    p.repository ||
    (p.repos.length === 1 ? p.repos[0] : p.repos.length ? `${p.repos.length} repositories` : "None");
  const asks = !p.repository && !p.lostWith;
  return (
    <>
      <div className="who">
        <button
          type="button"
          className="press"
          aria-label="Look"
          onClick={() => onOpen("look")}
          data-testid="project-look"
        >
          <Face look={edit.look} whole />
        </button>
        <SavedTitle
          label="Name"
          value={edit.name}
          onSave={(name) => edit.save({ name })}
          testId="project-name"
        />
      </div>
      <SavedWords
        label="How should I work here?"
        value={edit.instructions}
        onSave={(instructions) => edit.save({ instructions })}
        testId="project-instructions"
      />
      <Rows>
        <Row
          label="Code"
          value={code}
          go={asks}
          onClick={asks ? () => setChoosing(true) : undefined}
          testId="project-code"
        />
        <Row label="Runs on" value={host} go onClick={() => onOpen("host")} testId="project-coordinator" />
        {computers.length > 0 && (
          <Row
            label="Machines"
            value={<span className="num">{countWord(open, computers.length)}</span>}
            go
            onClick={() => onOpen("machines")}
            testId="project-machines"
          />
        )}
        <Row
          label="Threads can read"
          right={
            <Popup
              label="Threads can read"
              value={edit.visibility}
              options={seen}
              onChange={(sessionVisibility) => edit.save({ sessionVisibility })}
              testId="project-visibility"
            />
          }
        />
      </Rows>
      <Rows>
        <Row
          label="Mute"
          right={
            <Toggle
              on={p.muted}
              label="Mute"
              onChange={(muted) => void flagProject(c, p, { muted }, reload)}
              testId="project-mute"
            />
          }
        />
        <Row
          label="Archive"
          danger
          onClick={() => {
            onClose();
            navigate("/", true);
            void flagProject(c, p, { archived: true }, reload, "Archived");
          }}
          testId="project-archive"
        />
      </Rows>
      {choosing && <RepositorySheet project={p} onClose={() => setChoosing(false)} />}
    </>
  );
}
