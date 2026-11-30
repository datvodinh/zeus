import helloPoster from "../../assets/mochi/mochi-hello.png";
import helloLoop from "../../assets/mochi/mochi-hello.webm";
import idlePoster from "../../assets/mochi/mochi-idle.png";
import idleLoop from "../../assets/mochi/mochi-idle.webm";

const mochiLoops = { hello: [helloLoop, helloPoster], idle: [idleLoop, idlePoster] } as const;

// WebKit has no VP9 alpha, so Safari and the Linux desktop shell show the poster.
const loopsPlay =
  typeof navigator !== "undefined" &&
  !(navigator.userAgent.includes("AppleWebKit") && !/Chrome|Chromium|Edg/.test(navigator.userAgent)) &&
  !(typeof matchMedia !== "undefined" && matchMedia("(prefers-reduced-motion: reduce)").matches);

/** Mochi, the mascot: a muted seamless loop, or its poster where motion is off or the loop can't play. */
export function Mochi({ state, size }: { state: keyof typeof mochiLoops; size: number }) {
  const [loop, poster] = mochiLoops[state];
  const box = { width: size, height: size, display: "block" } as const;
  return loopsPlay ? (
    <video
      src={loop}
      poster={poster}
      autoPlay
      loop
      muted
      playsInline
      aria-hidden
      style={box}
      data-testid="mochi"
    />
  ) : (
    <img src={poster} alt="" style={box} data-testid="mochi" />
  );
}
