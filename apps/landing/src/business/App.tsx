import "./styles/index.css";
import { useEffect, useLayoutEffect } from "react";
import { product } from "../product.ts";
import { Closing } from "../sections/Closing.tsx";
import { Fleet } from "../sections/Fleet.tsx";
import { Footer } from "../sections/Footer.tsx";
import { Harnesses } from "../sections/Harnesses.tsx";
import { Hero } from "../sections/Hero.tsx";
import { Nav } from "../sections/Nav.tsx";
import { Story } from "../sections/Story.tsx";
import { LINKS, MEDIA, STEPS, WALL } from "./content.ts";
import { startBusinessEffects } from "./effects/index.ts";
import { Departments } from "./sections/Departments.tsx";
import { Mark, type MarkName, Marks } from "./sections/Marks.tsx";
import { Overnight } from "./sections/Overnight.tsx";
import { Platforms } from "./sections/Platforms.tsx";
import { Trust } from "./sections/Trust.tsx";

const TOOL_MARKS: Record<string, MarkName> = {
  "Claude Code": "claude",
  Codex: "codex",
  OpenCode: "opencode",
  "Gemini CLI": "gemini",
  "Grok Build": "grok",
};

const toolMark = (tool: string) => {
  const name = TOOL_MARKS[tool];
  return name ? <Mark name={name} /> : null;
};

/**
 * The business page: the product for someone who runs a business, not a fleet of machines. It names outcomes
 * first, and shares the main page's frame (navigation, hero, marquee, story, graph, closing and footer) with
 * its own words, screens and films.
 */
export function App() {
  // The page's own title, and the class its stylesheets hang on where they change a shared section (page.css).
  useLayoutEffect(() => {
    const title = document.title;
    document.title = `${product} Agent Team`;
    document.documentElement.classList.add("business");
    return () => {
      document.title = title;
      document.documentElement.classList.remove("business");
    };
  }, []);
  useEffect(() => startBusinessEffects(), []);
  return (
    <>
      <Marks />
      <Nav links={LINKS} />
      <Hero
        tag="Your AI agent team"
        headline={["Name the outcome.", "A team does the work."]}
        lede="Run your business from your phone."
        phoneFilm="a question answered, a request, an empty Inbox, a live view of the work"
        media={MEDIA}
      />
      <Harnesses eyebrow="Runs on the AI plans you already pay for" label="AI agents" mark={toolMark} />
      <Departments />
      <Overnight />
      <Story title={`You decide. ${product} does the rest.`} steps={STEPS} media={MEDIA} />
      <Fleet
        eyebrow="Connected"
        title="Every team and tool, working as one."
        counters={["tools", "teams"]}
        label={`An animated map of a business. ${product} sits in the middle with your phone. Teams join one by one, Finance, Marketing, Sales, Support and more, each with the tools it uses, such as Gmail, Sheets, Slack, Shopify and Mailchimp, and an agent working in each one. Work travels between teams through ${product}.`}
      >
        <Platforms />
      </Fleet>
      <Trust />
      <Closing title="Put a team on it." wall={WALL} media={MEDIA} />
      <Footer links={LINKS} linksFirst />
    </>
  );
}
