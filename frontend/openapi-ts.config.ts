import { defineConfig } from "@hey-api/openapi-ts";

// SDK фронтенда из контракта: клиент на fetch, функция на каждый operationId и типы.
// Базовый URL клиента — сервер из контракта («/», тот же хост, что и у SPA).
export default defineConfig({
  input: "../api/openapi.yaml",
  output: "src/api/gen",
  plugins: ["@hey-api/client-fetch", "@hey-api/sdk", "@hey-api/typescript"],
});
