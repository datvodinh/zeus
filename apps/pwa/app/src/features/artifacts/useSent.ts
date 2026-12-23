import type { ArtifactVm, Client } from "@app/client";
import { useEffect, useState } from "react";
import { useClient } from "../../hooks/useClient.ts";
import { toast } from "../../lib/toast.ts";

const SHOWN = 1800;

export const post = (
  c: Client,
  a: ArtifactVm,
  at: { anchor: string; label: string },
  text: string,
  toAgent: boolean,
) =>
  c.call(
    "artifactCommentPost",
    {
      project: a.project,
      name: a.name,
      version: a.version,
      anchor: at.anchor,
      label: at.label,
      text,
      toAgent,
    },
    "artifactComment",
  );

export function useSent(a: ArtifactVm) {
  const c = useClient();
  const [sent, setSent] = useState(false);
  useEffect(() => {
    if (!sent) return;
    const t = setTimeout(() => setSent(false), SHOWN);
    return () => clearTimeout(t);
  }, [sent]);
  const send = async (text: string) => {
    try {
      await post(c, a, { anchor: "", label: a.title }, text, true);
      setSent(true);
    } catch (e) {
      toast((e as Error).message);
      throw e;
    }
  };
  return { sent, send };
}
