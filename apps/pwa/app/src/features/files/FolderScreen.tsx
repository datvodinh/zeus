import { Page } from "../../components/chrome/Page.tsx";
import { folder, parent, readOnly } from "../../components/files/words.ts";
import { AddFile } from "../../components/upload/AddFile.tsx";
import { FolderList } from "./FolderList.tsx";
import { folderPath } from "./list/folderPath.ts";
import { Trash } from "./list/Trash.tsx";

export function FolderScreen({ project, dir }: { project: string; dir: string }) {
  const trash = dir === ".trash";
  return (
    <Page
      kind="list"
      testId="files-page"
      back={folderPath(project, parent(dir))}
      title={folder(dir)}
      right={!trash && !readOnly({ path: dir }) && <AddFile project={project} dir={dir} />}
    >
      {trash ? <Trash project={project} /> : <FolderList project={project} dir={dir} />}
    </Page>
  );
}
