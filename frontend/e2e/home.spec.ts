import { expect, test } from "@playwright/test";

test("главная открывается и видит API", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { name: "Календарь звонков" })).toBeVisible();
  await expect(page.getByText("API: ok")).toBeVisible();
});
