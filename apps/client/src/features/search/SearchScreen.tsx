// Search (phone tab bar): projects and threads by name.
import { Icon } from "@app/ui";
import { useState } from "react";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { Grp } from "../../components/form/Grp.tsx";
import { MCell } from "../../components/form/MCell.tsx";
import { stateLine } from "../../components/thread/stateLine.ts";
import { useAllThreads, useProjects } from "../../hooks/useProjects.ts";
import { navigate } from "../../lib/router.ts";

export function SearchScreen() {
  const { projects } = useProjects();
  const threads = useAllThreads();
  const [q, setQ] = useState("");
  const k = q.trim().toLowerCase();
  const ps = k ? projects.filter((p) => p.name.toLowerCase().includes(k)) : [];
  const ts = k ? threads.filter((t) => t.title.toLowerCase().includes(k)).slice(0, 30) : [];
  return (
    <>
      <Tbar large title="Search" />
      <div className="col vs" style={{ padding: "0 16px 120px", gap: 22 }} data-testid="search">
        <label
          className="row"
          style={{
            gap: 8,
            height: 44,
            borderRadius: 22,
            background: "var(--fill3)",
            padding: "0 14px",
            color: "var(--l2)",
          }}
        >
          <Icon name="search" size="s" />
          <input
            aria-label="Search"
            placeholder="Projects and threads"
            value={q}
            onChange={(e) => setQ(e.target.value)}
            style={{ flex: 1, minWidth: 0, fontSize: 17, color: "#fff", outline: "none" }}
            // biome-ignore lint/a11y/noAutofocus: the screen is for typing
            autoFocus
          />
        </label>
        {ps.length > 0 && (
          <Grp head="Projects">
            {ps.map((p) => (
              <MCell
                key={p.id}
                label={p.name}
                onClick={() => navigate(`/p/${p.id}`)}
                testId="search-project"
              />
            ))}
          </Grp>
        )}
        {ts.length > 0 && (
          <Grp head="Threads">
            {ts.map((t) => (
              <MCell
                key={t.id}
                label={t.title}
                value={stateLine(t)}
                onClick={() => navigate(`/t/${t.id}`)}
                testId="search-thread"
              />
            ))}
          </Grp>
        )}
      </div>
    </>
  );
}
