import { MantineProvider } from "@mantine/core";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router";
import { afterEach, expect, test, vi } from "vitest";

import { LoginPage } from "./LoginPage";
import { MePage } from "./MePage";

// Пароль в тестах — `********`: любое правдоподобное значение betterleaks считает утечкой.

const owner = { name: "Иван Петров", email: "ivan@example.com", username: "ivan" };

afterEach(() => {
  vi.unstubAllGlobals();
});

function json(status: number, body: unknown) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

// stubApi подменяет fetch: ответ входа задаёт тест, «кто я» отвечает владельцем.
function stubApi(loginResponse: () => Response) {
  const fetchMock = vi.fn<typeof fetch>(async (input) => {
    const url = input.toString();
    if (url === "/api/login") return loginResponse();
    if (url === "/api/me") return json(200, owner);
    throw new Error(`unexpected request ${url}`);
  });
  vi.stubGlobal("fetch", fetchMock);
  return fetchMock;
}

function renderPage() {
  render(
    <MantineProvider>
      <QueryClientProvider client={new QueryClient()}>
        <MemoryRouter initialEntries={["/login"]}>
          <Routes>
            <Route path="/login" element={<LoginPage />} />
            <Route path="/register" element={<p>Страница регистрации</p>} />
            <Route path="/me" element={<MePage />} />
          </Routes>
        </MemoryRouter>
      </QueryClientProvider>
    </MantineProvider>,
  );
}

function fillAndSubmit() {
  fireEvent.change(screen.getByLabelText("Логин или почта"), {
    target: { value: "Ivan@Example.com" },
  });
  fireEvent.change(screen.getByLabelText("Пароль"), { target: { value: "********" } });
  fireEvent.click(screen.getByRole("button", { name: "Войти" }));
}

test("после входа владелец попадает на /me", async () => {
  const fetchMock = stubApi(() => json(200, owner));
  renderPage();

  fillAndSubmit();

  expect(await screen.findByText("Вы вошли как Иван Петров (@ivan)")).toBeInTheDocument();
  expect(fetchMock).toHaveBeenCalledWith(
    "/api/login",
    expect.objectContaining({
      method: "POST",
      body: JSON.stringify({ login: "Ivan@Example.com", password: "********" }),
    }),
  );
});

test("неверные данные показываются общим сообщением", async () => {
  stubApi(() => json(401, { message: "Неверный логин или пароль" }));
  renderPage();

  fillAndSubmit();

  expect(await screen.findByText("Неверный логин или пароль")).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Войти" })).toBeInTheDocument();
});

test("со страницы входа можно перейти на регистрацию", () => {
  stubApi(() => json(200, owner));
  renderPage();

  fireEvent.click(screen.getByRole("link", { name: "Зарегистрироваться" }));

  expect(screen.getByText("Страница регистрации")).toBeInTheDocument();
});
