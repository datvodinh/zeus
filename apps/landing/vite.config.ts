import { readFileSync } from "node:fs";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

const product = JSON.parse(readFileSync(new URL("../../product.json", import.meta.url), "utf8")) as {
  displayName: string;
};

export default defineConfig({
  plugins: [
    react(),
    {
      name: "product-title",
      transformIndexHtml: (html) => html.replace("<title>App", `<title>${product.displayName}`),
    },
  ],
  define: { __PRODUCT__: JSON.stringify(product.displayName) },
  // Relative URLs, so the built site works from any path or a plain file host.
  base: "./",
  server: { port: 5174, strictPort: true },
  clearScreen: false,
  // The stylesheet ships as written: a minifier rounds translucent colors to eight bits, which shifts the soft
  // glows by a shade.
  build: {
    target: "es2022",
    cssMinify: false,
    // Two pages share one build: the main page, and the page for business readers (src/business).
    rollupOptions: { input: ["index.html", "business.html"] },
  },
});
