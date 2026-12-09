import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { Route, Routes } from "react-router";
import { afterEach, expect, test, vi } from "vitest";

import { json, renderAt, stubFetch } from "../test/utils";
import { EventTypePage } from "./EventTypePage";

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

const consultation = {
  id: "consultation",
  title: "Консультация",
  description: "Разберём ваш вопрос за час",
  durationMinutes: 60,
};

// Свободное время есть только 7 и 8 декабря.
const slots = [
  { start: "2026-12-07T08:30:00Z", end: "2026-12-07T09:30:00Z" },
  { start: "2026-12-08T06:00:00Z", end: "2026-12-08T07:00:00Z" },
  { start: "2026-12-08T07:30:00Z", end: "2026-12-08T08:30:00Z" },
];

type Api = {
  eventType?: Response;
  // Ответ на запись; после неё сервер отдаёт slotsAfterBooking.
  booking?: () => Response;
  slotsAfterBooking?: typeof slots;
};

function stubApi({ eventType = json(200, consultation), booking, slotsAfterBooking }: Api = {}) {
  let booked = false;
  return stubFetch((path) => {
    switch (path) {
      case "/api/owner":
        return json(200, owner);
      case "/api/event-types/consultation":
        return eventType;
      case "/api/event-types/consultation/slots":
        return json(200, booked && slotsAfterBooking ? slotsAfterBooking : slots);
      case "/api/bookings":
        if (!booking) break;
        booked = true;
        return booking();
    }
    throw new Error(`unexpected request ${path}`);
  });
}

function renderPage() {
  renderAt(
    "/book/consultation",
    <Routes>
      <Route path="/book/:id" element={<EventTypePage />} />
    </Routes>,
  );
}

test("гость видит тип встречи и календарь, где доступны только дни со свободным временем", async () => {
  stubApi();
  renderPage();

  expect(await screen.findByRole("heading", { name: "Консультация" })).toBeInTheDocument();
  expect(screen.getByText("Разберём ваш вопрос за час")).toBeInTheDocument();
  expect(screen.getByText("60 минут")).toBeInTheDocument();
  expect(screen.getByText("Владелец: Владелец календаря")).toBeInTheDocument();

  expect(await screen.findByRole("button", { name: "7 декабря 2026" })).toBeEnabled();
  expect(screen.getByRole("button", { name: "8 декабря 2026" })).toBeEnabled();
  // День окна без слотов, выходной и день за окном.
  expect(screen.getByRole("button", { name: "9 декабря 2026" })).toBeDisabled();
  expect(screen.getByRole("button", { name: "12 декабря 2026" })).toBeDisabled();
  expect(screen.getByRole("button", { name: "21 декабря 2026" })).toBeDisabled();
});

test("выбрав дату, гость видит свободное время этого дня по Москве с началом и концом", async () => {
  stubApi();
  renderPage();

  fireEvent.click(await screen.findByRole("button", { name: "8 декабря 2026" }));

  const list = screen.getByRole("list", { name: "Свободное время" });
  expect(
    within(list)
      .getAllByRole("listitem")
      .map((item) => item.textContent),
  ).toEqual(["09:00–10:00", "10:30–11:30"]);
  expect(screen.getByText("по Москве (UTC+3)")).toBeInTheDocument();
});

test("по неизвестному id гость видит «Тип встречи не найден» и ссылку на список типов", async () => {
  stubApi({ eventType: json(404, { message: "Тип встречи не найден" }) });
  renderPage();

  expect(await screen.findByRole("heading", { name: "Тип встречи не найден" })).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "К списку типов встреч" })).toHaveAttribute(
    "href",
    "/book",
  );
});

function fill(label: string, value: string) {
  fireEvent.change(screen.getByLabelText(label), { target: { value } });
}

// chooseSlot выбирает дату в календаре и слот этого дня.
async function chooseSlot(day: string, slot: string) {
  fireEvent.click(await screen.findByRole("button", { name: day }));
  fireEvent.click(screen.getByRole("button", { name: slot }));
}

async function bookSlot(slot: string) {
  await chooseSlot("8 декабря 2026", slot);
  fill("Имя", "Анна Смирнова");
  fill("Почта", "anna@example.com");
  fireEvent.click(screen.getByRole("button", { name: "Записаться" }));
}

test("гость выбирает слот, вводит имя и почту и видит экран успеха", async () => {
  const api = stubApi({
    booking: () =>
      json(201, {
        id: 1,
        eventType: consultation,
        start: "2026-12-08T06:00:00Z",
        end: "2026-12-08T07:00:00Z",
        guestName: "Анна Смирнова",
        guestEmail: "anna@example.com",
      }),
  });
  renderPage();

  await bookSlot("09:00–10:00");

  expect(await screen.findByRole("heading", { name: "Вы записаны" })).toBeInTheDocument();
  expect(screen.getByText("Консультация")).toBeInTheDocument();
  expect(screen.getByText("вторник, 8 декабря 2026 г.")).toBeInTheDocument();
  expect(screen.getByText("09:00–10:00 по Москве (UTC+3)")).toBeInTheDocument();
  expect(api).toHaveBeenCalledWith(
    "/api/bookings",
    expect.objectContaining({
      method: "POST",
      body: {
        eventTypeId: "consultation",
        start: "2026-12-08T06:00:00Z",
        guestName: "Анна Смирнова",
        guestEmail: "anna@example.com",
      },
    }),
  );
});

test("гость может оставить комментарий для владельца, и он передаётся в теле запроса", async () => {
  const comment = "Обсудить архитектуру бэкенда.\nПришлю схему заранее.";
  const api = stubApi({
    booking: () =>
      json(201, {
        id: 1,
        eventType: consultation,
        start: "2026-12-08T06:00:00Z",
        end: "2026-12-08T07:00:00Z",
        guestName: "Анна Смирнова",
        guestEmail: "anna@example.com",
        guestComment: comment,
      }),
  });
  renderPage();

  await chooseSlot("8 декабря 2026", "09:00–10:00");
  fill("Имя", "Анна Смирнова");
  fill("Почта", "anna@example.com");
  fill("Комментарий для владельца", comment);
  fireEvent.click(screen.getByRole("button", { name: "Записаться" }));

  // Экран успеха прежний и комментария на нём нет.
  expect(await screen.findByRole("heading", { name: "Вы записаны" })).toBeInTheDocument();
  expect(screen.queryByText("Пришлю схему заранее", { exact: false })).not.toBeInTheDocument();
  expect(api).toHaveBeenCalledWith(
    "/api/bookings",
    expect.objectContaining({
      method: "POST",
      body: {
        eventTypeId: "consultation",
        start: "2026-12-08T06:00:00Z",
        guestName: "Анна Смирнова",
        guestEmail: "anna@example.com",
        guestComment: comment,
      },
    }),
  );
});

test("ошибки имени и почты показываются под своими полями", async () => {
  stubApi({
    booking: () =>
      json(422, {
        errors: [
          { field: "guestName", message: "Имя: от 1 до 100 символов" },
          { field: "guestEmail", message: "Почта: адрес вида name@example.com, до 254 символов" },
        ],
      }),
  });
  renderPage();

  await bookSlot("09:00–10:00");

  await waitFor(() =>
    expect(screen.getByLabelText("Имя")).toHaveAccessibleDescription(
      expect.stringContaining("Имя: от 1 до 100 символов"),
    ),
  );
  expect(screen.getByLabelText("Почта")).toHaveAccessibleDescription(
    expect.stringContaining("Почта: адрес вида name@example.com, до 254 символов"),
  );
  expect(screen.getByRole("button", { name: "09:00–10:00" })).toHaveAttribute(
    "aria-pressed",
    "true",
  );
});

test("ошибка комментария показывается под полем, слот и значения формы сохраняются", async () => {
  stubApi({
    booking: () =>
      json(422, { errors: [{ field: "guestComment", message: "Комментарий: до 1000 символов" }] }),
  });
  renderPage();

  await chooseSlot("8 декабря 2026", "09:00–10:00");
  fill("Имя", "Анна Смирнова");
  fill("Почта", "anna@example.com");
  fill("Комментарий для владельца", "Очень длинный комментарий");
  fireEvent.click(screen.getByRole("button", { name: "Записаться" }));

  await waitFor(() =>
    expect(screen.getByLabelText("Комментарий для владельца")).toHaveAccessibleDescription(
      expect.stringContaining("Комментарий: до 1000 символов"),
    ),
  );
  expect(screen.getByLabelText("Имя")).toHaveValue("Анна Смирнова");
  expect(screen.getByLabelText("Почта")).toHaveValue("anna@example.com");
  expect(screen.getByLabelText("Комментарий для владельца")).toHaveValue(
    "Очень длинный комментарий",
  );
  // Ошибка поля не сбрасывает выбранный слот.
  expect(screen.getByRole("button", { name: "09:00–10:00" })).toHaveAttribute(
    "aria-pressed",
    "true",
  );
});

// Пока гость заполнял форму, 09:00–10:00 8 декабря заняли.
const slotsWithoutNine = slots.filter((s) => s.start !== "2026-12-08T06:00:00Z");

function slotsOfDay() {
  return within(screen.getByRole("list", { name: "Свободное время" }))
    .getAllByRole("listitem")
    .map((item) => item.textContent);
}

test("при конфликте гость видит сообщение, обновлённые слоты и сохранённые имя, почту и комментарий", async () => {
  stubApi({
    booking: () => json(409, { message: "Это время уже занято. Выберите другой слот" }),
    slotsAfterBooking: slotsWithoutNine,
  });
  renderPage();

  await chooseSlot("8 декабря 2026", "09:00–10:00");
  fill("Имя", "Анна Смирнова");
  fill("Почта", "anna@example.com");
  fill("Комментарий для владельца", "Обсудить архитектуру бэкенда");
  fireEvent.click(screen.getByRole("button", { name: "Записаться" }));

  expect(await screen.findByText("Это время уже занято. Выберите другой слот")).toBeInTheDocument();
  await waitFor(() => expect(slotsOfDay()).toEqual(["10:30–11:30"]));
  fireEvent.click(screen.getByRole("button", { name: "10:30–11:30" }));
  expect(screen.getByLabelText("Имя")).toHaveValue("Анна Смирнова");
  expect(screen.getByLabelText("Почта")).toHaveValue("anna@example.com");
  // После выбора другого слота комментарий не нужно вводить заново.
  expect(screen.getByLabelText("Комментарий для владельца")).toHaveValue(
    "Обсудить архитектуру бэкенда",
  );
});

test("если время стало недоступно, гость видит понятное сообщение, обновлённые слоты и сохранённый комментарий", async () => {
  stubApi({
    booking: () =>
      json(422, { errors: [{ field: "start", message: "Это время недоступно для записи" }] }),
    slotsAfterBooking: slotsWithoutNine,
  });
  renderPage();

  await chooseSlot("8 декабря 2026", "09:00–10:00");
  fill("Имя", "Анна Смирнова");
  fill("Почта", "anna@example.com");
  fill("Комментарий для владельца", "Пришлю схему заранее");
  fireEvent.click(screen.getByRole("button", { name: "Записаться" }));

  expect(await screen.findByText("Это время недоступно для записи")).toBeInTheDocument();
  await waitFor(() => expect(slotsOfDay()).toEqual(["10:30–11:30"]));
  // Слот сброшен; выбрав другой, гость видит сохранённый комментарий вместе с именем и почтой.
  fireEvent.click(screen.getByRole("button", { name: "10:30–11:30" }));
  expect(screen.getByLabelText("Имя")).toHaveValue("Анна Смирнова");
  expect(screen.getByLabelText("Почта")).toHaveValue("anna@example.com");
  expect(screen.getByLabelText("Комментарий для владельца")).toHaveValue("Пришлю схему заранее");
});
