import type { Project } from "@app/protocol";
import { useState } from "react";
import { useClient } from "../../hooks/useClient.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";

/** In place of the composer of a project lost with its removed computer (contract 20, D5): what is here is all that
 * is left and nothing can run in it, so the one thing to do is Archive. */
export function Lost({ project, onArchived }: { project: Project; onArchived: () => void }) {
  const c = useClient();
  const [going, setGoing] = useState(false);
  const archive = async () => {
    setGoing(true);
    try {
      await c.request("projectFlags", { id: project.id, archived: true });
      onArchived();
      toast("Archived");
      navigate("/");
    } catch (e) {
      toast((e as Error).message);
    } finally {
      setGoing(false);
    }
  };
  return (
    <div
      data-testid="chat-lost"
      style={{
        margin: "8px 16px 16px",
        padding: "14px 16px",
        borderRadius: 14,
        background: "var(--bg3)",
        color: "var(--l2)",
      }}
    >
      <p style={{ margin: 0 }}>
        {project.lostWith} was removed and kept no copy of {project.name}. What is here is all that is left;
        nothing can run in it.
      </p>
      <div className="row" style={{ marginTop: 10, justifyContent: "flex-end" }}>
        <button
          type="button"
          className="btn"
          disabled={going}
          onClick={() => void archive()}
          data-testid="chat-lost-archive"
        >
          Archive {project.name}
        </button>
      </div>
    </div>
  );
}
