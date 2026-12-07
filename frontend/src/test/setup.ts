import "@testing-library/jest-dom/vitest";

import { cleanup } from "@testing-library/react";
import { afterEach } from "vitest";

import { client } from "../api/gen/client.gen";

afterEach(cleanup);

// SDK собирает Request, а Request из Node не принимает относительный URL:
// в тестах у клиента абсолютный базовый URL, в приложении — «/».
client.setConfig({ baseUrl: "http://localhost" });

// Mantine читает matchMedia, которого нет в jsdom.
Object.defineProperty(window, "matchMedia", {
  writable: true,
  value: (query: string) => ({
    matches: false,
    media: query,
    onchange: null,
    addEventListener: () => {},
    removeEventListener: () => {},
    addListener: () => {},
    removeListener: () => {},
    dispatchEvent: () => false,
  }),
});
