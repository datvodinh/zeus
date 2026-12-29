/** An edge that stands still this long rests. */
export const RESTS = 150;

/** Says when an edge that you drag rests. After a picture that took long its next step is already there and is told just
 *  before the next one, so that one is waited for. */
export class Rest {
  private timer = 0;
  private frame = 0;

  after(then: () => void) {
    this.stops();
    this.timer = window.setTimeout(() => {
      this.frame = requestAnimationFrame(then);
    }, RESTS);
  }

  stops() {
    window.clearTimeout(this.timer);
    cancelAnimationFrame(this.frame);
  }
}
