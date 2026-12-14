import { expect, test, type Page } from "@playwright/test";

/**
 * Поход берётся из списка, а не по слагу: в базе может быть и демо-сид, и
 * импорт настоящих походов, где демо-похода нет. Закрытая запись и полный
 * состав кнопки «Записаться» не показывают, их пропускаем.
 */
async function openHikeWithFreeSpot(page: Page) {
  const links = await page
    .locator('a[href*="/hikes/"]')
    .filter({ hasText: "Можно новичкам" })
    .evaluateAll((els) => els.map((el) => el.getAttribute("href") ?? ""));
  for (const href of links) {
    await page.goto(href);
    if (await page.getByRole("button", { name: "Записаться" }).isVisible()) return;
  }
  throw new Error("Нет похода для новичков со свободными местами");
}

/**
 * Главный путь новичка: зарегистрироваться, выбрать организацию, заполнить
 * анкету и записаться на поход. Почта и телефон уникальные на каждый
 * прогон, поэтому тест повторяем на одной и той же базе.
 */
test("новый участник регистрируется и записывается на поход", async ({ page }) => {
  const run = Date.now();
  const phoneTail = String(run).slice(-7);

  await page.goto("/login?mode=register");
  await page.getByLabel("Имя и фамилия").fill("Тест Участников");
  await page.getByLabel("Почта").fill(`e2e-${run}@example.com`);
  await page.getByLabel("Пароль").fill("mountain-2026");
  await page.getByRole("button", { name: "Создать аккаунт" }).click();

  // Без выбранной организации главная ведёт в каталог.
  await expect(page).toHaveURL(/\/orgs$/);
  await page
    .getByRole("listitem")
    .filter({ hasText: "Step Up" })
    .getByRole("button", { name: "Выбрать" })
    .click();
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();

  await page.goto("/profile/edit?next=/hikes");
  await page.locator('[name="fullName"]').fill("Тест Участников");
  await page.locator('[name="phone"]').fill(`+7 701 ${phoneTail}`);
  await page.locator('[name="birthDate"]').fill("2000-05-15");
  await page.locator('label:has(input[name="fitnessLevel"][value="2"])').click();
  await page.locator('[name="emergencyName"]').fill("Близкий Человек");
  await page.locator('[name="emergencyPhone"]').fill(`+7 702 ${phoneTail}`);
  await page.locator('label:has(input[name="consent"])').click();
  await page.locator('form button[type="submit"]').last().click();

  await page.waitForURL((url) => url.pathname === "/hikes");
  await openHikeWithFreeSpot(page);
  await page.getByRole("button", { name: "Записаться" }).click();
  await expect(page.getByText("Место за тобой")).toBeVisible();

  await page.getByRole("button", { name: "Отменить запись" }).click();
  // Отмена спрашивает подтверждение: место уйдёт следующему в очереди.
  const confirm = page.getByRole("button", { name: /Да, отменить|Отменить запись/ }).last();
  await confirm.click();
  await expect(page.getByRole("button", { name: "Записаться" })).toBeVisible();
});

test("неверный пароль показывает понятную ошибку", async ({ page }) => {
  await page.goto("/login");
  await page.getByLabel("Почта").fill("guest@example.kz");
  await page.getByLabel("Пароль").fill("not-the-password");
  await page.getByRole("button", { name: "Войти" }).click();
  await expect(page.getByText("Неверная почта или пароль")).toBeVisible();
});

test("каталог организаций ищет и показывает пустой результат", async ({ page }) => {
  await page.goto("/orgs?q=несуществующийклуб");
  await expect(page.getByText("Ничего не нашли")).toBeVisible();
  await page.goto("/orgs?q=Tau");
  await expect(page.getByRole("heading", { name: "Tau Trek" })).toBeVisible();
});
