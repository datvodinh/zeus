import { Icon } from "@app/ui";
import { MochiAvatar } from "../../components/mochi/Avatar.tsx";
import { useProjects } from "../../hooks/useProjects.ts";

/** A row's or a page's avatar: the project's Mochi, or a computer for what has no project. */
export function ItemAvatar({ project, size }: { project: string; size: number }) {
  const { projects } = useProjects();
  const p = project ? projects.find((x) => x.id === project) : undefined;
  if (!project) return <Icon name="monitor" size="s" />;
  return <MochiAvatar id={project} avatar={p?.avatar} size={size} />;
}

/** The top of an item's page: the avatar, the project and where it comes from, the age, then the ask. */
export function ItemHead({
  project,
  projectName,
  from,
  age,
  title,
  amount,
}: {
  project: string;
  projectName: string;
  from: string;
  age: string;
  title: string;
  amount?: boolean;
}) {
  return (
    <>
      <div className="ihead" data-testid="item-head">
        <span className="iav">
          <ItemAvatar project={project} size={36} />
        </span>
        <span className="iwho">
          <b>{projectName}</b>
          {from && <span>{from}</span>}
        </span>
        <span data-age="">{age}</span>
      </div>
      <h1 className={amount ? "ititle amt" : "ititle"} data-testid="item-title">
        {title}
      </h1>
    </>
  );
}
