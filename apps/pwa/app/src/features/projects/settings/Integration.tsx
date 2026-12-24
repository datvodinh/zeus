import { Row, Rows } from "@app/ui";
import { useState } from "react";
import { useClient, useLoad } from "../../../hooks/useClient.ts";
import { count } from "../../../lib/format.ts";
import { navigate } from "../../../lib/router.ts";
import { toast } from "../../../lib/toast.ts";

export function Integration({ project }: { project: string }) {
  const c = useClient();
  const { data: it, reload } = useLoad(
    (x) => x.call("integrationGet", { project }, "integration"),
    [project],
  );
  const [busy, setBusy] = useState(false);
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
      reload();
    }
  };
  const pull = it.pullRequest;
  const ahead = count(it.ahead, "commit");
  return (
    <Rows head="Integration branch" testId="integration">
      <Row label={it.branch} mono testId="integration-branch" />
      <Row
        label={`Ahead of ${it.base}`}
        value={it.ahead > 0 ? ahead : "Up to date"}
        testId="integration-ahead"
      />
      {pull ? (
        <Row
          label={`Merge into ${it.base}`}
          value={`#${pull.number}`}
          go
          onClick={() => open(it.repository, pull.number)}
          testId="integration-pull"
        />
      ) : (
        it.ahead > 0 && (
          <Row
            label={busy ? "Opening a pull request" : `Propose a merge into ${it.base}`}
            disabled={busy}
            onClick={() => void propose()}
            testId="integration-propose"
          />
        )
      )}
    </Rows>
  );
}
