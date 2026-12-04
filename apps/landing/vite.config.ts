import { readFileSync, writeFileSync } from "node:fs";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

const product = JSON.parse(readFileSync(new URL("../../product.json", import.meta.url), "utf8")) as {
  displayName: string;
};

const title = (text: string) => `<title>${text}</title>`;

export default defineConfig({
  plugins: [
    react(),
    {
      name: "product-title",
      transformIndexHtml: (html) => html.replace("<title>App</title>", title(product.displayName)),
    },
    {
      // The site is one app that picks its page from the address (src/router.ts). A plain file host cannot send
      // `/team` to index.html, so the build also writes the app as team.html, with that page's title.
      name: "team-page",
      apply: "build",
      closeBundle() {
        const html = readFileSync(new URL("dist/index.html", import.meta.url), "utf8");
        writeFileSync(
          new URL("dist/team.html", import.meta.url),
          html.replace(title(product.displayName), title(`${product.displayName} Agent Team`)),
        );
      },
    },
  ],
  define: { __PRODUCT__: JSON.stringify(product.displayName) },
  // Relative URLs, so the built site works from any path or a plain file host.
  base: "./",
  server: { port: 5174, strictPort: true },
  clearScreen: false,
  // The stylesheet ships as written: a minifier rounds translucent colors to eight bits, which shifts the soft
  // glows by a shade.
  build: { target: "es2022", cssMinify: false },
});
