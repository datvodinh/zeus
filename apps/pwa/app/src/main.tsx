import "@app/tokens/tokens.css";
import "@app/ui/native.css";
import "./app/app.css";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { App } from "./app/App.tsx";
import { startAppearance } from "./lib/window/appearance.ts";
import { startClock } from "./lib/window/clock.ts";
import { startKeyboard } from "./lib/window/keyboard.ts";
import { startTextSize } from "./lib/window/textSize.ts";

startAppearance();
startTextSize();
startClock();
startKeyboard();

const root = document.getElementById("root");
if (root) {
  createRoot(root).render(
    <StrictMode>
      <App />
    </StrictMode>,
  );
}
