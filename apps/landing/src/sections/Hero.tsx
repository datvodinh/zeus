import type { CSSProperties } from "react";
import { product } from "../product.ts";

export interface HeroProps {
  /** The small tag above the headline. */
  tag: string;
  /** The headline: its first sentence, and the second one it breaks to. */
  headline: [string, string];
  lede: string;
  /** What the phone's film shows, after the product's name, for a screen reader. */
  phoneFilm: string;
  /** Folder of the page's screens and films, with its closing slash. */
  media?: string;
}

/** One word of the headline. The words rise one after another, in the order of `index`. */
function word(text: string, index: number) {
  return (
    <i key={index} style={{ "--w": String(index) } as CSSProperties}>
      {text}
    </i>
  );
}

/** The opening: headline, and the Mac and iPhone films that settle as the page scrolls. */
export function Hero({ tag, headline, lede, phoneFilm, media = "" }: HeroProps) {
  const first = headline[0].split(" ");
  const second = headline[1].split(" ");
  return (
    <section className="hero band" id="top">
      <div className="in">
        <span className="tagp rv">
          <i />
          {tag}
        </span>
        <h1 aria-label={headline.join(" ")}>
          <span aria-hidden="true">
            {first.flatMap((text, i) => [word(text, i), " "])}
            <em>{second.flatMap((text, i) => [i > 0 ? " " : null, word(text, first.length + i)])}</em>
          </span>
        </h1>
        <p className="lede rv" style={{ "--i": "2" } as CSSProperties}>
          {lede}
        </p>
        <div className="stage rv" style={{ "--i": "3" } as CSSProperties} id="stage">
          <figure className="mac">
            <video
              className="film"
              muted
              loop
              playsInline
              preload="none"
              poster={`${media}img/m-chat.webp`}
              data-src={`${media}films/mac.mp4`}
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
              poster={`${media}img/p-projects.webp`}
              data-src={`${media}films/hero.mp4`}
              aria-label={`${product} on iPhone, in use: ${phoneFilm}`}
            />
          </figure>
        </div>
      </div>
      <div className="hero-fade" />
    </section>
  );
}
