import { expect, test } from "@playwright/test";

test("владелец создаёт тип встречи в админке, гость видит его в списке", async ({ page }) => {
  // База e2e переживает запуски и повторы теста, поэтому id и название каждый раз новые.
  const id = `e2e-${Date.now()}`;
  const title = `Разбор резюме ${id}`;

  await page.goto("/");
  await page.getByRole("link", { name: "Админка" }).click();
  await expect(page).toHaveURL("/admin/event-types");

  await page.getByLabel("Id").fill(id);
  await page.getByLabel("Название").fill(title);
  await page.getByLabel("Описание").fill("Пройдёмся по вашему резюме");
  await page.getByLabel("Длительность, минут").fill("45");
  await page.getByRole("button", { name: "Создать" }).click();
  await expect(page.getByRole("link", { name: `/book/${id}` })).toBeVisible();

  await page.getByRole("link", { name: "На главную" }).click();
  await page.getByRole("link", { name: "Записаться" }).click();
  await expect(page).toHaveURL("/book");

  const item = page.getByRole("listitem").filter({ hasText: title });
  await expect(item.getByText("Пройдёмся по вашему резюме")).toBeVisible();
  await expect(item.getByText("45 минут")).toBeVisible();
  await expect(item.getByRole("link", { name: title })).toHaveAttribute("href", `/book/${id}`);
});
