import { describe, expect, it } from "vitest";
import { parseJyutping, TONE_CLASSES } from "./jyutpingTones";

describe("parseJyutping", () => {
  it("colours each syllable of multi-syllable Jyutping with its tone", () => {
    expect(parseJyutping("m4 goi1, maai4 daan1.")).toEqual([
      { kind: "tone", tone: 4, text: "m4" },
      { kind: "plain", text: " " },
      { kind: "tone", tone: 1, text: "goi1" },
      { kind: "plain", text: ", " },
      { kind: "tone", tone: 4, text: "maai4" },
      { kind: "plain", text: " " },
      { kind: "tone", tone: 1, text: "daan1" },
      { kind: "plain", text: "." },
    ]);
  });

  it("recognises each tone digit 1-6", () => {
    for (const tone of [1, 2, 3, 4, 5, 6] as const) {
      expect(parseJyutping(`sik${tone}`)).toEqual([
        { kind: "tone", tone, text: `sik${tone}` },
      ]);
    }
  });

  it("leaves tone-less syllables plain", () => {
    const segments = parseJyutping("m goi");
    expect(segments.every((s) => s.kind === "plain")).toBe(true);
    expect(segments.map((s) => s.text).join("")).toBe("m goi");
  });

  it("keeps punctuation and whitespace plain", () => {
    expect(parseJyutping("goi1, goi1!")).toEqual([
      { kind: "tone", tone: 1, text: "goi1" },
      { kind: "plain", text: ", " },
      { kind: "tone", tone: 1, text: "goi1" },
      { kind: "plain", text: "!" },
    ]);
  });

  it("leaves neutral and unknown tone digits plain", () => {
    const segments = parseJyutping("goi7 goi0");
    expect(segments.every((s) => s.kind === "plain")).toBe(true);
    expect(segments.map((s) => s.text).join("")).toBe("goi7 goi0");
  });

  it("returns an empty list for an empty string", () => {
    expect(parseJyutping("")).toEqual([]);
  });
});

describe("TONE_CLASSES", () => {
  it("maps every tone to a distinct Tailwind colour class", () => {
    const values = Object.values(TONE_CLASSES);
    expect(values).toHaveLength(6);
    expect(new Set(values).size).toBe(6);
    for (const value of values) {
      expect(value).toMatch(/^text-\w+-\d+$/);
    }
  });
});
