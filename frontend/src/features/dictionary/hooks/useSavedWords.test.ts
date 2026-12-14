import { act, renderHook } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";

async function freshHook() {
  vi.resetModules();
  const { useSavedWords } = await import("./useSavedWords");
  return useSavedWords;
}

describe("useSavedWords", () => {
  beforeEach(() => {
    localStorage.clear();
    vi.restoreAllMocks();
  });

  it("starts empty and toggles an id into the saved list", async () => {
    const useSavedWords = await freshHook();
    const { result } = renderHook(() => useSavedWords());

    expect(result.current.savedIds).toEqual([]);
    expect(result.current.isSaved("m4-goi1")).toBe(false);

    act(() => result.current.toggle("m4-goi1"));

    expect(result.current.savedIds).toEqual(["m4-goi1"]);
    expect(result.current.isSaved("m4-goi1")).toBe(true);
  });

  it("toggling a saved id removes it", async () => {
    localStorage.setItem("saycanto:saved-words", JSON.stringify(["a", "b"]));
    const useSavedWords = await freshHook();
    const { result } = renderHook(() => useSavedWords());

    expect(result.current.savedIds).toEqual(["a", "b"]);

    act(() => result.current.toggle("a"));
    expect(result.current.savedIds).toEqual(["b"]);
  });

  it("remove drops one id and clear empties the list", async () => {
    localStorage.setItem(
      "saycanto:saved-words",
      JSON.stringify(["a", "b", "c"])
    );
    const useSavedWords = await freshHook();
    const { result } = renderHook(() => useSavedWords());

    act(() => result.current.remove("b"));
    expect(result.current.savedIds).toEqual(["a", "c"]);

    act(() => result.current.clear());
    expect(result.current.savedIds).toEqual([]);
  });

  it("initializes from existing storage", async () => {
    localStorage.setItem("saycanto:saved-words", JSON.stringify(["a", "b"]));
    const useSavedWords = await freshHook();
    const { result } = renderHook(() => useSavedWords());

    expect(result.current.savedIds).toEqual(["a", "b"]);
  });

  it("keeps two hook instances in sync within the tab", async () => {
    const useSavedWords = await freshHook();
    const first = renderHook(() => useSavedWords());
    const second = renderHook(() => useSavedWords());

    act(() => first.result.current.toggle("m4-goi1"));

    expect(second.result.current.savedIds).toEqual(["m4-goi1"]);
    expect(second.result.current.isSaved("m4-goi1")).toBe(true);
  });

  it("makes no network calls", async () => {
    const fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);
    const useSavedWords = await freshHook();
    const { result } = renderHook(() => useSavedWords());

    act(() => result.current.toggle("m4-goi1"));

    expect(fetchMock).not.toHaveBeenCalled();
    vi.unstubAllGlobals();
  });
});
