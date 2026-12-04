/** Gives a film its source the first time it is needed (`data-src`), so nothing downloads before it is near. */
export function loadFilm(video: HTMLVideoElement) {
  const source = video.dataset.src;
  if (!video.getAttribute("src") && source) video.src = source;
}

export function playFilm(video: HTMLVideoElement) {
  loadFilm(video);
  // A browser may refuse to play (data saver, a background tab): the poster stays, which is fine.
  video.play().catch(() => {});
}

/**
 * Plays each film only while it is near the viewport. Films marked `data-hold` are left to the story, which plays
 * the one of the active step. With motion reduced, films get controls and never start by themselves.
 */
export function startFilms(still: boolean): () => void {
  const films = [...document.querySelectorAll<HTMLVideoElement>("video[data-src]")];
  if (still) {
    for (const film of films) {
      film.controls = true;
      film.preload = "none";
    }
    return () => {};
  }
  const near = new IntersectionObserver(
    (entries) => {
      for (const entry of entries) {
        const film = entry.target;
        if (!(film instanceof HTMLVideoElement) || film.dataset.hold) continue;
        if (entry.isIntersecting) playFilm(film);
        else film.pause();
      }
    },
    { rootMargin: "160px 0px" },
  );
  for (const film of films) near.observe(film);
  return () => near.disconnect();
}
