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
  { title: "Say what you want.", film: "say" },
  { title: "The coordinator staffs it.", film: "staff" },
  { title: "Agents ask. They don't nag.", film: "ask" },
  { title: "See what they see.", film: "see" },
  { title: "Ship from the chat.", film: "ship" },
];

const WALL = [
  ["projects", "chat", "change", "machines", "phrase"],
  ["inbox", "live", "agenda", "artifact", "threadDone"],
  ["lock", "thread", "mochiPicker", "agents", "files"],
  ["threads", "threadPlan", "chatFiles", "control", "schedule"],
  ["account", "chatChoice", "home", "table", "welcome"],
  ["newProject", "details", "chatReport", "search", "machine"],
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
        phoneFilm="a question answered, a request, an empty Inbox, a live screen"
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
