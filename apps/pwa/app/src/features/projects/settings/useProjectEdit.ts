import { stepped } from "@app/client";
import type { Project } from "@app/protocol";
import { type Look, lookKey, lookOf } from "@app/ui";
import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";
import { projectFields } from "../../../components/machines/machineAccess.ts";
import { useClient } from "../../../hooks/useClient.ts";
import { useProjects } from "../../../hooks/useProjects.ts";
import { toast } from "../../../lib/toast.ts";

export interface Edit {
  name?: string;
  instructions?: string;
  sessionVisibility?: string;
  avatar?: string;
}

const RESTS = 400;

const without = (all: Edit, gone: Edit): Edit =>
  Object.fromEntries(Object.entries(all).filter(([k, v]) => gone[k as keyof Edit] !== v));

export interface ProjectEdit {
  name: string;
  instructions: string;
  visibility: string;
  look: Look;
  save: (edit: Edit) => void;
  wear: (look: Look) => void;
}

export function useProjectEdit(p: Project): ProjectEdit {
  const c = useClient();
  const { reload } = useProjects();
  const [over, setOver] = useState<Edit>({});
  const latest = useRef({ p, over });
  const waits = useRef<{ edit: Edit; timer?: ReturnType<typeof setTimeout> }>({ edit: {} });
  useLayoutEffect(() => {
    latest.current = { p, over };
  });
  useEffect(() => {
    setOver((was) =>
      without(was, {
        name: p.name,
        instructions: p.instructions,
        sessionVisibility: p.sessionVisibility,
        avatar: p.avatar,
      }),
    );
  }, [p]);

  const send = useCallback(() => {
    const { edit, timer } = waits.current;
    clearTimeout(timer);
    waits.current = { edit: {} };
    if (Object.keys(edit).length === 0) return;
    const now = latest.current;
    stepped(() => c.request("projectUpdate", { ...projectFields(now.p), ...now.over, ...edit })).then(
      reload,
      (e: Error) => {
        setOver((was) => without(was, edit));
        toast(e.message);
      },
    );
  }, [c, reload]);
  useEffect(() => send, [send]);

  const save = (edit: Edit, rests = 0) => {
    setOver((was) => ({ ...was, ...edit }));
    clearTimeout(waits.current.timer);
    waits.current = { edit: { ...waits.current.edit, ...edit }, timer: setTimeout(send, rests) };
  };
  return {
    name: over.name ?? p.name,
    instructions: over.instructions ?? p.instructions,
    visibility: (over.sessionVisibility ?? p.sessionVisibility) || "project",
    look: lookOf(p.id, over.avatar ?? p.avatar),
    save,
    wear: (look) => save({ avatar: lookKey(look) }, RESTS),
  };
}
