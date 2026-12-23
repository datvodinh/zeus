import type { Project } from "@app/protocol";
import { Button } from "@app/ui";
import { useState } from "react";
import { useClient } from "../../hooks/useClient.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";

export function Lost({ project, onArchived }: { project: Project; onArchived: () => void }) {
  const c = useClient();
  const [going, setGoing] = useState(false);
  const archive = async () => {
    setGoing(true);
    try {
      await c.request("projectFlags", { id: project.id, archived: true });
      onArchived();
      navigate("/");
    } catch (e) {
      toast((e as Error).message);
    } finally {
      setGoing(false);
    }
  };
  return (
    <div className="glass dock asks" data-testid="chat-lost">
      <div className="words">
        <div className="q">{project.lostWith} was removed</div>
        <p className="t-sub t2">
          It kept no copy of {project.name}. What is here is all that is left, and nothing can run in it.
        </p>
      </div>
      <Button main wide disabled={going} onClick={() => void archive()} testId="chat-lost-archive">
        Archive {project.name}
      </Button>
    </div>
  );
}
