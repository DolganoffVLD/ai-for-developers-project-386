import { MantineProvider } from "@mantine/core";
import { render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { expect, test } from "vitest";

import { BookPage } from "./BookPage";

test("заглушка записи сообщает, что запись скоро появится, и ведёт на главную", () => {
  render(
    <MantineProvider>
      <MemoryRouter>
        <BookPage />
      </MemoryRouter>
    </MantineProvider>,
  );

  expect(screen.getByText("Запись скоро будет доступна")).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "На главную" })).toHaveAttribute("href", "/");
});
