import { loadFilm, playFilm } from "./films.ts";

export interface Story {
  /** Lights the step nearest the middle of the viewport (wide layouts only). */
  update: () => void;
  stop: () => void;
}

/**
 * How it works: the step nearest the middle of the viewport is lit, and the pinned phone shows and plays the film
 * of that step from its start.
 */
export function startStory(still: boolean): Story {
  const steps = [...document.querySelectorAll(".step")];
  const films = [...document.querySelectorAll<HTMLVideoElement>("#pinph video")];
  const phone = document.getElementById("pinph");
  let current = -1;
  let phoneSeen = false;

  const show = (index: number) => {
    if (index === current) return;
    current = index;
    steps.forEach((step, i) => {
      step.classList.toggle("on", i === index);
    });
    films.forEach((film, i) => {
      film.classList.toggle("on", i === index);
      if (still) return;
      if (i === index && phoneSeen) {
        loadFilm(film);
        film.currentTime = 0;
        playFilm(film);
      } else film.pause();
    });
  };

  const seen = new IntersectionObserver(
    (entries) => {
      phoneSeen = entries[0]?.isIntersecting ?? false;
      const film = films[Math.max(0, current)];
      if (still || !film) return;
      if (phoneSeen) playFilm(film);
      else film.pause();
    },
    { rootMargin: "200px 0px" },
  );
  if (phone) seen.observe(phone);

  return {
    update: () => {
      if (window.innerWidth <= 820) return;
      const middle = window.innerHeight / 2;
      let nearest = 0;
      let gap = 1e9;
      steps.forEach((step, i) => {
        const rect = step.getBoundingClientRect();
        const d = Math.abs(rect.top + rect.height / 2 - middle);
        if (d < gap) {
          gap = d;
          nearest = i;
        }
      });
      show(nearest);
    },
    stop: () => seen.disconnect(),
  };
}
