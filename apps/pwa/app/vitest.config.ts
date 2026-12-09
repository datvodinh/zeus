import { fileURLToPath } from "node:url";
import { defineConfig } from "vitest/config";

export default defineConfig({
  define: { __PRODUCT__: JSON.stringify("Product") },
  resolve: {
    // The wasm core is built by `cargo xtask wasm`; tests fake the client boundary and never load it.
    alias: [
      {
        find: /^\.\.\/wasm\/core\.js$/,
        replacement: fileURLToPath(new URL("src/test/wasmStub.ts", import.meta.url)),
      },
    ],
  },
  test: {
    environment: "jsdom",
    include: ["src/**/*.test.{ts,tsx}"],
    setupFiles: ["src/test/setup.ts"],
    restoreMocks: true,
    unstubGlobals: true,
  },
});
