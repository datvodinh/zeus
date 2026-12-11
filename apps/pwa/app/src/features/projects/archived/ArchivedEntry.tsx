import { Cell } from "@app/ui";
import { useProjects } from "../../../hooks/useProjects.ts";
import { navigate } from "../../../lib/router.ts";

/** The last row of Projects on the phone: Archived with the count, shown only when there are archived projects. */
export function ArchivedEntry() {
  const { archived = [] } = useProjects();
  if (archived.length === 0) return null;
  return (
    <div className="grp">
      <Cell
        title="Archived"
        value={archived.length}
        accessory="chevron"
        onClick={() => navigate("/archived")}
        testId="archived-entry"
      />
    </div>
  );
}
