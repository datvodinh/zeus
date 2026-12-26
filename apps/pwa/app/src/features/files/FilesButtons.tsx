import { MoreMenu } from "../../components/chrome/MoreMenu.tsx";
import { AddFile } from "../../components/upload/AddFile.tsx";
import { useLoad } from "../../hooks/useClient.ts";
import { navigate } from "../../lib/router.ts";

export function FilesButtons({ project }: { project: string }) {
  const { data } = useLoad((c) => c.call("machineList", {}, "machines"), [], "machines");
  const editor = (data?.machines ?? []).some((m) => m.editor && m.online && m.status === "approved");
  return (
    <>
      {editor && (
        <MoreMenu
          testId="files-more"
          items={[
            {
              label: "Open in Editor",
              onClick: () => navigate(`/p/${project}/editor`),
              testId: "files-editor",
            },
          ]}
        />
      )}
      <AddFile project={project} />
    </>
  );
}
