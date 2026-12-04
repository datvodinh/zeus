import type { CSSProperties, ReactNode } from "react";

export interface ClosingProps {
  title: string;
  /** The wall of screens: the names of the screens of each column, as in `img/p-<name>.webp`. */
  wall: string[][];
  /** Folder of the page's screens, with its closing slash. */
  media?: string;
  /** What follows the button. */
  children?: ReactNode;
}

/** The wall of screens, the mascot, the closing line and its button. */
export function Closing({ title, wall, media = "", children }: ClosingProps) {
  return (
    <section className="close band" id="end">
      <div className="wallwrap">
        <div className="wall" aria-hidden="true">
          <div className="pl">
            {wall.map((column) => (
              <div key={column.join(" ")} className="cl">
                {/* Each column holds its screens twice, so its slow scroll loops without a seam. */}
                {[...column, ...column].map((name, i) => (
                  <img
                    // biome-ignore lint/suspicious/noArrayIndexKey: the list is fixed, and a screen appears twice in it
                    key={i}
                    loading="lazy"
                    src={`${media}img/p-${name}.webp`}
                    width={786}
                    height={1704}
                    alt=""
                  />
                ))}
              </div>
            ))}
          </div>
        </div>
      </div>
      <div className="in">
        <img
          className="m rv"
          src="img/mochi-hello.webp"
          width={240}
          height={240}
          alt="Mochi, a gray British Shorthair cat, waving"
        />
        <h2 className="rv" style={{ "--i": "1" } as CSSProperties}>
          {title}
        </h2>
        <div className="btns rv" style={{ "--i": "2" } as CSSProperties}>
          <a className="btn pri" href="#top">
            Watch it again
          </a>
        </div>
        {children}
      </div>
    </section>
  );
}
