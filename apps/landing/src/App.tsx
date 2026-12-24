import { useEffect } from "react";
import { startEffects } from "./effects/index.ts";
import { Closing } from "./sections/Closing.tsx";
import { Features } from "./sections/Features.tsx";
import { Fleet } from "./sections/Fleet.tsx";
import { Footer } from "./sections/Footer.tsx";
import { Harnesses } from "./sections/Harnesses.tsx";
import { Hero } from "./sections/Hero.tsx";
import { Imagine } from "./sections/Imagine.tsx";
import { Nav, type SectionLink } from "./sections/Nav.tsx";
import { Privacy } from "./sections/Privacy.tsx";
import { Story, type StoryStep } from "./sections/Story.tsx";
import { Turn } from "./sections/Turn.tsx";

const LINKS: SectionLink[] = [
  { href: "#fleet", label: "Fleet" },
  { href: "#how", label: "How it works" },
  { href: "#features", label: "Features" },
  { href: "#yours", label: "Privacy" },
];

const STEPS: StoryStep[] = [
  { title: "Say what you want.", poster: "p-projects", film: "say" },
  { title: "The coordinator staffs it.", poster: "p-chat", film: "staff" },
  { title: "Agents ask. They don't nag.", poster: "p-ask", film: "ask" },
  { title: "See what they see.", poster: "p-chat", film: "see" },
  { title: "Ship from the chat.", poster: "p-g-chat", film: "ship" },
];

const WALL = [
  ["projects", "chat", "g-chat", "machines", "b-words"],
  ["ask", "tlive", "agenda", "g-diff", "sum"],
  ["inbox", "thread", "n-coord", "agents", "brief"],
  ["ov", "plan", "g-pr", "watch", "sched"],
  ["appear", "ctl", "n-open", "g-thread", "welcome"],
  ["chat", "b-on", "ask", "n-hoststby", "projects"],
];

/** The landing page: the sections in reading order. Scroll and canvas effects start once it is on the page. */
export function App() {
  useEffect(() => startEffects(), []);
  return (
    <>
      <Nav links={LINKS} />
      <Hero
        tag="iPhone · iPad · Mac · Web"
        headline={["A team of agents.", "On your own computers."]}
        lede="Run them all from your phone."
        phoneFilm="a request, a question, a live screen, a merge"
      />
      <Harnesses eyebrow="Runs the agents you already use" label="Agent tools" />
      <Fleet
        eyebrow="Scale"
        title="Start with one machine. Grow a network."
        counters={["computers", "brokers"]}
        label="An animated network. It starts as a phone, a MacBook and a server joined through one broker, shown as Mochi, a cat made of clear glass. More computers join, then more brokers, each with its own cluster, until dotted links span the whole width and messages travel between machines through the brokers."
      />
      <Story title="One message in. Finished work out." steps={STEPS} />
      <Turn />
      <Features />
      <Privacy />
      <Closing title="Put your computers to work." wall={WALL}>
        <Imagine />
      </Closing>
      <Footer links={LINKS} />
    </>
  );
}
