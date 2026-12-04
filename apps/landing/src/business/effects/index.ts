import { startEffects } from "../../effects/index.ts";
import { MAP } from "../content.ts";
import { startCommand } from "./command.ts";
import { startOvernight } from "./overnight.ts";

/**
 * Starts every effect of the business page: the ones it shares with the main page, with the graph drawn as the
 * map of a business, then the message bar and the night's timeline. Returns the function that stops them all.
 */
export function startBusinessEffects(): () => void {
  const still = window.matchMedia("(prefers-reduced-motion:reduce)").matches;
  const stops = [startEffects(MAP), startCommand(still), startOvernight(still)];
  return () => {
    for (const stop of stops) stop();
  };
}
