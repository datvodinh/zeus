/** Fades each `.rv` element in the first time it scrolls into view. Returns the function that stops it. */
export function startReveal(still: boolean): () => void {
  const items = [...document.querySelectorAll(".rv")];
  if (still) {
    for (const item of items) item.classList.add("on");
    return () => {};
  }
  const seen = new IntersectionObserver(
    (entries) => {
      for (const entry of entries) {
        if (!entry.isIntersecting) continue;
        entry.target.classList.add("on");
        seen.unobserve(entry.target);
      }
    },
    { rootMargin: "0px 0px -6% 0px" },
  );
  for (const item of items) seen.observe(item);
  return () => seen.disconnect();
}

/** Raises the footer's wordmark and mascot once a quarter of the footer is on screen. */
export function startFooter(): () => void {
  const footer = document.getElementById("foot");
  if (!footer) return () => {};
  const seen = new IntersectionObserver(
    (entries) => {
      if (!entries[0]?.isIntersecting) return;
      footer.classList.add("on");
      seen.disconnect();
    },
    { threshold: 0.25 },
  );
  seen.observe(footer);
  return () => seen.disconnect();
}
