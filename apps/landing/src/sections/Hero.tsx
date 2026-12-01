import type { CSSProperties } from "react";
import { product } from "../product.ts";

/** The opening: headline, and the Mac and iPhone films that settle as the page scrolls. */
export function Hero() {
  return (
    <section className="hero band" id="top">
      <div className="in">
        <span className="tagp rv">
          <i />
          iPhone · iPad · Mac · Web
        </span>
        <h1 aria-label="A team of agents. On your own computers.">
          <span aria-hidden="true">
            <i style={{ "--w": "0" } as CSSProperties}>A</i>{" "}
            <i style={{ "--w": "1" } as CSSProperties}>team</i>{" "}
            <i style={{ "--w": "2" } as CSSProperties}>of</i>{" "}
            <i style={{ "--w": "3" } as CSSProperties}>agents.</i>{" "}
            <em>
              <i style={{ "--w": "4" } as CSSProperties}>On</i>{" "}
              <i style={{ "--w": "5" } as CSSProperties}>your</i>{" "}
              <i style={{ "--w": "6" } as CSSProperties}>own</i>{" "}
              <i style={{ "--w": "7" } as CSSProperties}>computers.</i>
            </em>
          </span>
        </h1>
        <p className="lede rv" style={{ "--i": "2" } as CSSProperties}>
          Run them all from your phone.
        </p>
        <div className="stage rv" style={{ "--i": "3" } as CSSProperties} id="stage">
          <figure className="mac">
            <video
              className="film"
              muted
              loop
              playsInline
              preload="none"
              poster="img/m-chat.webp"
              data-src="films/mac.mp4"
              aria-label={`${product} on the Mac, in use`}
            />
          </figure>
          <figure className="phone">
            <video
              className="film"
              muted
              loop
              playsInline
              preload="none"
              poster="img/p-projects.webp"
              data-src="films/hero.mp4"
              aria-label={`${product} on iPhone, in use: a request, a question, a live screen, a merge`}
            />
          </figure>
        </div>
      </div>
      <div className="hero-fade" />
    </section>
  );
}
