import { Icon } from "@app/ui";
import { useView } from "../../hooks/useClient.ts";
import { navigate, usePath } from "../../lib/router.ts";

/**
 * The threads button at the window's right edge (design system 40, mac-spec v1.1.2): it opens the pane with the
 * project's Overview, and closes it again. A 9 dot in the accent while a question is open or a thread needs you;
 * the open pane fills the circle at 20%.
 */
export function ThreadsButton({ project }: { project: string }) {
  const path = usePath();
  const open = path !== `/p/${project}`;
  const chat = useView([`chat:${project}`], (c) => c.core.chat(project));
  const dot =
    chat.threads.some((t) => t.state === "needs_you") ||
    chat.items.some((i) => i.type === "question" && i.question.state === "open");
  return (
    <button
      type="button"
      className={open ? "gbtn glass threads-btn on" : "gbtn glass threads-btn"}
      aria-label={dot ? "Threads, one asks" : "Threads"}
      aria-pressed={open}
      title={open ? "Hide Threads" : "Show Threads"}
      onClick={() => navigate(open ? `/p/${project}` : `/p/${project}/threads`)}
      data-testid="open-threads"
    >
      <Icon name="checklist" />
      {dot && <span className="ndot" data-testid="needs-you-dot" />}
    </button>
  );
}
