import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

export default defineConfig({
  plugins: [react()],
  server: {
    port: Number(process.env.VITE_PORT ?? "5173"),
    strictPort: true,
    // PORT задают mise и .env; по умолчанию — как у Go-сервера.
    proxy: { "/api": `http://localhost:${process.env.PORT ?? "8080"}` },
  },
  test: {
    environment: "jsdom",
    setupFiles: ["./src/test/setup.ts"],
    include: ["src/**/*.test.{ts,tsx}"],
  },
});
