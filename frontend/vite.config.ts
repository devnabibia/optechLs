import { defineConfig } from "vite";
import { svelte } from "@sveltejs/vite-plugin-svelte";

// Vercel serves the frontend from its own project root, so keep the output
// inside frontend/dist. Local builds also populate the Go server's static
// directory so the backend can serve the compiled storefront.
const outputDirectory = process.env.VERCEL
  ? "dist"
  : "../backend/web/dist";

export default defineConfig({
  plugins: [svelte()],
  build: {
    outDir: outputDirectory,
    emptyOutDir: true,
  },
  server: { proxy: { "/api": "http://localhost:8080" } },
});
