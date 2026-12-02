import { expect, test } from "@playwright/test";

// Пароль — `********`: любое правдоподобное значение betterleaks считает утечкой.

test("владелец выходит и снова входит", async ({ page }) => {
  // Логин уникален на каждый запуск (база может пережить прошлый прогон)
  // и не совпадает с параллельным сценарием регистрации.
  const username = `login-${Date.now()}`;
  const greeting = `Вы вошли как Иван Петров (@${username})`;

  await page.goto("/register");
  await page.getByLabel("Имя").fill("Иван Петров");
  await page.getByLabel("Почта").fill(`${username}@example.com`);
  await page.getByLabel("Логин").fill(username);
  await page.getByLabel("Пароль", { exact: true }).fill("********");
  await page.getByLabel("Повтор пароля").fill("********");
  await page.getByRole("button", { name: "Зарегистрироваться" }).click();
  await expect(page.getByText(greeting)).toBeVisible();

  await page.getByRole("button", { name: "Выйти" }).click();
  await expect(page).toHaveURL("/login");

  // Сессии больше нет: /me снова ведёт на вход.
  await page.goto("/me");
  await expect(page).toHaveURL("/login");

  await page.getByLabel("Логин или почта").fill(username.toUpperCase());
  await page.getByLabel("Пароль").fill("********");
  await page.getByRole("button", { name: "Войти" }).click();

  await expect(page).toHaveURL("/me");
  await expect(page.getByText(greeting)).toBeVisible();
});
