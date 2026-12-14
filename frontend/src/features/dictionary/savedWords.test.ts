import { beforeEach, describe, expect, it, vi } from "vitest";
import type { DictionaryEntry } from "./types";
import { buildCsv, escapeCsvField, readSavedIds, writeSavedIds } from "./savedWords";

const KEY = "saycanto:saved-words";

function entry(overrides: Partial<DictionaryEntry> = {}): DictionaryEntry {
  return {
    id: "m4-goi1",
    english: ["thank you"],
    jyutping: "m4 goi1",
    traditional: "唔該",
    simplified: "唔该",
    ...overrides,
  };
}

describe("readSavedIds", () => {
  beforeEach(() => {
    localStorage.clear();
    vi.restoreAllMocks();
  });

  it("returns an empty list when storage is missing", () => {
    expect(readSavedIds()).toEqual([]);
  });

  it("round-trips written ids", () => {
    writeSavedIds(["a", "b"]);
    expect(readSavedIds()).toEqual(["a", "b"]);
  });

  it("deduplicates ids while keeping order", () => {
    localStorage.setItem(KEY, JSON.stringify(["b", "a", "b", "a", "c"]));
    expect(readSavedIds()).toEqual(["b", "a", "c"]);
  });

  it("returns an empty list for corrupt JSON", () => {
    localStorage.setItem(KEY, "{not json");
    expect(readSavedIds()).toEqual([]);
  });

  it("returns an empty list when stored data is not an array", () => {
    localStorage.setItem(KEY, JSON.stringify({ id: "a" }));
    expect(readSavedIds()).toEqual([]);
  });

  it("filters out non-string values and blank strings", () => {
    localStorage.setItem(
      KEY,
      JSON.stringify(["a", 42, true, null, "  ", "b"])
    );
    expect(readSavedIds()).toEqual(["a", "b"]);
  });

  it("returns an empty list when getItem throws", () => {
    vi.spyOn(Storage.prototype, "getItem").mockImplementation(() => {
      throw new Error("denied");
    });
    expect(readSavedIds()).toEqual([]);
  });
});

describe("writeSavedIds", () => {
  beforeEach(() => {
    localStorage.clear();
    vi.restoreAllMocks();
  });

  it("does not throw when setItem throws", () => {
    vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
      throw new Error("quota");
    });
    expect(() => writeSavedIds(["a"])).not.toThrow();
  });
});

describe("escapeCsvField", () => {
  it("leaves plain values unchanged", () => {
    expect(escapeCsvField("hello")).toBe("hello");
  });

  it("quotes values containing commas, quotes or newlines", () => {
    expect(escapeCsvField("a,b")).toBe('"a,b"');
    expect(escapeCsvField('a"b')).toBe('"a""b"');
    expect(escapeCsvField("a\nb")).toBe('"a\nb"');
    expect(escapeCsvField("a\rb")).toBe('"a\rb"');
  });
});

describe("buildCsv", () => {
  it("emits the header and one row per entry with CRLF endings", () => {
    const csv = buildCsv([
      entry({ register: "spoken" }),
      entry({
        id: "do1-ze6",
        english: ["thank you", "thanks"],
        jyutping: "do1 ze6",
        traditional: "多謝",
        simplified: "多谢",
      }),
    ]);

    expect(csv).toBe(
      [
        "english,jyutping,traditional,simplified,register",
        "thank you,m4 goi1,唔該,唔该,spoken",
        "thank you; thanks,do1 ze6,多謝,多谢,",
      ].join("\r\n")
    );
  });

  it("escapes commas, double quotes and newlines in fields", () => {
    const csv = buildCsv([
      entry({
        english: ['with "quote" and, comma', "line\nbreak"],
        jyutping: "m4 goi1",
        traditional: "唔該",
        simplified: "唔该",
        register: "both",
      }),
    ]);

    const firstRow = csv.split("\r\n")[1];
    expect(firstRow).toBe(
      '"with ""quote"" and, comma; line\nbreak",m4 goi1,唔該,唔该,both'
    );
  });

  it("exports an empty register as an empty cell", () => {
    const csv = buildCsv([entry()]);
    const row = csv.split("\r\n")[1].split(",");
    expect(row[4]).toBe("");
  });
});
