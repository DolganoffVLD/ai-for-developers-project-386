import { expect, test } from "@playwright/test";

// Пароль — `********`: любое правдоподобное значение betterleaks считает утечкой.

test("владелец регистрируется и попадает на /me", async ({ page }) => {
  // Логин уникален на каждый запуск: база может пережить прошлый прогон.
  const username = `owner-${Date.now()}`;

  await page.goto("/register");
  await page.getByLabel("Имя").fill("Иван Петров");
  await page.getByLabel("Почта").fill(`${username}@example.com`);
  await page.getByLabel("Логин").fill(username);
  await page.getByLabel("Пароль", { exact: true }).fill("********");
  await page.getByLabel("Повтор пароля").fill("********");
  await page.getByRole("button", { name: "Зарегистрироваться" }).click();

  await expect(page).toHaveURL("/me");
  await expect(page.getByText(`Вы вошли как Иван Петров (@${username})`)).toBeVisible();

  // Сессия в cookie: после перезагрузки владелец всё ещё вошёл.
  await page.reload();
  await expect(page.getByText(`Вы вошли как Иван Петров (@${username})`)).toBeVisible();

  // В шапке главной вошедший владелец видит своё имя со ссылкой на /me.
  await page.goto("/");
  await expect(page.getByRole("link", { name: "Иван Петров" })).toHaveAttribute("href", "/me");
});
