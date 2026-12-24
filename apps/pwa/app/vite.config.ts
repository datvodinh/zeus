import { readFileSync } from "node:fs";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

const product = JSON.parse(readFileSync(new URL("../../../product.json", import.meta.url), "utf8")) as {
  displayName: string;
};
// The broker during development (BROKER_URL, default http://localhost:8080).
const broker = process.env.BROKER_URL ?? "http://localhost:8080";

export default defineConfig({
  plugins: [
    react(),
    {
      name: "product-title",
      transformIndexHtml: (html) =>
        html.replace("<title>App</title>", `<title>${product.displayName}</title>`),
    },
  ],
  define: { __PRODUCT__: JSON.stringify(product.displayName) },
  // Tauri expects a fixed port and no host clearing.
  server: {
    port: 5173,
    strictPort: true,
    proxy: { "/v1": { target: broker, ws: true, changeOrigin: false } },
  },
  clearScreen: false,
  build: {
    target: "es2022",
    assetsInlineLimit: (file) => (file.endsWith(".webp") || file.endsWith(".woff2") ? false : undefined),
  },
});
