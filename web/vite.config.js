import { defineConfig, loadEnv } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, import.meta.dirname, "");
  const backend = env.BACKEND_URL || "http://localhost:8080";

  return {
    plugins: [react(), tailwindcss()],
    server: {
      // The browser only talks to Vite, so the backend needs no CORS in development
      proxy: { "/api": backend },
    },
  };
});
