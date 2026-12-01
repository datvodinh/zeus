import type { CSSProperties } from "react";

/** How it works: five steps beside a pinned phone that plays the film of the active step. */
export function Story() {
  return (
    <section className="story band" id="how">
      <div className="in">
        <div className="sec-h">
          <span className="eye rv">How it works</span>
          <h2 className="big rv" style={{ "--i": "1" } as CSSProperties}>
            One message in. Finished work out.
          </h2>
        </div>
        <div className="grid">
          <div className="steps">
            <article className="step on" data-k="0">
              <span className="n">01</span>
              <h3>Say what you want.</h3>
              <figure className="phone">
                <video
                  className="film"
                  muted
                  loop
                  playsInline
                  preload="none"
                  poster="img/p-projects.webp"
                  data-src="films/say.mp4"
                  aria-label="Say what you want."
                />
              </figure>
            </article>
            <article className="step" data-k="1">
              <span className="n">02</span>
              <h3>The coordinator staffs it.</h3>
              <figure className="phone">
                <video
                  className="film"
                  muted
                  loop
                  playsInline
                  preload="none"
                  poster="img/p-chat.webp"
                  data-src="films/staff.mp4"
                  aria-label="The coordinator staffs it."
                />
              </figure>
            </article>
            <article className="step" data-k="2">
              <span className="n">03</span>
              <h3>Agents ask. They don't nag.</h3>
              <figure className="phone">
                <video
                  className="film"
                  muted
                  loop
                  playsInline
                  preload="none"
                  poster="img/p-ask.webp"
                  data-src="films/ask.mp4"
                  aria-label="Agents ask. They don't nag."
                />
              </figure>
            </article>
            <article className="step" data-k="3">
              <span className="n">04</span>
              <h3>See what they see.</h3>
              <figure className="phone">
                <video
                  className="film"
                  muted
                  loop
                  playsInline
                  preload="none"
                  poster="img/p-chat.webp"
                  data-src="films/see.mp4"
                  aria-label="See what they see."
                />
              </figure>
            </article>
            <article className="step" data-k="4">
              <span className="n">05</span>
              <h3>Ship from the chat.</h3>
              <figure className="phone">
                <video
                  className="film"
                  muted
                  loop
                  playsInline
                  preload="none"
                  poster="img/p-g-chat.webp"
                  data-src="films/ship.mp4"
                  aria-label="Ship from the chat."
                />
              </figure>
            </article>
          </div>
          <div className="pin" aria-hidden="true">
            <figure className="phone" id="pinph">
              <video
                className="film on"
                muted
                loop
                playsInline
                preload="none"
                poster="img/p-projects.webp"
                data-src="films/say.mp4"
                data-hold="1"
                aria-label=""
              />
              <video
                className="film"
                muted
                loop
                playsInline
                preload="none"
                poster="img/p-chat.webp"
                data-src="films/staff.mp4"
                data-hold="1"
                aria-label=""
              />
              <video
                className="film"
                muted
                loop
                playsInline
                preload="none"
                poster="img/p-ask.webp"
                data-src="films/ask.mp4"
                data-hold="1"
                aria-label=""
              />
              <video
                className="film"
                muted
                loop
                playsInline
                preload="none"
                poster="img/p-chat.webp"
                data-src="films/see.mp4"
                data-hold="1"
                aria-label=""
              />
              <video
                className="film"
                muted
                loop
                playsInline
                preload="none"
                poster="img/p-g-chat.webp"
                data-src="films/ship.mp4"
                data-hold="1"
                aria-label=""
              />
            </figure>
          </div>
        </div>
      </div>
    </section>
  );
}
