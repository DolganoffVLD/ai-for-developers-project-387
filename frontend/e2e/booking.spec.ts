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

async function book(page: Page, name: string, email: string) {
  await page.getByLabel("Имя").fill(name);
  await page.getByLabel("Почта").fill(email);
  await page.getByRole("button", { name: "Записаться" }).click();
}

test("владелец создаёт тип, гость записывается на свободный слот, второй гость на то же время видит конфликт, владелец видит запись в предстоящих", async ({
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

  await book(page, "Анна Смирнова", "anna@example.com");
  await expect(page.getByRole("heading", { name: "Вы записаны" })).toBeVisible();
  await expect(page.getByText(title)).toBeVisible();
  await expect(page.getByText(`${slot} по Москве (UTC+3)`)).toBeVisible();

  await book(other, "Пётр Иванов", "petr@example.com");
  await expect(other.getByText("Это время уже занято. Выберите другой слот")).toBeVisible();
  // Слоты обновились: занятое время пропало.
  await expect(
    other
      .getByRole("list", { name: "Свободное время" })
      .getByRole("button", { name: slot, exact: true }),
  ).toHaveCount(0);
  // Гость выбирает другое время — имя и почта остались.
  await chooseSlot(other);
  await expect(other.getByLabel("Имя")).toHaveValue("Пётр Иванов");
  await expect(other.getByLabel("Почта")).toHaveValue("petr@example.com");

  // Владелец видит запись первого гостя в «Предстоящих встречах».
  await page.goto("/admin/event-types");
  await page.getByRole("link", { name: "Предстоящие встречи" }).click();
  await expect(page).toHaveURL("/admin/bookings");
  const item = page.getByRole("listitem").filter({ hasText: title });
  await expect(item.getByText(`${slot} по Москве (UTC+3)`)).toBeVisible();
  await expect(item.getByText(`${title}, 30 минут`)).toBeVisible();
  await expect(item.getByText("Анна Смирнова, anna@example.com")).toBeVisible();
});
