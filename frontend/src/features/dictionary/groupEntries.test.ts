import { describe, expect, it } from "vitest";
import { charactersKey, groupByCharacters } from "./groupEntries";
import type { DictionaryEntry } from "./types";

function entry(overrides: Partial<DictionaryEntry>): DictionaryEntry {
  return {
    id: "1",
    english: ["eat"],
    jyutping: "hek3",
    traditional: "吃",
    simplified: "吃",
    ...overrides,
  };
}

describe("groupEntries", () => {
  it("uses traditional characters as the key", () => {
    expect(charactersKey(entry({ traditional: "吃" }))).toBe("吃");
  });

  it("falls back to simplified characters when traditional is empty", () => {
    expect(
      charactersKey(entry({ traditional: "", simplified: "吃" }))
    ).toBe("吃");
  });

  it("groups entries that share characters and keeps their order", () => {
    const jaak3 = entry({ id: "a", jyutping: "jaak3" });
    const hek3 = entry({ id: "b", jyutping: "hek3" });
    const other = entry({ id: "c", traditional: "食", simplified: "食" });

    const groups = groupByCharacters([jaak3, hek3, other]);

    expect(groups).toHaveLength(2);
    expect(groups[0]).toEqual([jaak3, hek3]);
    expect(groups[1]).toEqual([other]);
  });
});
