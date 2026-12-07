import { MantineProvider } from "@mantine/core";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render } from "@testing-library/react";
import type { ReactNode } from "react";
import { MemoryRouter } from "react-router";
import { vi } from "vitest";

export function json(status: number, body: unknown) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

// Запрос к API, разобранный из Request: метод и тело в JSON (у GET тела нет).
type ApiRequest = { method: string; body?: unknown };

type ApiHandler = (path: string, request: ApiRequest) => Response | Promise<Response>;

// stubFetch подменяет глобальный fetch: каждый Request разбирает на путь, метод и
// JSON тела и передаёт обработчику. Возвращает шпиона обработчика, чтобы тест мог
// проверить, какие запросы ушли на сервер.
export function stubFetch(handler: ApiHandler) {
  const api = vi.fn<ApiHandler>(handler);
  const stub: typeof fetch = async (input, init) => {
    const request = new Request(input, init);
    const text = await request.text();
    return api(new URL(request.url).pathname, {
      method: request.method,
      body: text === "" ? undefined : JSON.parse(text),
    });
  };
  vi.stubGlobal("fetch", stub);
  return api;
}

// renderAt рисует маршруты routes, открыв адрес path, со всеми провайдерами приложения.
export function renderAt(path: string, routes: ReactNode) {
  render(
    <MantineProvider>
      <QueryClientProvider client={new QueryClient()}>
        <MemoryRouter initialEntries={[path]}>{routes}</MemoryRouter>
      </QueryClientProvider>
    </MantineProvider>,
  );
}
