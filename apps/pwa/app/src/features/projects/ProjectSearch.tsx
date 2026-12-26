import { Icon, lookOf } from "@app/ui";
import { useState } from "react";
import { Dock } from "../../components/chrome/Dock.tsx";
import { Page } from "../../components/chrome/Page.tsx";
import { Face } from "../../components/glass/index.ts";
import type { Hit } from "../../components/search/hits.ts";
import { Marked } from "../../components/search/Marked.tsx";
import { openHit } from "../../components/search/openHit.ts";
import { useSearchHits } from "../../components/search/useSearchHits.ts";
import { useProjects } from "../../hooks/useProjects.ts";
import { navigate } from "../../lib/router.ts";

export function ProjectSearch() {
  const [q, setQ] = useState("");
  const groups = useSearchHits(q);
  const nothing = q.trim() !== "" && groups.length === 0;
  return (
    <Page
      kind="list"
      testId="project-search"
      className="seeks"
      left={<span className="void" />}
      dock={
        <Dock>
          <label className="glass dock seek">
            <span className="line">
              <span className="round">
                <Icon name="search" weight={2.2} />
              </span>
              <input
                className="in"
                type="search"
                enterKeyHint="search"
                aria-label="Search"
                placeholder="Search"
                value={q}
                autoFocus
                spellCheck={false}
                autoComplete="off"
                onChange={(e) => setQ(e.target.value)}
              />
              <button
                type="button"
                className="round press"
                aria-label="Close"
                onClick={() => navigate("/", false, true)}
                data-testid="search-close"
              >
                <Icon name="x" size={20} weight={2.3} />
              </button>
            </span>
          </label>
        </Dock>
      }
    >
      {nothing ? (
        <div className="none" data-testid="search-empty">
          <Face mood="search" size={120} large look={{ hat: "classic", color: "clear", item: "magnifier" }} />
          <b className="t-name">Nothing for “{q.trim()}”</b>
        </div>
      ) : (
        <div className="bare">
          {groups.map(([head, hits]) => (
            <section key={head}>
              <h2 className="sec">{head}</h2>
              {hits.map((h) => (
                <Found key={h.id} h={h} q={q} />
              ))}
            </section>
          ))}
        </div>
      )}
    </Page>
  );
}

function Found({ h, q }: { h: Hit; q: string }) {
  const { projects } = useProjects();
  const p = projects.find((x) => x.id === h.project);
  const face = h.mood && h.kind !== "message" && p;
  return (
    <button
      type="button"
      className="thread rowpress"
      onClick={() => openHit(h, q)}
      data-testid={`search-${h.kind}`}
    >
      <span className="w t-strong one">
        <Marked text={h.title} q={q} />
      </span>
      <span className={face ? "r t-sub num mid" : "r t-sub num"}>
        {face ? <Face look={lookOf(p.id, p.avatar)} mood={h.mood} /> : h.mark}
      </span>
      <span className="w t-sub one t2">{h.sub}</span>
    </button>
  );
}
