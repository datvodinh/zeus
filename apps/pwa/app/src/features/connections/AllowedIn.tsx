import type { ConnectionUse, CredentialInfo } from "@app/protocol";
import { IconButton, Row, Rows } from "@app/ui";
import { useState } from "react";
import { Confirm } from "../../components/overlays/Confirm.tsx";
import { useClient } from "../../hooks/useClient.ts";
import { credentials } from "../../hooks/useConnections.ts";
import { useNow } from "../../hooks/useNow.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { placeLine, revokeAllWords, revokeWords, schedulesOf, threadsOf } from "./words.ts";

const nameOf = (u: ConnectionUse) => u.title || u.thread || u.schedule;

export function AllowedIn({ c }: { c: CredentialInfo }) {
  const cl = useClient();
  const now = useNow(30_000);
  const [asking, setAsking] = useState<ConnectionUse | "all">();
  const threads = threadsOf(c);
  const schedules = schedulesOf(c);
  const take = async (thread: string) => {
    setAsking(undefined);
    try {
      await cl.request("credentialDisallow", { name: c.name, thread });
    } catch (e) {
      toast((e as Error).message);
    }
    await credentials.read(cl);
  };
  return (
    <Rows
      head="Threads using it"
      note="A thread asks you the first time it needs it, and keeps it until it is done."
      testId="allowed-in"
    >
      {threads.length + schedules.length === 0 && <Row label="None yet" testId="allowed-none" />}
      {threads.map((u) => (
        <Row
          key={u.thread}
          label={nameOf(u)}
          sub={placeLine(u, now)}
          right={
            <IconButton
              icon="x"
              label={`Stop ${nameOf(u)} using it`}
              size={14}
              onClick={() => setAsking(u)}
              testId="revoke-thread"
            />
          }
          testId="allowed-thread"
        />
      ))}
      {schedules.map((u) => (
        <Row
          key={u.schedule}
          label={nameOf(u)}
          sub={placeLine(u, now)}
          go
          onClick={() => navigate(`/p/${u.project}/schedules/${u.schedule}`)}
          testId="allowed-schedule"
        />
      ))}
      {threads.length > 1 && (
        <Row label="Stop Every Thread Using It" danger onClick={() => setAsking("all")} testId="revoke-all" />
      )}
      {asking && (
        <Confirm
          {...(asking === "all" ? revokeAllWords(c) : revokeWords(c.name, nameOf(asking)))}
          act={asking === "all" ? "Stop Every Thread Using It" : "Stop This Thread Using It"}
          onAct={() => void take(asking === "all" ? "" : asking.thread)}
          onClose={() => setAsking(undefined)}
          testId={asking === "all" ? "confirm-revoke-all" : "confirm-revoke"}
        />
      )}
    </Rows>
  );
}
