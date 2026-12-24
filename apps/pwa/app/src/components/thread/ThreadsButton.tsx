import { useView } from "../../hooks/useClient.ts";
import { navigate } from "../../lib/router.ts";
import { stateOf } from "./state.ts";

export function ThreadsButton({ project }: { project: string }) {
  const threads = useView([`chat:${project}`], (c) => c.core.threads(project));
  const n = threads.filter((t) => stateOf(t) === "busy").length;
  return (
    <button
      type="button"
      className="glass ib press"
      aria-label={n ? `Threads, ${n} at work` : "Threads"}
      onClick={() => navigate(`/p/${project}/threads`)}
      data-testid="open-threads"
    >
      <svg className="i count" viewBox="0 0 24 24" aria-hidden="true">
        <rect x="3.6" y="3.6" width="16.8" height="16.8" rx="5.4" />
        {n > 0 ? (
          <text x="12" y="16.2">
            {n}
          </text>
        ) : (
          <path d="M8.2 9.9h7.6M8.2 14.1h4.8" />
        )}
      </svg>
    </button>
  );
}
