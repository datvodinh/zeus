import type { ThreadVm } from "@app/client";
import { navigate } from "../../lib/router.ts";
import { OpenSignIn } from "./OpenSignIn.tsx";
import { PlanLine } from "./PlanLine.tsx";
import { ThreadFace } from "./ThreadFace.tsx";

export function ThreadMiniCard({ t }: { t: ThreadVm }) {
  const card = (
    <button
      type="button"
      className="mcard"
      style={{ textAlign: "left" }}
      onClick={() => navigate(`/t/${t.id}`)}
      data-testid="thread-card"
    >
      <span className="face">
        <ThreadFace thread={t} />
      </span>
      <span className="t">
        <b style={{ whiteSpace: "nowrap", overflow: "hidden", textOverflow: "ellipsis" }}>{t.title}</b>
      </span>
      <small style={{ whiteSpace: "nowrap", overflow: "hidden", textOverflow: "ellipsis" }}>
        <PlanLine t={t} />
      </small>
    </button>
  );
  if (!(t.state === "needs_you" && t.signIn)) return card;
  return (
    <div className="col" style={{ gap: 8 }}>
      {card}
      <div className="chips">
        <OpenSignIn t={t} />
      </div>
    </div>
  );
}
