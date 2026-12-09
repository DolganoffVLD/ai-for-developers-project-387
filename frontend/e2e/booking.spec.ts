import { expect, type Page, test } from "@playwright/test";

// chooseSlot выбирает в календаре последний доступный день окна записи и первый слот в нём;
// возвращает подпись слота «ЧЧ:ММ–ЧЧ:ММ». Последний день окна — не сегодня, поэтому слот
// не пройдёт, пока идёт сценарий; от дня недели запуска сценарий не зависит.
async function chooseSlot(page: Page) {
  const nextMonth = page.getByRole("button", { name: "Следующий месяц" });
  while (await nextMonth.isEnabled()) await nextMonth.click();
  await page
    .getByRole("button", { name: /^\d{1,2} [а-я]+ \d{4}$/, disabled: false })
    .last()
    .click();
  const slot = page.getByRole("list", { name: "Свободное время" }).getByRole("button").first();
  const label = (await slot.textContent()) ?? "";
  await slot.click();
  return label;
}

async function book(page: Page, name: string, email: string, comment?: string) {
  await page.getByLabel("Имя").fill(name);
  await page.getByLabel("Почта").fill(email);
  if (comment !== undefined) {
    await page.getByLabel("Комментарий для владельца").fill(comment);
  }
  await page.getByRole("button", { name: "Записаться" }).click();
}

test("владелец создаёт тип, гость записывается с комментарием, второй гость на то же время видит конфликт, владелец видит комментарий в предстоящих", async ({
  page,
  browser,
}) => {
  // База e2e переживает запуски, поэтому тип встречи каждый раз новый.
  const id = `e2e-booking-${Date.now()}`;
  const title = `Созвон ${id}`;
  await page.goto("/admin/event-types");
  await page.getByLabel("Id").fill(id);
  await page.getByLabel("Название").fill(title);
  await page.getByLabel("Длительность, минут").fill("30");
  await page.getByRole("button", { name: "Создать" }).click();
  await expect(page.getByRole("link", { name: `/book/${id}` })).toBeVisible();

  // Два гостя одновременно выбрали одно и то же время.
  const other = await (await browser.newContext()).newPage();
  await page.goto(`/book/${id}`);
  await other.goto(`/book/${id}`);
  const slot = await chooseSlot(page);
  expect(await chooseSlot(other)).toBe(slot);

  // Первый гость оставляет владельцу многострочный комментарий.
  const comment = "Обсудить архитектуру бэкенда.\nПришлю схему заранее.";
  await book(page, "Анна Смирнова", "anna@example.com", comment);
  await expect(page.getByRole("heading", { name: "Вы записаны" })).toBeVisible();
  await expect(page.getByText(title)).toBeVisible();
  await expect(page.getByText(`${slot} по Москве (UTC+3)`)).toBeVisible();
  // Экран успеха комментарий не показывает.
  await expect(page.getByText("Пришлю схему заранее")).toHaveCount(0);

  // Второй гость оставляет свой комментарий и получает конфликт на то же время.
  await book(other, "Пётр Иванов", "petr@example.com", "Разобрать текущую архитектуру");
  await expect(other.getByText("Это время уже занято. Выберите другой слот")).toBeVisible();
  // Слоты обновились: занятое время пропало.
  await expect(
    other
      .getByRole("list", { name: "Свободное время" })
      .getByRole("button", { name: slot, exact: true }),
  ).toHaveCount(0);
  // Гость выбирает другое время — имя, почта и комментарий остались.
  await chooseSlot(other);
  await expect(other.getByLabel("Имя")).toHaveValue("Пётр Иванов");
  await expect(other.getByLabel("Почта")).toHaveValue("petr@example.com");
  await expect(other.getByLabel("Комментарий для владельца")).toHaveValue(
    "Разобрать текущую архитектуру",
  );

  // Соседний сценарий: третий гость записывается без комментария.
  await page.goto(`/book/${id}`);
  await chooseSlot(page);
  await book(page, "Мария Кузнецова", "maria@example.com");
  await expect(page.getByRole("heading", { name: "Вы записаны" })).toBeVisible();

  // Владелец видит комментарий первого гостя в «Предстоящих встречах».
  await page.goto("/admin/event-types");
  await page.getByRole("link", { name: "Предстоящие встречи" }).click();
  await expect(page).toHaveURL("/admin/bookings");
  const items = page.getByRole("listitem").filter({ hasText: title });
  // Конфликтная запись второго гостя нигде не сохранилась.
  await expect(items).toHaveCount(2);
  const anna = items.filter({ hasText: "Анна Смирнова" });
  await expect(anna.getByText(`${slot} по Москве (UTC+3)`)).toBeVisible();
  await expect(anna.getByText(`${title}, 30 минут`)).toBeVisible();
  await expect(anna.getByText("Анна Смирнова, anna@example.com")).toBeVisible();
  await expect(anna.getByText("Комментарий гостя")).toBeVisible();
  await expect(anna.getByText("Обсудить архитектуру бэкенда.")).toBeVisible();
  await expect(anna.getByText("Пришлю схему заранее.")).toBeVisible();
  // У записи без комментария нет ни подписи, ни пустого блока.
  const maria = items.filter({ hasText: "Мария Кузнецова" });
  await expect(maria.getByText("Комментарий гостя")).toHaveCount(0);
});
