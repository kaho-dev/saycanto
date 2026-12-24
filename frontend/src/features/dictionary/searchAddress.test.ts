import { beforeEach, describe, expect, it, vi } from "vitest";
import {
  buildSearchAddress,
  lastSearchAddress,
  parseSearchAddress,
  rememberSearchAddress,
  type SearchFilters,
} from "./searchAddress";

const none: SearchFilters = { query: "", register: "", wordType: "", commonOnly: false };
const parse = (search: string) => parseSearchAddress(new URLSearchParams(search));

describe("searchAddress", () => {
  beforeEach(() => {
    vi.restoreAllMocks();
    sessionStorage.clear();
  });

  it.each([
    ["q=water", { ...none, query: "water" }],
    ["register=spoken", { ...none, register: "spoken" }],
    ["register=formal", { ...none, register: "formal" }],
    ["type=noun", { ...none, wordType: "noun" }],
    ["common=true", { ...none, commonOnly: true }],
  ])("parses %s", (search, expected) => {
    expect(parse(search)).toEqual(expected);
  });

  it.each(["", "register=both", "register=xyz", "type=xyz", "common=1", "common=TRUE", "other=1"])(
    "ignores %j",
    (search) => {
      expect(parse(search)).toEqual(none);
    }
  );

  it.each([
    [none, "/"],
    [{ ...none, query: "   " }, "/"],
    [{ ...none, query: " water " }, "/?q=water"],
    [{ ...none, commonOnly: true }, "/?common=true"],
    [
      { query: "thank you", register: "spoken", wordType: "verb", commonOnly: true },
      "/?q=thank+you&register=spoken&type=verb&common=true",
    ],
  ] as [SearchFilters, string][])("builds %j as %s", (filters, address) => {
    expect(buildSearchAddress(filters)).toBe(address);
  });

  it("round-trips filters, including characters that need encoding", () => {
    const filters: SearchFilters = {
      query: "a&b=c?#唔該",
      register: "formal",
      wordType: "expression",
      commonOnly: true,
    };
    expect(parse(buildSearchAddress(filters).slice(2))).toEqual(filters);
  });

  it("omits q over 200 code points but does not cut it when parsing", () => {
    const fits = "𠮷".repeat(200);
    expect(parse(buildSearchAddress({ ...none, query: fits }).slice(2)).query).toBe(fits);
    expect(buildSearchAddress({ ...none, query: `${fits}a` })).toBe("/");
    expect(parse(`q=${"a".repeat(201)}`).query).toHaveLength(201);
  });

  it("returns the remembered search", () => {
    rememberSearchAddress("/?q=water&register=spoken");
    expect(lastSearchAddress()).toBe("/?q=water&register=spoken");
  });

  it.each(["https://evil.example", "//evil.example", "javascript:alert(1)", "/saved", ""])(
    "falls back to / for the stored value %j",
    (stored) => {
      sessionStorage.setItem("saycanto:last-search", stored);
      expect(lastSearchAddress()).toBe("/");
    }
  );

  it("survives storage that throws", () => {
    vi.spyOn(Storage.prototype, "getItem").mockImplementation(() => {
      throw new Error("denied");
    });
    vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
      throw new Error("full");
    });
    expect(() => rememberSearchAddress("/?q=water")).not.toThrow();
    expect(lastSearchAddress()).toBe("/");
  });
});
