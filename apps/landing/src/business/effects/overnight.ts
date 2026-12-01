/** How long the night takes to pass, and how long the morning holds before it starts again, in milliseconds. */
const RUN = 11000;
const HOLD = 3600;

/** The time of day at `passed` (0 to 1) of the night, which runs from 6 PM to 8 AM, to the nearest five minutes. */
function clockAt(passed: number): string {
  const minutes = (Math.round((18 * 60 + passed * 14 * 60) / 5) * 5) % 1440;
  const hour = Math.floor(minutes / 60);
  const minute = minutes % 60;
  return `${((hour + 11) % 12) + 1}:${minute < 10 ? "0" : ""}${minute} ${hour < 12 ? "AM" : "PM"}`;
}

/**
 * Around the clock: the night passes over the timeline again and again. Each piece of work fills between its
 * start and its end and is counted when done, the clock follows, and the morning brings the report. Runs only
 * while the timeline is on screen. With motion reduced, it shows the morning.
 */
export function startOvernight(still: boolean): () => void {
  const panel = document.getElementById("nt");
  const clock = document.getElementById("nclk");
  const count = document.getElementById("ncnt");
  if (!panel || !clock || !count) return () => {};
  const jobs = [...panel.querySelectorAll<HTMLElement>(".nrow")].map((row) => ({
    row,
    bar: row.querySelector("em"),
    start: Number.parseFloat(row.style.getPropertyValue("--s")) / 100,
    end: Number.parseFloat(row.style.getPropertyValue("--e")) / 100,
  }));

  const show = (passed: number) => {
    panel.style.setProperty("--p", passed.toFixed(4));
    panel.style.setProperty("--day", Math.max(0, (passed - 0.78) / 0.22).toFixed(3));
    const time = clockAt(passed);
    if (clock.textContent !== time) clock.textContent = time;
    let done = 0;
    for (const job of jobs) {
      const filled = Math.max(0, Math.min(1, (passed - job.start) / (job.end - job.start)));
      job.bar?.style.setProperty("--f", filled.toFixed(3));
      if (filled >= 1) done++;
      job.row.classList.toggle("dn", filled >= 1);
    }
    if (count.textContent !== String(done)) count.textContent = String(done);
    panel.classList.toggle("am", passed >= 0.995);
  };

  if (still) {
    show(1);
    return () => {};
  }
  show(0.58);
  let onScreen = false;
  let startedAt: number | null = null;
  let frame = 0;
  const step = (now: number) => {
    if (!onScreen) {
      startedAt = null;
      return;
    }
    startedAt ??= now;
    show(Math.min(1, ((now - startedAt) % (RUN + HOLD)) / RUN));
    frame = requestAnimationFrame(step);
  };
  const seen = new IntersectionObserver(
    (entries) => {
      const was = onScreen;
      onScreen = entries[0]?.isIntersecting ?? false;
      if (onScreen && !was) frame = requestAnimationFrame(step);
    },
    { threshold: 0.3 },
  );
  seen.observe(panel);

  return () => {
    seen.disconnect();
    cancelAnimationFrame(frame);
  };
}
