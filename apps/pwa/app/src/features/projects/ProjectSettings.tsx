import { Sheet } from "@app/ui";
import { useState } from "react";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { Popup } from "../../components/form/Popup.tsx";
import { SheetFoot } from "../../components/form/SheetFoot.tsx";
import { avatarOf } from "../../components/mochi/Avatar.tsx";
import { useClient, useView } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { closeProjectSettings, useProjectSettings } from "../../lib/projectSettings.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { MascotPicker } from "./MascotPicker.tsx";

/** Draws the project's Settings when the chat's capsule opened them. */
export function ProjectSettingsHost() {
  const project = useProjectSettings();
  if (!project) return null;
  return <ProjectSettings key={project} project={project} onClose={closeProjectSettings} />;
}

// Copies ProjectSettingsScreens.swift: name, instructions, which threads see each other, the coordinator's computer
// and the Mascot, saved together with project.update.
export function ProjectSettings({ project, onClose }: { project: string; onClose: () => void }) {
  const c = useClient();
  const { projects, reload } = useProjects();
  const fleet = useView(["fleet"], (c) => c.core.fleet());
  const p = projects.find((x) => x.id === project);
  const start = avatarOf(project, p?.avatar);
  const [name, setName] = useState(p?.name ?? "");
  const [instructions, setInstructions] = useState(p?.instructions ?? "");
  const [visibility, setVisibility] = useState(p?.sessionVisibility || "project");
  const [look, setLook] = useState(start.look);
  const [tone, setTone] = useState(start.tone);
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState("");
  const dirty =
    !!p &&
    (p.name !== name ||
      p.instructions !== instructions ||
      (p.sessionVisibility || "project") !== visibility ||
      start.look !== look ||
      start.tone !== tone);
  const save = async () => {
    if (!p) return;
    setBusy(true);
    setErr("");
    try {
      await c.request("projectUpdate", {
        id: p.id,
        name: name.trim(),
        instructions,
        repos: p.repos,
        machines: p.machines,
        sessionVisibility: visibility,
        icon: p.icon,
        color: p.color,
        avatar: `${look}-${tone}`,
      });
      reload();
      toast("Saved");
      onClose();
    } catch (e) {
      setErr((e as Error).message);
    } finally {
      setBusy(false);
    }
  };
  const coordinator = fleet.machines.find((m) => m.id === p?.coordinatorMachine)?.name ?? "";
  return (
    <Sheet title="Settings" onClose={onClose}>
      <div className="col" style={{ gap: 22 }} data-testid="project-settings">
        <Grp head="Name">
          <div className="mcell">
            <input
              className="field-in"
              style={{ textAlign: "left" }}
              aria-label="Name"
              value={name}
              onChange={(e) => setName(e.target.value)}
              data-testid="project-name"
            />
          </div>
        </Grp>
        <Grp head="Instructions">
          <div className="col" style={{ padding: "14px 16px" }}>
            <textarea
              className="field-in"
              aria-label="Instructions"
              placeholder="How the coordinator should work here"
              rows={3}
              value={instructions}
              onChange={(e) => setInstructions(e.target.value)}
              data-testid="project-instructions"
            />
          </div>
        </Grp>
        <Grp>
          <MCell
            label="Threads See"
            right={
              <Popup
                label="Threads See"
                value={visibility}
                onChange={setVisibility}
                options={[
                  { value: "tree", label: "Own thread tree" },
                  { value: "project", label: "Whole project" },
                ]}
                testId="project-visibility"
              />
            }
          />
          {!!p?.repos.length && <MCell label="Repositories" value={p.repos.join(", ")} />}
          <MCell
            label="Coordinator"
            value={coordinator}
            onClick={() => {
              onClose();
              navigate(`/p/${project}/coordinator`);
            }}
            testId="project-coordinator"
          />
        </Grp>
        <Grp head="Mascot">
          <MascotPicker look={look} tone={tone} onLook={setLook} onTone={setTone} />
        </Grp>
        {err && (
          <p className="err" data-testid="project-error">
            {err}
          </p>
        )}
        <SheetFoot
          onBack={onClose}
          primary="Save"
          disabled={!dirty || !name.trim()}
          busy={busy}
          onPrimary={save}
        />
      </div>
    </Sheet>
  );
}
