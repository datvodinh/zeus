import "@app/tokens/tokens.css";
import "@app/ui/native.css";
import "./app/app.css";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { App } from "./app/App.tsx";
import { startAppearance } from "./lib/appearance.ts";
import { startTextSize } from "./lib/textSize.ts";

startAppearance();
startTextSize();

const root = document.getElementById("root");
if (root) {
  createRoot(root).render(
    <StrictMode>
      <App />
    </StrictMode>,
  );
}
