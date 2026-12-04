import type { CSSProperties } from "react";
import { product } from "../product.ts";

/** Where data lives: the diagram, the list and the film. */
export function Privacy() {
  return (
    <section className="yours band" id="yours">
      <div className="in">
        <div className="sec-h">
          <span className="eye rv">Where your data lives</span>
          <h2 className="big rv" style={{ "--i": "1" } as CSSProperties}>
            Your machines hold everything. We hold the door.
          </h2>
        </div>
        <div
          className="dia rv"
          role="img"
          aria-label={`Diagram: your apps talk to the ${product} broker, which relays to your own computers. The broker keeps no conversations and no sign-ins. A project's computer holds its history and sign-ins, with a standby computer and workers beside it.`}
        >
          <div className="col">
            <span>Your apps</span>
            <div className="nd">
              <b>iPhone and iPad</b>
            </div>
            <div className="nd">
              <b>Mac</b>
            </div>
            <div className="nd">
              <b>Web</b>
            </div>
          </div>
          <div className="wire">
            <i />
            <i />
          </div>
          <div className="col">
            <span>{product} broker</span>
            <div className="nd">
              <b>Sign-in, pairing, relay</b>
            </div>
            <div className="nd dash">
              <b>No conversations</b>
            </div>
            <div className="nd dash">
              <b>No agent sign-ins</b>
            </div>
            <div className="nd">
              <b>Sealed backup</b>
            </div>
          </div>
          <div className="wire">
            <i />
            <i />
          </div>
          <div className="col">
            <span>Your computers</span>
            <div className="nd key">
              <b>Coordinator computer</b>
            </div>
            <div className="nd">
              <b>Standby</b>
            </div>
            <div className="nd">
              <b>Workers</b>
            </div>
          </div>
        </div>
        <div className="keep">
          <ul>
            <li className="rv">Move a project in two taps.</li>
            <li className="rv" style={{ "--i": "1" } as CSSProperties}>
              A standby that steps in.
            </li>
            <li className="rv" style={{ "--i": "2" } as CSSProperties}>
              Twelve words only you hold.
            </li>
          </ul>
          <figure className="phone rv">
            <video
              className="film"
              muted
              loop
              playsInline
              preload="none"
              poster="img/p-n-coord.webp"
              data-src="films/data.mp4"
              aria-label="Choosing a project's computer, a standby, and a recovery phrase"
            />
          </figure>
        </div>
      </div>
    </section>
  );
}
