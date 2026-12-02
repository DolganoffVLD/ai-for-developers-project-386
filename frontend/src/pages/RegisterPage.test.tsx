import { MantineProvider } from "@mantine/core";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router";
import { afterEach, expect, test, vi } from "vitest";

import { MePage } from "./MePage";
import { RegisterPage } from "./RegisterPage";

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

// stubApi подменяет fetch: ответ регистрации задаёт тест, «кто я» отвечает владельцем.
function stubApi(registerResponse: () => Response) {
  const fetchMock = vi.fn<typeof fetch>(async (input) => {
    const url = input.toString();
    if (url === "/api/register") return registerResponse();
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
        <MemoryRouter initialEntries={["/register"]}>
          <Routes>
            <Route path="/register" element={<RegisterPage />} />
            <Route path="/me" element={<MePage />} />
            <Route path="/login" element={<p>Страница входа</p>} />
          </Routes>
        </MemoryRouter>
      </QueryClientProvider>
    </MantineProvider>,
  );
}

function fill(label: string, value: string) {
  fireEvent.change(screen.getByLabelText(label), { target: { value } });
}

function fillForm({ repeat = "********" } = {}) {
  fill("Имя", "Иван Петров");
  fill("Почта", "ivan@example.com");
  fill("Логин", "ivan");
  fill("Пароль", "********");
  fill("Повтор пароля", repeat);
}

function submit() {
  fireEvent.click(screen.getByRole("button", { name: "Зарегистрироваться" }));
}

test("несовпадающие пароли не отправляются", () => {
  const fetchMock = stubApi(() => json(201, owner));
  renderPage();

  fillForm({ repeat: "*********" });
  submit();

  expect(screen.getByText("Пароли не совпадают")).toBeInTheDocument();
  expect(fetchMock).not.toHaveBeenCalled();
});

test("неверный логин не отправляется", () => {
  const fetchMock = stubApi(() => json(201, owner));
  renderPage();

  fillForm();
  fill("Логин", "Ivan");
  submit();

  expect(
    screen.getByText("Логин: 3–30 символов, латиница в нижнем регистре, цифры и дефис не по краям"),
  ).toBeInTheDocument();
  expect(fetchMock).not.toHaveBeenCalled();
});

test("занятый логин показывается под полем логина", async () => {
  stubApi(() => json(409, { field: "username", message: "Этот логин уже занят" }));
  renderPage();

  fillForm();
  submit();

  expect(await screen.findByText("Этот логин уже занят")).toBeInTheDocument();
  expect(screen.getByLabelText("Логин")).toHaveAccessibleDescription(
    expect.stringContaining("Этот логин уже занят"),
  );
});

test("ошибки проверки на сервере показываются под своими полями", async () => {
  stubApi(() =>
    json(422, {
      errors: [
        { field: "username", message: "Этот логин зарезервирован, выберите другой" },
        { field: "email", message: "Введите почту в формате name@example.com" },
      ],
    }),
  );
  renderPage();

  fillForm();
  submit();

  expect(await screen.findByLabelText("Логин")).toHaveAccessibleDescription(
    expect.stringContaining("Этот логин зарезервирован, выберите другой"),
  );
  expect(screen.getByLabelText("Почта")).toHaveAccessibleDescription(
    expect.stringContaining("Введите почту в формате name@example.com"),
  );
});

test("после регистрации владелец попадает на /me", async () => {
  const fetchMock = stubApi(() => json(201, owner));
  renderPage();

  fillForm();
  submit();

  expect(await screen.findByText("Вы вошли как Иван Петров (@ivan)")).toBeInTheDocument();
  expect(fetchMock).toHaveBeenCalledWith(
    "/api/register",
    expect.objectContaining({
      method: "POST",
      body: JSON.stringify({
        name: "Иван Петров",
        email: "ivan@example.com",
        username: "ivan",
        password: "********",
      }),
    }),
  );
});

test("ошибка сервера показывается над кнопкой", async () => {
  stubApi(() => new Response("boom", { status: 500 }));
  renderPage();

  fillForm();
  submit();

  expect(
    await screen.findByText("Не удалось зарегистрироваться, попробуйте ещё раз"),
  ).toBeInTheDocument();
});

test("с регистрации можно перейти на вход", () => {
  stubApi(() => json(201, owner));
  renderPage();

  fireEvent.click(screen.getByRole("link", { name: "Войти" }));

  expect(screen.getByText("Страница входа")).toBeInTheDocument();
});
