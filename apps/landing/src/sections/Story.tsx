import type { CSSProperties } from "react";

/** One step of the story: its line, and the screen and film that show it. */
export interface StoryStep {
  title: string;
  /** Name of the screen shown before the film plays, as in `img/<poster>.webp`. */
  poster: string;
  /** Name of the film, as in `films/<film>.mp4`. */
  film: string;
}

export interface StoryProps {
  title: string;
  steps: StoryStep[];
  /** Folder of the page's screens and films, with its closing slash. */
  media?: string;
}

/** How it works: the steps beside a pinned phone that plays the film of the active step. */
export function Story({ title, steps, media = "" }: StoryProps) {
  return (
    <section className="story band" id="how">
      <div className="in">
        <div className="sec-h">
          <span className="eye rv">How it works</span>
          <h2 className="big rv" style={{ "--i": "1" } as CSSProperties}>
            {title}
          </h2>
        </div>
        <div className="grid">
          <div className="steps">
            {steps.map((step, i) => (
              <article key={step.film} className={i === 0 ? "step on" : "step"} data-k={i}>
                <span className="n">{String(i + 1).padStart(2, "0")}</span>
                <h3>{step.title}</h3>
                <figure className="phone">
                  <video
                    className="film"
                    muted
                    loop
                    playsInline
                    preload="none"
                    poster={`${media}img/${step.poster}.webp`}
                    data-src={`${media}films/${step.film}.mp4`}
                    aria-label={step.title}
                  />
                </figure>
              </article>
            ))}
          </div>
          <div className="pin" aria-hidden="true">
            <figure className="phone" id="pinph">
              {steps.map((step, i) => (
                <video
                  key={step.film}
                  className={i === 0 ? "film on" : "film"}
                  muted
                  loop
                  playsInline
                  preload="none"
                  poster={`${media}img/${step.poster}.webp`}
                  data-src={`${media}films/${step.film}.mp4`}
                  data-hold="1"
                  aria-label=""
                />
              ))}
            </figure>
          </div>
        </div>
      </div>
    </section>
  );
}
