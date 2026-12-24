import { clamp01, easeInOutCubic } from "../network/math.ts";
import { startStory } from "./story.ts";

const WATCHING = "mac-studio · Fix Safari checkout · Claude Code";
const FULL_SCREEN = "Full Screen · You have control";

/**
 * Everything that follows the scroll position, once per frame: the hero's Mac and phone settling, the phone that
 * turns from portrait to landscape (on a page that has one), and the lit step of the story. Also the hero's
 * pointer parallax.
 */
export function startScroll(still: boolean): () => void {
  const stage = document.getElementById("stage");
  const turn = document.getElementById("turn");
  const device = document.getElementById("tdev");
  const caption = document.querySelector("#tcap span");
  const hero = document.getElementById("top");
  const story = startStory(still);
  let landscape: boolean | null = null;
  let queued = 0;

  const frame = () => {
    queued = 0;
    const vh = window.innerHeight;
    if (!still && stage) {
      const top = stage.getBoundingClientRect().top;
      stage.style.setProperty("--t", (1 - clamp01((vh - top) / (vh * 0.75))).toFixed(3));
    }
    if (!still && turn && device) {
      const rect = turn.getBoundingClientRect();
      const turned = easeInOutCubic(clamp01((clamp01(-rect.top / (rect.height - vh)) - 0.12) / 0.6));
      const small = Math.max(0.7, Math.min(1.5, (0.58 * vh) / device.offsetWidth));
      device.style.setProperty("--p", turned.toFixed(4));
      device.style.setProperty("--o", clamp01((turned - 0.4) / 0.2).toFixed(3));
      device.style.setProperty("--s", (small + (1 - small) * turned).toFixed(4));
      if (caption && landscape !== turned > 0.5) {
        landscape = turned > 0.5;
        caption.textContent = landscape ? FULL_SCREEN : WATCHING;
      }
    }
    story.update();
  };
  const queue = () => {
    if (queued === 0) queued = requestAnimationFrame(frame);
  };
  const onPointerMove = (event: PointerEvent) => {
    stage?.style.setProperty("--rx", (event.clientX / window.innerWidth - 0.5).toFixed(3));
    stage?.style.setProperty("--ry", (event.clientY / window.innerHeight - 0.5).toFixed(3));
  };
  const parallax = !still && window.matchMedia("(hover:hover)").matches;

  window.addEventListener("scroll", queue, { passive: true });
  window.addEventListener("resize", queue);
  if (parallax) hero?.addEventListener("pointermove", onPointerMove);
  frame();

  return () => {
    cancelAnimationFrame(queued);
    window.removeEventListener("scroll", queue);
    window.removeEventListener("resize", queue);
    hero?.removeEventListener("pointermove", onPointerMove);
    story.stop();
  };
}
