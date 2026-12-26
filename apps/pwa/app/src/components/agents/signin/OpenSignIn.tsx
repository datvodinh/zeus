import { Button } from "@app/ui";
import { useState } from "react";
import { useClient, useView } from "../../../hooks/useClient.ts";
import { keep } from "../../../lib/later.ts";
import { navigate } from "../../../lib/router.ts";
import { toast } from "../../../lib/toast.ts";

/** Leads to the Inbox's card of a sign-in, and asks for a new one when you closed it. */
export function OpenSignIn({ card }: { card: string }) {
  const c = useClient();
  const { logins, loaded } = useView(["inbox"], (x) => x.core.inbox());
  const [asks, setAsks] = useState(false);
  const open = async () => {
    if (loaded && !logins.some((l) => l.id === card)) {
      const [, harness, machine] = card.split(":");
      setAsks(true);
      try {
        await c.request("signInStart", { machine, harness });
      } catch (e) {
        toast((e as Error).message);
        return;
      } finally {
        setAsks(false);
      }
    }
    keep(card);
    navigate(`/inbox/${encodeURIComponent(card)}`);
  };
  return (
    <Button main small disabled={asks} onClick={() => void open()} testId="open-sign-in">
      Sign In
    </Button>
  );
}
