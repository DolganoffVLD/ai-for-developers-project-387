import { screen, within } from "@testing-library/react";
import { Route, Routes } from "react-router";
import { afterEach, expect, test, vi } from "vitest";

import { json, renderAt, stubFetch } from "../test/utils";
import { BookPage } from "./BookPage";

afterEach(() => {
  vi.unstubAllGlobals();
});

function renderPage() {
  renderAt(
    "/book",
    <Routes>
      <Route path="/book" element={<BookPage />} />
    </Routes>,
  );
}

test("гость видит типы встреч с описанием и длительностью, каждый ведёт на свою страницу", async () => {
  stubFetch((path) => {
    if (path === "/api/event-types") {
      return json(200, [
        {
          id: "intro",
          title: "Знакомство",
          description: "Короткий звонок, чтобы познакомиться",
          durationMinutes: 15,
        },
        { id: "consultation", title: "Консультация", durationMinutes: 60 },
      ]);
    }
    throw new Error(`unexpected request ${path}`);
  });
  renderPage();

  const [intro, consultation] = await screen.findAllByRole("listitem");
  expect(within(intro).getByRole("link", { name: "Знакомство" })).toHaveAttribute(
    "href",
    "/book/intro",
  );
  expect(within(intro).getByText("Короткий звонок, чтобы познакомиться")).toBeInTheDocument();
  expect(within(intro).getByText("15 минут")).toBeInTheDocument();
  expect(within(consultation).getByRole("link", { name: "Консультация" })).toHaveAttribute(
    "href",
    "/book/consultation",
  );
  expect(within(consultation).getByText("60 минут")).toBeInTheDocument();
});
