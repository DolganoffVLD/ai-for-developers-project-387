import { screen, within } from "@testing-library/react";
import { Route, Routes } from "react-router";
import { afterEach, expect, test, vi } from "vitest";

import { json, renderAt, stubFetch } from "../test/utils";
import { AdminBookingsPage } from "./AdminBookingsPage";

afterEach(() => {
  vi.unstubAllGlobals();
});

const owner = {
  name: "Владелец календаря",
  timeZone: "Europe/Moscow",
  workDays: ["monday", "tuesday", "wednesday", "thursday", "friday"],
  workDayStart: "09:00",
  workDayEnd: "18:00",
  slotStepMinutes: 30,
  bookingWindowDays: 14,
};

const bookings = [
  {
    id: 2,
    eventType: { id: "intro", title: "Знакомство", durationMinutes: 15 },
    start: "2026-12-08T06:00:00Z",
    end: "2026-12-08T06:15:00Z",
    guestName: "Пётр Иванов",
    guestEmail: "petr@example.com",
  },
  {
    id: 1,
    eventType: { id: "consultation", title: "Консультация", durationMinutes: 60 },
    start: "2026-12-09T07:00:00Z",
    end: "2026-12-09T08:00:00Z",
    guestName: "Анна Смирнова",
    guestEmail: "anna@example.com",
  },
];

function stubApi(upcoming: unknown[]) {
  stubFetch((path) => {
    switch (path) {
      case "/api/owner":
        return json(200, owner);
      case "/api/bookings/upcoming":
        return json(200, upcoming);
    }
    throw new Error(`unexpected request ${path}`);
  });
}

function renderPage() {
  renderAt(
    "/admin/bookings",
    <Routes>
      <Route path="/admin/bookings" element={<AdminBookingsPage />} />
    </Routes>,
  );
}

test("владелец видит предстоящие встречи по Москве в порядке ответа сервера", async () => {
  stubApi(bookings);
  renderPage();

  expect(await screen.findByRole("heading", { name: "Предстоящие встречи" })).toBeInTheDocument();
  const [first, second] = screen.getAllByRole("listitem");
  expect(within(first).getByText("вторник, 8 декабря 2026 г.")).toBeInTheDocument();
  expect(within(first).getByText("09:00–09:15 по Москве (UTC+3)")).toBeInTheDocument();
  expect(within(first).getByText("Знакомство, 15 минут")).toBeInTheDocument();
  expect(within(first).getByText("Пётр Иванов, petr@example.com")).toBeInTheDocument();
  expect(within(second).getByText("среда, 9 декабря 2026 г.")).toBeInTheDocument();
  expect(within(second).getByText("10:00–11:00 по Москве (UTC+3)")).toBeInTheDocument();
  expect(within(second).getByText("Консультация, 60 минут")).toBeInTheDocument();
  expect(within(second).getByText("Анна Смирнова, anna@example.com")).toBeInTheDocument();
});

test("когда записей нет, владелец видит пустой экран со ссылкой на типы встреч", async () => {
  stubApi([]);
  renderPage();

  expect(await screen.findByText("Предстоящих встреч нет")).toBeInTheDocument();
  expect(screen.queryAllByRole("listitem")).toHaveLength(0);
  expect(screen.getByRole("link", { name: "Типы встреч" })).toHaveAttribute(
    "href",
    "/admin/event-types",
  );
  expect(screen.getByRole("link", { name: "На главную" })).toHaveAttribute("href", "/");
});
