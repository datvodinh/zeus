import type { FileEntry } from "@app/protocol";
import { removeFile, restoreFile } from "../../../components/files/removing.ts";
import { inGit, useLiveFiles } from "../../../components/files/useFiles.ts";
import { base, parent } from "../../../components/files/words.ts";
import { useClient } from "../../../hooks/useClient.ts";
import { useProjects } from "../../../hooks/useProjects.ts";
import { filePath } from "../../../lib/fileOpen.ts";
import { navigate } from "../../../lib/router.ts";
import { toast } from "../../../lib/toast.ts";

const say = (e: unknown) => toast((e as Error).message);

export function useFile(project: string, path: string, seed: FileEntry | undefined, leave: () => void) {
  const c = useClient();
  const git = inGit(useProjects().projects, project);
  const deleted = path.startsWith(".trash/");
  const list = useLiveFiles(project, { prefix: parent(path), recursive: deleted });
  const found = list.data?.find((e) => e.path === path);
  const entry = list.loaded ? found : (found ?? seed);
  const move = async (to: string, said: string) => {
    try {
      const moved = await c.call("fileMove", { project, from: path, to }, "file");
      navigate(filePath(project, moved.path), true);
      const back = () =>
        void c
          .call("fileMove", { project, from: moved.path, to: path }, "file")
          .then(() => navigate(filePath(project, path), true))
          .catch(say);
      toast(said, "Undo", back);
    } catch (e) {
      say(e);
    }
  };
  const resolve = async (keep: "copy" | "original") => {
    try {
      await c.call("conflictResolve", { project, copyPath: path, keep }, "file");
      toast(keep === "copy" ? "This one is used now" : "The copy is deleted");
      leave();
    } catch (e) {
      say(e);
    }
  };
  const dir = parent(path);
  return {
    entry,
    gone: list.loaded && !entry,
    git,
    deleted,
    resolve,
    moveTo: (to: string) => move(to ? `${to}/${base(path)}` : base(path), `Moved to ${to || "Files"}`),
    rename: (name: string) => move(dir ? `${dir}/${name}` : name, "Renamed"),
    remove: () => {
      if (!entry) return;
      removeFile(c, project, entry);
      leave();
    },
    restore: async () => (await restoreFile(c, project, path)) && leave(),
  };
}
