import { useEffect } from "react";
import { startEffects } from "./effects/index.ts";
import { Closing } from "./sections/Closing.tsx";
import { Features } from "./sections/Features.tsx";
import { Fleet } from "./sections/Fleet.tsx";
import { Footer } from "./sections/Footer.tsx";
import { Harnesses } from "./sections/Harnesses.tsx";
import { Hero } from "./sections/Hero.tsx";
import { Nav } from "./sections/Nav.tsx";
import { Privacy } from "./sections/Privacy.tsx";
import { Story } from "./sections/Story.tsx";
import { Turn } from "./sections/Turn.tsx";

/** The landing page: the sections in reading order. Scroll and canvas effects start once it is on the page. */
export function App() {
  useEffect(() => startEffects(), []);
  return (
    <>
      <Nav />
      <Hero />
      <Harnesses />
      <Fleet />
      <Story />
      <Turn />
      <Features />
      <Privacy />
      <Closing />
      <Footer />
    </>
  );
}
