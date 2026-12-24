import { render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import * as api from "../api/dictionaryApi";
import { HomeSearch, HomeSearchFallback } from "./HomeSearch";

vi.mock("next/navigation", () => ({
  useSearchParams: () => new URLSearchParams(window.location.search),
}));

describe("HomeSearch", () => {
  beforeEach(() => {
    vi.restoreAllMocks();
    window.history.replaceState(null, "", "/");
    sessionStorage.clear();
  });

  it("shows the query from the address and its results", async () => {
    window.history.replaceState(null, "", "/?q=water");
    vi.spyOn(api, "searchDictionary").mockResolvedValue({
      query: "water",
      total: 1,
      entries: [
        { id: "seoi2", english: ["water"], jyutping: "seoi2", traditional: "水", simplified: "水" },
      ],
    });

    render(<HomeSearch />);

    expect(screen.getByRole("searchbox", { name: "Search dictionary" })).toHaveProperty(
      "value",
      "water"
    );
    expect(screen.queryByText(/No entries found/)).toBeNull();
    expect(await screen.findByText("水")).toBeTruthy();
  });

  it("shows the search controls in the fallback", () => {
    render(<HomeSearchFallback />);

    expect(screen.getByRole("searchbox", { name: "Search dictionary" })).toBeTruthy();
    expect(screen.getByRole("group", { name: "Quick search suggestions" })).toBeTruthy();
    expect(screen.getByRole("group", { name: "Jyutping tone colours" })).toBeTruthy();
  });
});
