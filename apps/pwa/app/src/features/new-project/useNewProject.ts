import { lookKey } from "@app/ui";
import { useState } from "react";
import { freshLook } from "../../components/look/index.ts";
import { useClient, useLoad, useView } from "../../hooks/useClient.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { useRepositoryChoice } from "./useRepositoryChoice.ts";
import { createFailed, hostsOf } from "./words.ts";

export function useNewProject(onCreated: (id: string) => void) {
  const c = useClient();
  const { machines } = useView(["fleet"], (x) => x.core.fleet());
  const joined = machines.filter((m) => m.status === "approved").length;
  const repos = useLoad((x) => x.call("repoList", {}, "repos"), [joined]);
  const reach = useLoad((x) => x.call("repositoryList", {}, "repositories"), []);
  const picked = useRepositoryChoice(reach.data);
  const { projects, archived = [] } = useProjects();
  const [look, setLook] = useState(() => freshLook(projects));
  const [chosen, setChosen] = useState("");
  const [failed, setFailed] = useState("");
  const [busy, setBusy] = useState(false);
  const { name, repository, clash } = picked;
  const holds = (repo: string) => repos.data?.items.find((r) => r.repo === repo)?.machines ?? [];
  const { hosts, first } = hostsOf(machines);
  const near = hosts.find((m) => m.online && holds(picked.repo).includes(m.id))?.id;
  const host = hosts.some((m) => m.id === chosen) ? chosen : (near ?? first);
  const ready = !!name.trim() && !!host && !!repository && !clash && !busy;

  const code = () => {
    if (reach.data && !reach.data.app) return "Needs the GitHub App";
    if (reach.error && !reach.data) return "Couldn’t load";
    return repository || (picked.fresh.owner ? "New repository" : "Choose");
  };
  return {
    picked,
    reach,
    look,
    setLook,
    hosts,
    host,
    setHost: setChosen,
    joined,
    busy,
    ready,
    code: code(),
    wrong: clash ? `${repository} already exists. Pick it under Code, or use another name.` : failed,
    computers: (repo: string) => {
      const on = machines.filter((m) => holds(repo).includes(m.id));
      const off = on.length > 0 && !on.some((m) => m.online);
      return [...on.map((m) => m.name), ...(off ? ["offline"] : [])].join(", ");
    },
    usedBy: (id: string) => [...projects, ...archived].find((p) => p.id === id)?.name ?? "",
    create: async () => {
      if (!ready) return;
      setBusy(true);
      setFailed("");
      try {
        const r = await c.call(
          "projectCreate",
          {
            name: name.trim(),
            instructions: "",
            repository,
            makeRepository: !picked.repo,
            machines: [],
            coordinatorMachine: host,
            avatar: lookKey(look),
          },
          "project",
        );
        onCreated(r.project?.id ?? "");
      } catch (e) {
        setFailed(createFailed(e, repository));
      } finally {
        setBusy(false);
      }
    },
  };
}

export type Draft = ReturnType<typeof useNewProject>;
