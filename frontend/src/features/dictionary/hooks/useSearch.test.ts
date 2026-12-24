import { act, renderHook } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { useSearch } from "./useSearch";
import * as api from "../api/dictionaryApi";

vi.mock("next/navigation", () => ({
  useSearchParams: () => new URLSearchParams(window.location.search),
}));

function openAt(address: string) {
  window.history.replaceState(null, "", address);
}

function currentAddress() {
  return window.location.pathname + window.location.search;
}

function type(result: { current: ReturnType<typeof useSearch> }, query: string) {
  act(() => result.current.setQuery(query));
}

describe("useSearch", () => {
  beforeEach(() => {
    vi.useFakeTimers();
    vi.restoreAllMocks();
    openAt("/");
    sessionStorage.clear();
  });

  it("returns empty entries when query is blank", () => {
    const { result } = renderHook(() => useSearch(100));
    expect(result.current.entries).toEqual([]);
    expect(result.current.loading).toBe(false);
  });

  it("debounces search and populates entries", async () => {
    const spy = vi.spyOn(api, "searchDictionary").mockResolvedValue({
      query: "thank",
      total: 1,
      entries: [
        {
          id: "m4-goi1",
          english: ["thank you"],
          jyutping: "m4 goi1",
          traditional: "唔該",
          simplified: "唔该",
        },
      ],
    });

    const { result } = renderHook(() => useSearch(150));
    act(() => {
      result.current.setQuery("thank");
    });

    expect(spy).not.toHaveBeenCalled();

    await act(async () => {
      vi.advanceTimersByTime(150);
    });

    expect(spy).toHaveBeenCalledTimes(1);
    expect(result.current.entries).toHaveLength(1);
    expect(result.current.entries[0].jyutping).toBe("m4 goi1");
  });

  it("sets error message on API failure", async () => {
    vi.spyOn(api, "searchDictionary").mockRejectedValue(
      new Error("Network error")
    );

    const { result } = renderHook(() => useSearch(50));
    act(() => {
      result.current.setQuery("water");
    });

    await act(async () => {
      vi.advanceTimersByTime(50);
    });

    expect(result.current.error).toBe("Network error");
  });

  it("refetches with common=true when commonOnly is toggled on, composing with register and wordType", async () => {
    const spy = vi.spyOn(api, "searchDictionary").mockResolvedValue({
      query: "thank",
      total: 0,
      entries: [],
    });

    const { result } = renderHook(() => useSearch(100));
    act(() => {
      result.current.setQuery("thank");
      result.current.setRegister("spoken");
      result.current.setWordType("expression");
    });
    await act(async () => {
      vi.advanceTimersByTime(100);
    });

    expect(spy).toHaveBeenCalledWith({
      query: "thank",
      register: "spoken",
      wordType: "expression",
      common: false,
      signal: expect.anything(),
    });

    act(() => {
      result.current.setCommonOnly(true);
    });
    await act(async () => {
      vi.advanceTimersByTime(100);
    });

    expect(spy).toHaveBeenLastCalledWith({
      query: "thank",
      register: "spoken",
      wordType: "expression",
      common: true,
      signal: expect.anything(),
    });
  });

  it("makes no request when the query is empty, even if commonOnly is toggled", async () => {
    const spy = vi.spyOn(api, "searchDictionary").mockResolvedValue({
      query: "",
      total: 0,
      entries: [],
    });

    const { result } = renderHook(() => useSearch(100));
    act(() => {
      result.current.setCommonOnly(true);
    });
    await act(async () => {
      vi.advanceTimersByTime(100);
    });

    expect(spy).not.toHaveBeenCalled();
    expect(result.current.entries).toEqual([]);
  });

  describe("answered search", () => {
    async function wait() {
      await act(async () => {
        vi.advanceTimersByTime(100);
      });
    }

    it("exposes baseForm and clears it when a response has none", async () => {
      vi.spyOn(api, "searchDictionary")
        .mockResolvedValueOnce({ query: "apples", baseForm: "apple", total: 0, entries: [] })
        .mockResolvedValue({ query: "water", total: 0, entries: [] });
      const { result } = renderHook(() => useSearch(100));
      type(result, "apples");
      await wait();
      expect(result.current.baseForm).toBe("apple");

      type(result, "water");
      await wait();
      expect(result.current.baseForm).toBe("");
    });

    it("is settled only while the answer matches the search", async () => {
      vi.spyOn(api, "searchDictionary").mockResolvedValue({
        query: "apples",
        baseForm: "apple",
        total: 0,
        entries: [],
      });
      const { result } = renderHook(() => useSearch(100));
      expect(result.current.settled).toBe(false);

      type(result, "apples");
      expect(result.current.settled).toBe(false);
      await wait();
      expect(result.current.settled).toBe(true);

      for (const change of [
        () => result.current.setRegister("formal"),
        () => result.current.setWordType("noun"),
        () => result.current.setCommonOnly(true),
      ]) {
        act(change);
        expect(result.current.settled).toBe(false);
        await wait();
        expect(result.current.settled).toBe(true);
      }

      type(result, "");
      expect(result.current).toMatchObject({ settled: false, baseForm: "" });
      type(result, "apples");
      expect(result.current.settled).toBe(false);
    });

    it("is not settled while loading or after an error", async () => {
      let fail: (reason: Error) => void = () => {};
      vi.spyOn(api, "searchDictionary").mockReturnValue(
        new Promise((_, reject) => {
          fail = reject;
        })
      );
      const { result } = renderHook(() => useSearch(100));
      type(result, "water");
      await wait();
      expect(result.current).toMatchObject({ loading: true, settled: false });

      await act(async () => fail(new Error("Network error")));
      expect(result.current).toMatchObject({ loading: false, settled: false });
    });
  });

  describe("going back to an answered search", () => {
    async function searchThenStart(second: Promise<never>) {
      vi.spyOn(api, "searchDictionary")
        .mockResolvedValueOnce({ query: "water", total: 0, entries: [] })
        .mockReturnValue(second);
      const { result } = renderHook(() => useSearch(100));
      for (const query of ["water", "rice"]) {
        type(result, query);
        await act(async () => {
          vi.advanceTimersByTime(100);
        });
      }
      type(result, "water");
      return result;
    }

    it("is not settled while the other request was still loading", async () => {
      const result = await searchThenStart(new Promise(() => {}));
      expect(result.current).toMatchObject({ loading: true, settled: false });
    });

    it("is not settled while the other request's error is shown", async () => {
      const failed = Promise.reject<never>(new Error("Network error"));
      failed.catch(() => {});
      const result = await searchThenStart(failed);
      expect(result.current).toMatchObject({
        error: "Network error",
        loading: false,
        settled: false,
      });
    });
  });

  describe("page address", () => {
    beforeEach(() => {
      vi.spyOn(api, "searchDictionary").mockResolvedValue({
        query: "water",
        total: 0,
        entries: [],
      });
    });

    it("writes /?q=water without adding history", () => {
      const length = window.history.length;
      const { result } = renderHook(() => useSearch());
      type(result, "water");

      expect(currentAddress()).toBe("/?q=water");
      expect(window.history.length).toBe(length);
      expect(sessionStorage.getItem("saycanto:last-search")).toBe("/?q=water");
    });

    it("loads the search from the address and starts loading", async () => {
      openAt("/?q=water&register=spoken&type=noun&common=true");
      const { result } = renderHook(() => useSearch(50));

      expect(result.current).toMatchObject({
        query: "water",
        register: "spoken",
        wordType: "noun",
        commonOnly: true,
        loading: true,
      });
      await act(async () => {
        vi.advanceTimersByTime(50);
      });
      expect(result.current.loading).toBe(false);
    });

    it("clearing the box gives /", () => {
      openAt("/?q=water");
      const { result } = renderHook(() => useSearch());
      type(result, "");

      expect(currentAddress()).toBe("/");
    });

    it("leaves /?type=xyz alone", () => {
      openAt("/?type=xyz");
      const spy = vi.spyOn(window.history, "replaceState");
      renderHook(() => useSearch());
      act(() => {
        vi.advanceTimersByTime(1000);
      });

      expect(spy).not.toHaveBeenCalled();
    });

    it("spaces out writes while typing", () => {
      const spy = vi.spyOn(window.history, "replaceState");
      const { result } = renderHook(() => useSearch(10_000));
      for (const query of ["w", "wa", "wat", "wate", "water"]) {
        type(result, query);
        act(() => {
          vi.advanceTimersByTime(100);
        });
      }
      expect(spy).toHaveBeenCalledTimes(1);
      expect(currentAddress()).toBe("/?q=w");

      act(() => {
        vi.advanceTimersByTime(300);
      });
      expect(spy).toHaveBeenCalledTimes(2);
      expect(currentAddress()).toBe("/?q=water");
    });

    it("flushes a pending write on a link click, but not on other clicks", () => {
      document.body.insertAdjacentHTML(
        "beforeend",
        '<p id="text">text</p><a href="#word"><span id="word">word</span></a>'
      );
      // jsdom cannot navigate; the capture listener under test runs before this.
      document.querySelector("a")?.addEventListener("click", (e) => e.preventDefault());
      const { result } = renderHook(() => useSearch());
      type(result, "w");
      type(result, "water");

      act(() => document.getElementById("text")?.click());
      expect(currentAddress()).toBe("/?q=w");
      act(() => document.getElementById("word")?.click());
      expect(currentAddress()).toBe("/?q=water");
      document.body.innerHTML = "";
    });

    it("does not write when off the home page", () => {
      const { result, unmount } = renderHook(() => useSearch());
      type(result, "w");
      type(result, "water");
      openAt("/word/abc");
      act(() => {
        vi.advanceTimersByTime(1000);
      });

      expect(currentAddress()).toBe("/word/abc");
      unmount();
    });

    it("drops a pending write on unmount", () => {
      const { result, unmount } = renderHook(() => useSearch());
      type(result, "w");
      type(result, "water");
      unmount();
      act(() => {
        vi.advanceTimersByTime(1000);
      });

      expect(currentAddress()).toBe("/?q=w");
    });

    it("follows popstate between home entries only", () => {
      const { result } = renderHook(() => useSearch());
      type(result, "water");

      openAt("/?q=rice&register=formal");
      act(() => {
        window.dispatchEvent(new PopStateEvent("popstate"));
      });
      expect(result.current.query).toBe("rice");
      expect(result.current.register).toBe("formal");

      openAt("/saved");
      act(() => {
        window.dispatchEvent(new PopStateEvent("popstate"));
      });
      expect(result.current.query).toBe("rice");
    });

    it("survives replaceState throwing", () => {
      vi.spyOn(window.history, "replaceState").mockImplementation(() => {
        throw new Error("SecurityError");
      });
      const { result } = renderHook(() => useSearch());

      expect(() => type(result, "water")).not.toThrow();
      expect(result.current.query).toBe("water");
    });
  });
});
