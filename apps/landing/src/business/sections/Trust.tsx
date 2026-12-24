import type { CSSProperties } from "react";
import { Glass } from "../../glass/Glass.tsx";
import { product } from "../../product.ts";
import { MEDIA } from "../content.ts";
import { Mark } from "./Marks.tsx";

/** A chip for something the service does not keep: struck out, with a "no" sign. */
function NotKept({ what }: { what: string }) {
  return (
    <li className="no">
      <svg viewBox="0 0 24 24" aria-hidden="true">
        <circle cx="12" cy="12" r="8.5" />
        <path d="M6 18 18 6" />
      </svg>
      <s>{what}</s>
    </li>
  );
}

/** Trust: you on your phone, the service in the middle keeping nothing, and your own computers holding the work. */
export function Trust() {
  return (
    <section className="yours band" id="trust">
      <div className="in">
        <div className="sec-h">
          <span className="eye rv">Trust</span>
          <h2 className="big rv" style={{ "--i": "1" } as CSSProperties}>
            Your work stays on your computers.
          </h2>
        </div>
        <div
          className="dia vault rv"
          role="img"
          aria-label={`Diagram: you reach ${product} from your phone, and ${product} connects you to your own computers. ${product} keeps no conversations and no passwords, and holds a backup only you can open. Your project lives on your office Mac, a spare PC takes over if it stops, and a server adds more hands on demand.`}
        >
          <div className="vz">
            <span className="vl">You, anywhere</span>
            <figure className="phone">
              <img loading="lazy" src={`${MEDIA}img/p-chat.webp`} width={804} height={1748} alt="" />
            </figure>
          </div>
          <div className="wire">
            <i />
            <i />
          </div>
          <div className="vz mid">
            <div className="vm">
              <Glass large follow />
            </div>
            <b className="vn">{product}</b>
            <ul>
              <NotKept what="Your conversations" />
              <NotKept what="Your passwords" />
              <li>
                <svg viewBox="0 0 24 24" aria-hidden="true">
                  <rect x="5" y="10.5" width="14" height="9.5" rx="2.5" />
                  <path d="M8.5 10.500V8a3.500 3.500 0 0 1 7 0v2.500" />
                </svg>
                A backup only you can open
              </li>
            </ul>
          </div>
          <div className="wire">
            <i />
            <i />
          </div>
          <div className="vz pcs">
            <span className="vl">Your computers</span>
            <div className="pc key">
              <Mark name="apple" />
              <div>
                <b>Office Mac</b>
                <small>Your project lives here</small>
              </div>
            </div>
            <div className="pc">
              <Mark name="windows" />
              <div>
                <b>Shop PC</b>
                <small>A spare that takes over</small>
              </div>
            </div>
            <div className="pc">
              <Mark name="linux" />
              <div>
                <b>Server</b>
                <small>More hands on demand</small>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}
