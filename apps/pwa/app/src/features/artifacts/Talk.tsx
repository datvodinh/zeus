import type { ArtifactCommentVm } from "@app/client";
import type { Look } from "@app/ui";
import { Face, work } from "../../components/glass/index.ts";
import { markdown } from "../../feed/Markdown.tsx";
import { useAuth } from "../../hooks/useAuth.ts";
import { mark } from "../../lib/format.ts";

function Said({ c, named }: { c: ArtifactCommentVm; named: boolean }) {
  const { auth } = useAuth();
  const mine = !c.authorName || c.authorName === auth.name;
  const about = [named && c.anchor ? c.label : "", c.toAgent ? "" : "Note", mark(c.createdMs)];
  return (
    <>
      <div className={mine ? "me" : "card says voice"} data-testid="comment">
        {!mine && <b className="t-small t2 block">{c.authorName}</b>}
        {c.text}
      </div>
      <p className={mine ? "said-at mine" : "said-at"}>{about.filter(Boolean).join(", ")}</p>
    </>
  );
}

export function Talk({
  comments,
  thread,
  look,
  named,
}: {
  comments: ArtifactCommentVm[];
  thread: string;
  look?: Look;
  named: boolean;
}) {
  return (
    <div className="talk" data-testid="comment-thread">
      {comments.map((c) => (
        <section key={c.id}>
          <Said c={c} named={named} />
          {c.answers.map((x) => (
            <div key={x.id} className="card says voice" data-testid="comment-answer">
              {markdown(x.text)}
            </div>
          ))}
          {c.answeredIn > 0 && <p className="said-at">Changed in v{c.answeredIn}</p>}
          {look && c.toAgent && !c.answered && (
            <div className="alive live">
              <span className="mochi">
                <Face look={{ ...look, item: work.write.item }} mood={work.write.mood} hand />
              </span>
              <span className="aw one">{thread} is on it</span>
            </div>
          )}
        </section>
      ))}
    </div>
  );
}
