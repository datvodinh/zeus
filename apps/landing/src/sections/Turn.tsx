/** The pinned scene where the phone turns from the portrait watch view to the landscape full screen. */
export function Turn() {
  return (
    <section className="turn" id="turn">
      <div className="tsticky band">
        <div className="sec-h">
          <span className="eye">Live screen</span>
          <h2 className="big">Turn the phone. Take the wheel.</h2>
        </div>
        <div className="tbox">
          <div className="tdev" id="tdev">
            <figure className="phone tp">
              <img
                loading="lazy"
                src="img/p-live.webp"
                width={804}
                height={1748}
                alt="Watching the screen of a Mac from an iPhone"
              />
            </figure>
            <figure className="phone land tw">
              <img
                loading="lazy"
                src="img/p-full.webp"
                width={1748}
                height={804}
                alt="The same screen filling an iPhone held sideways, with you in control"
              />
            </figure>
          </div>
        </div>
        <span className="tcap" id="tcap">
          <i />
          <span>mac-studio · Fix Safari checkout · Claude Code</span>
        </span>
      </div>
    </section>
  );
}
