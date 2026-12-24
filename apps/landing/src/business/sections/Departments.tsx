import type { CSSProperties } from "react";
import { Glass } from "../../glass/Glass.tsx";
import { Screen, type ScreenKind } from "./Screens.tsx";

interface Department {
  team: string;
  /** What the team gets. */
  outcome: string;
  /** The message that asks for it, typed into the bar above the tiles. */
  ask: string;
  screen: ScreenKind;
}

const DEPARTMENTS: Department[] = [
  {
    team: "Marketing",
    outcome: "Campaign live by Friday.",
    ask: "Launch the spring campaign",
    screen: "web",
  },
  { team: "Sales", outcome: "Every lead researched.", ask: "Research this week’s 200 leads", screen: "rows" },
  { team: "Support", outcome: "Every customer answered.", ask: "Clear the support queue", screen: "chat" },
  { team: "Finance", outcome: "Books closed on day one.", ask: "Close the books for March", screen: "plot" },
  {
    team: "Operations",
    outcome: "Reports that write themselves.",
    ask: "Send every client a weekly report",
    screen: "board",
  },
  { team: "Product", outcome: "Features shipped overnight.", ask: "Ship the new checkout", screen: "doc" },
];

/**
 * What it does: a message bar that types one request after another, and a tile per department that lights when
 * its request lands and shows a tick when the work is done (effects/command.ts).
 */
export function Departments() {
  return (
    <section className="work band" id="work">
      <div className="in">
        <div className="sec-h">
          <span className="eye rv">What it does</span>
          <h2 className="big rv" style={{ "--i": "1" } as CSSProperties}>
            One message. Any department.
          </h2>
        </div>
        <i className="fly" id="fly" aria-hidden="true" />
        <div className="cmdw rv">
          <div className="cmd" aria-hidden="true">
            <Glass mood="write" />
            <span id="cmdt">{DEPARTMENTS[0]?.ask}</span>
            <b>
              <svg viewBox="0 0 24 24" aria-hidden="true">
                <path d="M12 19V5M5.5 11.5 12 5l6.5 6.5" />
              </svg>
            </b>
          </div>
        </div>
        <div className="deps" id="deps">
          {DEPARTMENTS.map((department, i) => (
            <article
              key={department.team}
              className="dep rv"
              style={{ "--i": String(i % 3) } as CSSProperties}
              data-ask={department.ask}
            >
              <Screen kind={department.screen} />
              <span className="eye">{department.team}</span>
              <h3>{department.outcome}</h3>
            </article>
          ))}
        </div>
      </div>
    </section>
  );
}
