import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import * as api from "../api/dictionaryApi";
import { buildSearchAddress } from "../searchAddress";
import type { SearchResult } from "../types";
import { HomeSearch, HomeSearchFallback } from "./HomeSearch";

vi.mock("next/navigation", () => ({
  useSearchParams: () => new URLSearchParams(window.location.search),
}));

const WATER = {
  id: "seoi2",
  english: ["water"],
  jyutping: "seoi2",
  traditional: "水",
  simplified: "水",
};

function mockSearch(result: Partial<SearchResult> = {}) {
  return vi
    .spyOn(api, "searchDictionary")
    .mockResolvedValue({ query: "", total: 0, entries: [], ...result });
}

function openSearch(query: string) {
  window.history.replaceState(null, "", buildSearchAddress({
    query,
    register: "",
    wordType: "",
    commonOnly: false,
  }));
  return render(<HomeSearch />);
}

function typeQuery(value: string) {
  fireEvent.change(screen.getByRole("searchbox", { name: "Search dictionary" }), {
    target: { value },
  });
}

const shorter = () => screen.queryByRole("group", { name: "Shorter searches" });
const baseLine = () => screen.queryByText(/Including results for/);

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

  it("offers shorter searches and runs the tapped one with the filters kept", async () => {
    const filters = {
      register: "spoken",
      wordType: "expression",
      commonOnly: true,
    } as const;
    window.history.replaceState(
      null,
      "",
      buildSearchAddress({ query: "how much is it", ...filters })
    );
    const spy = mockSearch();
    render(<HomeSearch />);

    fireEvent.click(await screen.findByRole("button", { name: "how much" }));

    expect(document.activeElement).toBe(screen.getByRole("region", { name: "Results" }));
    await waitFor(() =>
      expect(spy).toHaveBeenLastCalledWith({
        query: "how much",
        register: "spoken",
        wordType: "expression",
        common: true,
        signal: expect.anything(),
      })
    );
    await waitFor(
      () =>
        expect(window.location.pathname + window.location.search).toBe(
          buildSearchAddress({ query: "how much", ...filters })
        ),
      { timeout: 2000 }
    );
  });

  it("hides the shorter searches as soon as the query changes", async () => {
    mockSearch();
    openSearch("how much is it");
    expect(await screen.findByText("Try a shorter search:")).toBeTruthy();

    typeQuery("how much is that");

    expect(shorter()).toBeNull();
    expect(screen.queryByText(/No entries found/)).toBeNull();
  });

  it("offers no shorter searches while loading", async () => {
    const spy = vi.spyOn(api, "searchDictionary").mockReturnValue(new Promise(() => {}));
    openSearch("how much is it");
    await waitFor(() => expect(spy).toHaveBeenCalled());

    expect(shorter()).toBeNull();
  });

  it("offers no shorter searches after an error", async () => {
    vi.spyOn(api, "searchDictionary").mockRejectedValue(new Error("Network error"));
    openSearch("how much is it");

    expect(await screen.findByText("Network error")).toBeTruthy();
    expect(shorter()).toBeNull();
  });

  it("offers no shorter searches for an empty box", async () => {
    vi.spyOn(api, "listWords").mockResolvedValue({
      total: 0,
      limit: 8,
      offset: 0,
      entries: [],
    });
    mockSearch();
    openSearch("how much is it");
    expect(await screen.findByText("Try a shorter search:")).toBeTruthy();

    typeQuery("");

    expect(shorter()).toBeNull();
  });

  it("names the base form until the query changes, without shorter searches", async () => {
    mockSearch({ baseForm: "apple", total: 1, entries: [WATER] });
    openSearch("green apples");

    expect(await screen.findByText("Including results for \u201capple\u201d")).toBeTruthy();
    expect(shorter()).toBeNull();

    typeQuery("green apple pie");
    expect(baseLine()).toBeNull();
  });

  it("shows no base form line without a base form", async () => {
    mockSearch({ total: 1, entries: [WATER] });
    openSearch("water");

    expect(await screen.findByText("水")).toBeTruthy();
    expect(baseLine()).toBeNull();
  });

  it("shows no base form line when there are no entries", async () => {
    mockSearch({ baseForm: "apple" });
    openSearch("apples");

    expect(await screen.findByText(/No entries found/)).toBeTruthy();
    expect(baseLine()).toBeNull();
  });
});
