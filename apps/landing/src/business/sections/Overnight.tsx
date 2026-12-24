import type { CSSProperties } from "react";
import { Glass } from "../../glass/Glass.tsx";
import { product } from "../../product.ts";
import { MEDIA } from "../content.ts";
import { Mark, type MarkName } from "./Marks.tsx";

interface Job {
  name: string;
  /** Where on the night's timeline the work starts and ends, in percent. */
  start: number;
  end: number;
  /** The agent tool that does it. */
  agent: MarkName;
}

const JOBS: Job[] = [
  { name: "Campaign pages", start: 2, end: 34, agent: "claude" },
  { name: "Lead research", start: 8, end: 52, agent: "codex" },
  { name: "Support replies", start: 0, end: 86, agent: "gemini" },
  { name: "March books", start: 30, end: 71, agent: "claude" },
  { name: "Client reports", start: 48, end: 80, agent: "opencode" },
  { name: "Checkout update", start: 22, end: 95, agent: "grok" },
];

/**
 * Around the clock: a timeline from six in the evening to eight in the morning on which the night's work fills
 * and finishes (effects/overnight.ts), beside the film of scheduling it.
 */
export function Overnight() {
  return (
    <section className="nightsec band" id="night">
      <div className="in">
        <div className="sec-h">
          <span className="eye rv">Around the clock</span>
          <h2 className="big rv" style={{ "--i": "1" } as CSSProperties}>
            Leave at six. Done by morning.
          </h2>
        </div>
        <div className="ngrid">
          <div
            className="night rv"
            id="nt"
            role="img"
            aria-label={`An animated timeline from six in the evening to eight in the morning. Six pieces of work, from campaign pages to client reports, run through the night and finish one after another. In the morning ${product} reports that all six are finished.`}
          >
            <div className="nhead">
              <b id="nclk">6:00 PM</b>
              <span>
                <b id="ncnt">0</b>
                {` of ${JOBS.length} done`}
              </span>
            </div>
            <div className="ntl">
              <div className="nax">
                <u />
                <div className="nt-t">
                  <span>6 PM</span>
                  <span>10 PM</span>
                  <span>2 AM</span>
                  <span>6 AM</span>
                </div>
              </div>
              {JOBS.map((job) => (
                <div
                  key={job.name}
                  className="nrow"
                  style={{ "--s": `${job.start}%`, "--e": `${job.end}%` } as CSSProperties}
                >
                  <span>{job.name}</span>
                  <div>
                    <em>
                      <i />
                      <u>
                        <Mark name={job.agent} />
                      </u>
                    </em>
                    <svg viewBox="0 0 24 24" aria-hidden="true">
                      <path d="M5 12.5l4.5 4.5L19 7.5" />
                    </svg>
                  </div>
                </div>
              ))}
              <i className="nhd" id="nhd" />
            </div>
            <div className="ntoast" id="ntoast">
              <Glass theme="light" mood="done" />
              <span>
                <b>Good morning.</b>
                {` ${JOBS.length} finished. 1 question for you.`}
              </span>
            </div>
          </div>
          <figure className="phone rv" style={{ "--i": "1" } as CSSProperties}>
            <video
              className="film"
              muted
              loop
              playsInline
              preload="none"
              poster={`${MEDIA}img/p-agenda.webp`}
              data-src={`${MEDIA}films/sched.mp4`}
              aria-label={`Scheduling work for the night in ${product}`}
            />
          </figure>
        </div>
      </div>
    </section>
  );
}
