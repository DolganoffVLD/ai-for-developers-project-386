import { MantineProvider } from "@mantine/core";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { afterEach, expect, test, vi } from "vitest";

import { HomePage } from "./HomePage";

afterEach(() => {
  vi.unstubAllGlobals();
});

// stubMe подменяет fetch: «кто я» отвечает заданным ответом.
function stubMe(response: () => Response) {
  vi.stubGlobal(
    "fetch",
    vi.fn<typeof fetch>(async (input) => {
      const url = input.toString();
      if (url === "/api/me") return response();
      throw new Error(`unexpected request ${url}`);
    }),
  );
}

function renderPage() {
  render(
    <MantineProvider>
      <QueryClientProvider client={new QueryClient()}>
        <MemoryRouter>
          <HomePage />
        </MemoryRouter>
      </QueryClientProvider>
    </MantineProvider>,
  );
}

test("главная ведёт гостя к записи на встречу", () => {
  stubMe(() => new Response(null, { status: 401 }));
  renderPage();

  expect(screen.getByRole("heading", { name: "Календарь звонков" })).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "Записаться" })).toHaveAttribute("href", "/book");
});

test("без сессии в шапке ссылки на вход и регистрацию", async () => {
  stubMe(() => new Response(null, { status: 401 }));
  renderPage();

  expect(await screen.findByRole("link", { name: "Войти" })).toHaveAttribute("href", "/login");
  expect(screen.getByRole("link", { name: "Зарегистрироваться" })).toHaveAttribute(
    "href",
    "/register",
  );
});

test("с сессией в шапке имя владельца ведёт на /me", async () => {
  stubMe(
    () =>
      new Response(
        JSON.stringify({ name: "Иван Петров", email: "ivan@example.com", username: "ivan" }),
        { status: 200, headers: { "Content-Type": "application/json" } },
      ),
  );
  renderPage();

  expect(await screen.findByRole("link", { name: "Иван Петров" })).toHaveAttribute("href", "/me");
  expect(screen.queryByRole("link", { name: "Войти" })).not.toBeInTheDocument();
  expect(screen.queryByRole("link", { name: "Зарегистрироваться" })).not.toBeInTheDocument();
});
