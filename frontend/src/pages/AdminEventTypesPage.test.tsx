import { fireEvent, screen, within } from "@testing-library/react";
import { Route, Routes } from "react-router";
import { afterEach, expect, test, vi } from "vitest";

import { json, renderAt, stubFetch } from "../test/utils";
import { AdminEventTypesPage } from "./AdminEventTypesPage";

const intro = {
  id: "intro",
  title: "Знакомство",
  description: "Короткий звонок, чтобы познакомиться",
  durationMinutes: 15,
};

afterEach(() => {
  vi.unstubAllGlobals();
});

// stubApi подменяет fetch: список отдаёт types, ответ на создание задаёт тест.
function stubApi(types: unknown[], createResponse: () => Response = () => json(500, {})) {
  return stubFetch((path, { method }) => {
    if (path === "/api/event-types" && method === "POST") return createResponse();
    if (path === "/api/event-types") return json(200, types);
    throw new Error(`unexpected request ${method} ${path}`);
  });
}

function renderPage() {
  renderAt(
    "/admin/event-types",
    <Routes>
      <Route path="/admin/event-types" element={<AdminEventTypesPage />} />
    </Routes>,
  );
}

test("владелец видит типы встреч с адресом страницы записи", async () => {
  stubApi([intro]);
  renderPage();

  const [item] = await screen.findAllByRole("listitem");
  expect(within(item).getByText("Знакомство")).toBeInTheDocument();
  expect(within(item).getByText("Короткий звонок, чтобы познакомиться")).toBeInTheDocument();
  expect(within(item).getByText("15 минут")).toBeInTheDocument();
  expect(within(item).getByRole("link", { name: "/book/intro" })).toHaveAttribute(
    "href",
    "/book/intro",
  );
});

function fill(label: string, value: string) {
  fireEvent.change(screen.getByLabelText(label), { target: { value } });
}

async function fillForm() {
  await screen.findByLabelText("Id");
  fill("Id", "code-review");
  fill("Название", "Ревью кода");
  fill("Описание", "Посмотрим ваш PR");
  fill("Длительность, минут", "45");
}

function submit() {
  fireEvent.click(screen.getByRole("button", { name: "Создать" }));
}

test("созданный тип сразу появляется в списке", async () => {
  const created = {
    id: "code-review",
    title: "Ревью кода",
    description: "Посмотрим ваш PR",
    durationMinutes: 45,
  };
  const api = stubApi([intro], () => json(201, created));
  renderPage();

  await fillForm();
  submit();

  expect(await screen.findByRole("link", { name: "/book/code-review" })).toBeInTheDocument();
  expect(screen.getAllByRole("listitem")).toHaveLength(2);
  expect(api).toHaveBeenCalledWith(
    "/api/event-types",
    expect.objectContaining({ method: "POST", body: created }),
  );
  expect(screen.getByLabelText("Id")).toHaveValue("");
});

test("ошибки проверки на сервере показываются под своими полями", async () => {
  stubApi([intro], () =>
    json(422, {
      errors: [
        { field: "durationMinutes", message: "Длительность: от 15 до 540 минут, кратно 15" },
        { field: "title", message: "Название: от 1 до 100 символов" },
      ],
    }),
  );
  renderPage();

  await fillForm();
  submit();

  expect(await screen.findByLabelText("Длительность, минут")).toHaveAccessibleDescription(
    expect.stringContaining("Длительность: от 15 до 540 минут, кратно 15"),
  );
  expect(screen.getByLabelText("Название")).toHaveAccessibleDescription(
    expect.stringContaining("Название: от 1 до 100 символов"),
  );
  expect(screen.getAllByRole("listitem")).toHaveLength(1);
});

test("занятый id показывается под полем id", async () => {
  stubApi([intro], () => json(409, { field: "id", message: "Тип встречи с таким id уже есть" }));
  renderPage();

  await fillForm();
  submit();

  expect(await screen.findByText("Тип встречи с таким id уже есть")).toBeInTheDocument();
  expect(screen.getByLabelText("Id")).toHaveAccessibleDescription(
    expect.stringContaining("Тип встречи с таким id уже есть"),
  );
  expect(screen.getByLabelText("Id")).toHaveValue("code-review");
});

test("из админки есть ссылки на главную и на предстоящие встречи", async () => {
  stubApi([intro]);
  renderPage();

  expect(await screen.findByRole("link", { name: "На главную" })).toHaveAttribute("href", "/");
  expect(screen.getByRole("link", { name: "Предстоящие встречи" })).toHaveAttribute(
    "href",
    "/admin/bookings",
  );
});
