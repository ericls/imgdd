import React from "react";
import { act, render, screen } from "@testing-library/react";
import { MemoryRouter, useNavigate } from "react-router";
import { afterEach, expect, it, vi } from "vitest";
import { useSearchParamState } from "./hooks";

afterEach(() => {
  vi.restoreAllMocks();
});

it("useSearchParamState follows the URL when it changes some other way", async () => {
  const consoleError = vi.spyOn(console, "error");
  let navigate: ReturnType<typeof useNavigate> = () => {};
  function Field() {
    navigate = useNavigate();
    const [value, , committed] = useSearchParamState("q", 10);
    return (
      <p>
        {value}|{committed}
      </p>
    );
  }
  render(
    <React.StrictMode>
      <MemoryRouter initialEntries={["/?q=cat"]}>
        <Field />
      </MemoryRouter>
    </React.StrictMode>,
  );
  expect(screen.getByText("cat|cat")).toBeInTheDocument();

  act(() => navigate("/?q=dog"));
  // The field takes the new term in the same render as the URL.
  expect(screen.getByText("dog|dog")).toBeInTheDocument();

  act(() => navigate("/"));
  expect(screen.getByText("|")).toBeInTheDocument();
  expect(consoleError).not.toHaveBeenCalled();
});
