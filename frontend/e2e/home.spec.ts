import { expect, test } from "@playwright/test";

test("гость с главной переходит к записи на встречу", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { name: "Календарь звонков" })).toBeVisible();

  await page.getByRole("link", { name: "Записаться" }).click();

  await expect(page).toHaveURL("/book");
  await expect(page.getByText("Запись скоро будет доступна")).toBeVisible();
});
