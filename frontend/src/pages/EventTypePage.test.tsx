import { fireEvent, screen, within } from "@testing-library/react";
import { Route, Routes } from "react-router";
import { afterEach, expect, test, vi } from "vitest";

import { json, renderAt } from "../test/utils";
import { EventTypePage } from "./EventTypePage";

afterEach(() => {
  vi.unstubAllGlobals();
});

const owner = {
  name: "Владелец календаря",
  timeZone: "Europe/Moscow",
  workDays: ["monday", "tuesday", "wednesday", "thursday", "friday"],
  workDayStart: "09:00",
  workDayEnd: "18:00",
  slotStepMinutes: 30,
  bookingWindowDays: 14,
};

const consultation = {
  id: "consultation",
  title: "Консультация",
  description: "Разберём ваш вопрос за час",
  durationMinutes: 60,
};

// Свободное время есть только 7 и 8 декабря.
const slots = [
  { start: "2026-12-07T08:30:00Z", end: "2026-12-07T09:30:00Z" },
  { start: "2026-12-08T06:00:00Z", end: "2026-12-08T07:00:00Z" },
  { start: "2026-12-08T07:30:00Z", end: "2026-12-08T08:30:00Z" },
];

function stubApi(eventType: Response = json(200, consultation)) {
  vi.stubGlobal(
    "fetch",
    vi.fn<typeof fetch>(async (input) => {
      switch (input.toString()) {
        case "/api/owner":
          return json(200, owner);
        case "/api/event-types/consultation":
          return eventType;
        case "/api/event-types/consultation/slots":
          return json(200, slots);
        default:
          throw new Error(`unexpected request ${input.toString()}`);
      }
    }),
  );
}

function renderPage() {
  renderAt(
    "/book/consultation",
    <Routes>
      <Route path="/book/:id" element={<EventTypePage />} />
    </Routes>,
  );
}

test("гость видит тип встречи и календарь, где доступны только дни со свободным временем", async () => {
  stubApi();
  renderPage();

  expect(await screen.findByRole("heading", { name: "Консультация" })).toBeInTheDocument();
  expect(screen.getByText("Разберём ваш вопрос за час")).toBeInTheDocument();
  expect(screen.getByText("60 минут")).toBeInTheDocument();

  expect(await screen.findByRole("button", { name: "7 декабря 2026" })).toBeEnabled();
  expect(screen.getByRole("button", { name: "8 декабря 2026" })).toBeEnabled();
  // День окна без слотов, выходной и день за окном.
  expect(screen.getByRole("button", { name: "9 декабря 2026" })).toBeDisabled();
  expect(screen.getByRole("button", { name: "12 декабря 2026" })).toBeDisabled();
  expect(screen.getByRole("button", { name: "21 декабря 2026" })).toBeDisabled();
});

test("выбрав дату, гость видит свободное время этого дня по Москве с началом и концом", async () => {
  stubApi();
  renderPage();

  fireEvent.click(await screen.findByRole("button", { name: "8 декабря 2026" }));

  const list = screen.getByRole("list", { name: "Свободное время" });
  expect(
    within(list)
      .getAllByRole("listitem")
      .map((item) => item.textContent),
  ).toEqual(["09:00–10:00", "10:30–11:30"]);
  expect(screen.getByText("по Москве (UTC+3)")).toBeInTheDocument();
});

test("по неизвестному id гость видит «Тип встречи не найден» и ссылку на список типов", async () => {
  stubApi(json(404, { message: "Тип встречи не найден" }));
  renderPage();

  expect(await screen.findByRole("heading", { name: "Тип встречи не найден" })).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "К списку типов встреч" })).toHaveAttribute(
    "href",
    "/book",
  );
});
