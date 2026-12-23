import { useProjects } from "../../../hooks/useProjects.ts";
import { navigate } from "../../../lib/router.ts";

export function ArchivedEntry() {
  const { archived = [] } = useProjects();
  if (archived.length === 0) return null;
  return (
    <button
      type="button"
      className="archived-entry rowpress t-sub"
      onClick={() => navigate("/archived")}
      data-testid="archived-entry"
    >
      Archived <span className="num">{archived.length}</span>
    </button>
  );
}
