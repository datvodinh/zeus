import { type NetworkMap, startNetwork } from "../network/graph.ts";
import { startFilms } from "./films.ts";
import { startFooter, startReveal } from "./reveal.ts";
import { startScroll } from "./scroll.ts";

/**
 * Starts every effect of the page: the scroll reveal, the films, what follows the scroll position and the network
 * graph, drawn as the map of a business when `map` is given. With "reduce motion" on, nothing animates: everything
 * is shown as it ends. Returns the function that stops them all.
 */
export function startEffects(map?: NetworkMap): () => void {
  const still = window.matchMedia("(prefers-reduced-motion:reduce)").matches;
  const stops = [startFooter(), startReveal(still), startFilms(still), startScroll(still)];
  const box = document.getElementById("net");
  const canvas = document.getElementById("netc");
  const machines = document.getElementById("mM");
  const brokers = document.getElementById("mB");
  if (box && canvas instanceof HTMLCanvasElement && machines && brokers) {
    stops.push(startNetwork({ box, canvas, machines, brokers, still, map }));
  }
  return () => {
    for (const stop of stops) stop();
  };
}
