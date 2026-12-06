import { useState } from "react";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { useClient, useLoad } from "../../hooks/useClient.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";

const commits = (n: number) => (n === 1 ? "1 commit" : `${n} commits`);

/**
 * The project's integration branch (ADR 0009): the coordinator merges its threads' pull requests there, and you merge
 * it into the default branch. Shows how far ahead it is, and opens or goes to that pull request.
 */
export function IntegrationGroup({ project }: { project: string }) {
  const c = useClient();
  const now = useLoad((c) => c.call("integrationGet", { project }, "integration"), [project]);
  const [busy, setBusy] = useState(false);
  const it = now.data;
  if (!it) return null;
  const open = (repo: string, n: number) => navigate(`/p/${project}/pr/${repo}/${n}`);
  const propose = async () => {
    setBusy(true);
    try {
      const r = await c.call("integrationPropose", { project }, "integration");
      if (r.pullRequest) open(r.repository, r.pullRequest.number);
    } catch (e) {
      toast((e as Error).message);
    } finally {
      setBusy(false);
      now.reload();
    }
  };
  const pull = it.pullRequest;
  return (
    <Grp head="Integration" testId="integration">
      <MCell label={it.branch} mono value={it.repository} testId="integration-branch" />
      <MCell
        label={`Ahead of ${it.base}`}
        value={it.ahead > 0 ? commits(it.ahead) : "Up to date"}
        testId="integration-ahead"
      />
      {pull ? (
        <MCell
          label={`Merge into ${it.base}`}
          value={`#${pull.number}`}
          onClick={() => open(it.repository, pull.number)}
          testId="integration-pull"
        />
      ) : (
        it.ahead > 0 && (
          <MCell
            label={busy ? "Opening…" : `Propose merge into ${it.base}`}
            onClick={busy ? undefined : () => void propose()}
            testId="integration-propose"
          />
        )
      )}
    </Grp>
  );
}
