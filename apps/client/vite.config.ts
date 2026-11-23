import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

export default defineConfig({
  plugins: [react()],
  // Tauri expects a fixed port and no host clearing.
  server: { port: 5173, strictPort: true },
  clearScreen: false,
});
