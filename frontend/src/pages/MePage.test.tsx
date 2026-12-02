import { MantineProvider } from "@mantine/core";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router";
import { afterEach, expect, test, vi } from "vitest";

import { MePage } from "./MePage";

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

// stubApi подменяет fetch: «кто я» отвечает владельцем, пока он не вышел.
function stubApi({ signedIn }: { signedIn: boolean }) {
  let session = signedIn;
  const fetchMock = vi.fn<typeof fetch>(async (input) => {
    const url = input.toString();
    if (url === "/api/me") {
      return session ? json(200, owner) : json(401, { message: "Нужно войти" });
    }
    if (url === "/api/logout") {
      session = false;
      return new Response(null, { status: 204 });
    }
    throw new Error(`unexpected request ${url}`);
  });
  vi.stubGlobal("fetch", fetchMock);
  return fetchMock;
}

function renderPage() {
  render(
    <MantineProvider>
      <QueryClientProvider client={new QueryClient()}>
        <MemoryRouter initialEntries={["/me"]}>
          <Routes>
            <Route path="/me" element={<MePage />} />
            <Route path="/login" element={<p>Страница входа</p>} />
          </Routes>
        </MemoryRouter>
      </QueryClientProvider>
    </MantineProvider>,
  );
}

test("без сессии /me перекидывает на /login", async () => {
  stubApi({ signedIn: false });
  renderPage();

  expect(await screen.findByText("Страница входа")).toBeInTheDocument();
});

test("кнопка «Выйти» завершает сессию и ведёт на /login", async () => {
  const fetchMock = stubApi({ signedIn: true });
  renderPage();

  fireEvent.click(await screen.findByRole("button", { name: "Выйти" }));

  expect(await screen.findByText("Страница входа")).toBeInTheDocument();
  expect(fetchMock).toHaveBeenCalledWith(
    "/api/logout",
    expect.objectContaining({ method: "POST" }),
  );
});
