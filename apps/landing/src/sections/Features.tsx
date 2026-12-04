import type { CSSProperties } from "react";

/** The reel of feature films. */
export function Features() {
  return (
    <section className="feat band" id="features">
      <div className="in">
        <div className="sec-h">
          <span className="eye rv">Everything a team needs</span>
          <h2 className="big rv" style={{ "--i": "1" } as CSSProperties}>
            Not a chatbot. A crew with computers.
          </h2>
        </div>
        <div className="reel">
          <figure className="rv" style={{ "--i": "0" } as CSSProperties}>
            <div className="phone">
              <video
                className="film"
                muted
                loop
                playsInline
                preload="none"
                poster="img/p-projects.webp"
                data-src="films/newproj.mp4"
                aria-label="Start a project in seconds."
              />
            </div>
            <figcaption>Start a project in seconds.</figcaption>
          </figure>
          <figure className="rv" style={{ "--i": "1" } as CSSProperties}>
            <div className="phone">
              <video
                className="film"
                muted
                loop
                playsInline
                preload="none"
                poster="img/p-machines.webp"
                data-src="films/machines.mp4"
                aria-label="Pair any computer."
              />
            </div>
            <figcaption>Pair any computer.</figcaption>
          </figure>
          <figure className="rv" style={{ "--i": "2" } as CSSProperties}>
            <div className="phone">
              <video
                className="film"
                muted
                loop
                playsInline
                preload="none"
                poster="img/p-agents.webp"
                data-src="films/agents.mp4"
                aria-label="Sign in every agent once."
              />
            </div>
            <figcaption>Sign in every agent once.</figcaption>
          </figure>
          <figure className="rv" style={{ "--i": "3" } as CSSProperties}>
            <div className="phone">
              <video
                className="film"
                muted
                loop
                playsInline
                preload="none"
                poster="img/p-inbox.webp"
                data-src="films/inbox.mp4"
                aria-label="Answer everything in one Inbox."
              />
            </div>
            <figcaption>Answer everything in one Inbox.</figcaption>
          </figure>
          <figure className="rv" style={{ "--i": "4" } as CSSProperties}>
            <div className="phone">
              <video
                className="film"
                muted
                loop
                playsInline
                preload="none"
                poster="img/p-agenda.webp"
                data-src="films/sched.mp4"
                aria-label="Schedule work for the night."
              />
            </div>
            <figcaption>Schedule work for the night.</figcaption>
          </figure>
        </div>
      </div>
    </section>
  );
}
