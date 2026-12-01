import { MantineProvider } from "@mantine/core";
import { render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { expect, test } from "vitest";

import { HomePage } from "./HomePage";

test("главная ведёт гостя на страницу записи", () => {
  render(
    <MantineProvider>
      <MemoryRouter>
        <HomePage />
      </MemoryRouter>
    </MantineProvider>,
  );

  expect(screen.getByRole("heading", { name: "Календарь звонков" })).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "Записаться" })).toHaveAttribute("href", "/book");
});
