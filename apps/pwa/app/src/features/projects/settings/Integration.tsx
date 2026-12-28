import type { Integration as Branch } from "@app/protocol";
import { Row, Rows } from "@app/ui";
import { useState } from "react";
import { useClient, useLoad } from "../../../hooks/useClient.ts";
import { count } from "../../../lib/format.ts";
import { closeProjectSettings } from "../../../lib/projectSettings.ts";
import { navigate } from "../../../lib/router.ts";
import { toast } from "../../../lib/toast.ts";

export function Integration({ project, repository }: { project: string; repository: string }) {
  const { data: it, reload } = useLoad(
    (x) => x.call("integrationGet", { project }, "integration"),
    [project],
  );
  return (
    <Rows testId="integration">
      <Row label="Code" value={repository} testId="project-code" />
      {it && <Ahead project={project} it={it} reload={reload} />}
    </Rows>
  );
}

function Ahead({ project, it, reload }: { project: string; it: Branch; reload: () => void }) {
  const c = useClient();
  const [busy, setBusy] = useState(false);
  const open = (repo: string, n: number) => {
    closeProjectSettings();
    navigate(`/p/${project}/pr/${repo}/${n}`);
  };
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
  return (
    <>
      {it.ahead > 0 && (
        <Row label={`${count(it.ahead, "commit")} not in ${it.base} yet`} testId="integration-ahead" />
      )}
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
            label={busy ? "Opening a pull request" : `Open a pull request into ${it.base}`}
            disabled={busy}
            onClick={() => void propose()}
            testId="integration-propose"
          />
        )
      )}
    </>
  );
}
