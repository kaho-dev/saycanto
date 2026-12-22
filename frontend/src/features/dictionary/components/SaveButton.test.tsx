import { fireEvent, render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { ComponentType } from "react";

let SaveButton: ComponentType<{ id: string; label: string }>;

beforeEach(async () => {
  vi.resetModules();
  localStorage.clear();
  vi.restoreAllMocks();
  const mod = await import("./SaveButton");
  SaveButton = mod.SaveButton;
});

describe("SaveButton", () => {
  it("renders Save by default with aria-pressed false", () => {
    render(<SaveButton id="m4-goi1" label="m4 goi1" />);

    const button = screen.getByRole("button", { name: "Save m4 goi1" });
    expect(button).toHaveAttribute("aria-pressed", "false");
    expect(screen.getByText("Save")).toBeInTheDocument();
  });

  it("toggles to Saved and persists to LocalStorage", () => {
    render(<SaveButton id="m4-goi1" label="m4 goi1" />);

    fireEvent.click(screen.getByRole("button", { name: "Save m4 goi1" }));

    const button = screen.getByRole("button", {
      name: "Remove m4 goi1 from saved",
    });
    expect(button).toHaveAttribute("aria-pressed", "true");
    expect(screen.getByText("Saved")).toBeInTheDocument();
    expect(
      JSON.parse(localStorage.getItem("saycanto:saved-words") ?? "[]")
    ).toEqual(["m4-goi1"]);
  });

  it("makes no network call when toggled", () => {
    const fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);

    render(<SaveButton id="m4-goi1" label="m4 goi1" />);
    fireEvent.click(screen.getByRole("button", { name: "Save m4 goi1" }));

    expect(fetchMock).not.toHaveBeenCalled();
    vi.unstubAllGlobals();
  });
});
