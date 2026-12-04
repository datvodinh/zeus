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
                src="img/p-watch.webp"
                width={786}
                height={1704}
                alt="Watching the screen of a MacBook from an iPhone"
              />
            </figure>
            <figure className="phone land tw">
              <img
                loading="lazy"
                src="img/p-full.webp"
                width={1704}
                height={786}
                alt="The same desktop in full screen on an iPhone held sideways"
              />
            </figure>
          </div>
        </div>
        <span className="tcap" id="tcap">
          <i />
          <span>macbook-pro · Fix currency · Claude Code</span>
        </span>
      </div>
    </section>
  );
}
