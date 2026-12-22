import { fireEvent, render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { ComponentType } from "react";
import type { DictionaryEntry } from "../types";
import { TONE_CLASSES } from "../jyutpingTones";
import { EntryCard } from "./EntryCard";

describe("EntryCard", () => {
  it("renders every distinct example once, skipping exact duplicates", () => {
    const entry: DictionaryEntry = {
      id: "m4-goi1",
      english: ["thank you", "please"],
      jyutping: "m4 goi1",
      traditional: "唔該",
      simplified: "唔该",
      examples: [
        {
          jyutping: "m4 goi1, maai4 daan1.",
          cantonese: "唔該，埋單。",
          english: "Excuse me, check please.",
        },
        {
          jyutping: "m4 goi1 bei2 bui1 seoi2 ngo5.",
          cantonese: "唔該畀杯水我。",
          english: "Please give me a glass of water.",
        },
        {
          jyutping: "m4 goi1, maai4 daan1.",
          cantonese: "唔該，埋單。",
          english: "Excuse me, check please.",
        },
      ],
    };

    render(<EntryCard entries={[entry]} />);

    expect(screen.getAllByText("Excuse me, check please.")).toHaveLength(1);
    expect(
      screen.getByText("Please give me a glass of water.")
    ).toBeInTheDocument();
    expect(screen.getAllByText("唔該，埋單。")).toHaveLength(1);
    expect(screen.getByText("m4 goi1, maai4 daan1.")).toBeInTheDocument();
  });

  it("groups same-character readings under one card with each reading labelled", () => {
    const entries: DictionaryEntry[] = [
      {
        id: "hek3-jaak3",
        english: ["eat"],
        jyutping: "jaak3",
        traditional: "吃",
        simplified: "吃",
        register: "spoken",
      },
      {
        id: "hek3-hek3",
        english: ["eat", "consume"],
        jyutping: "hek3",
        traditional: "吃",
        simplified: "吃",
        register: "formal",
      },
    ];

    render(<EntryCard entries={entries} />);

    expect(screen.getByText("吃")).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "吃" })).toHaveAttribute(
      "lang",
      "zh-Hant"
    );
    expect(screen.getByRole("link", { name: "jaak3" })).toHaveAttribute(
      "href",
      "/word/hek3-jaak3"
    );
    expect(screen.getByRole("link", { name: "hek3" })).toHaveAttribute(
      "href",
      "/word/hek3-hek3"
    );
    expect(screen.getByText("Spoken")).toBeInTheDocument();
    expect(screen.getByText("Formal")).toBeInTheDocument();
  });

  it("tags Chinese characters and example Cantonese with zh-Hant, but not Jyutping or English", () => {
    const entry: DictionaryEntry = {
      id: "m4-goi1",
      english: ["thank you"],
      jyutping: "m4 goi1",
      traditional: "唔該",
      simplified: "唔该",
      examples: [
        {
          jyutping: "m4 goi1, maai4 daan1.",
          cantonese: "唔該，埋單。",
          english: "Excuse me, check please.",
        },
      ],
    };

    render(<EntryCard entries={[entry]} />);

    expect(screen.getByText("唔該 · 唔该")).toHaveAttribute("lang", "zh-Hant");
    expect(screen.getByText("唔該，埋單。")).toHaveAttribute("lang", "zh-Hant");
    expect(screen.getByRole("link", { name: "m4 goi1" })).not.toHaveAttribute(
      "lang"
    );
    expect(
      screen.getByText("Excuse me, check please.")
    ).not.toHaveAttribute("lang");
  });

  it("tags Chinese characters in classifier and notes with zh-Hant, leaving Jyutping/English untagged", () => {
    const entry: DictionaryEntry = {
      id: "seoi2",
      english: ["water"],
      jyutping: "seoi2",
      traditional: "水",
      simplified: "水",
      classifier: "bui1 (杯) / zi1 (支)",
      notes: "For gifts or deep gratitude, use do1 ze6 (多謝).",
    };

    render(<EntryCard entries={[entry]} />);

    expect(
      screen.getByText("杯", { selector: '[lang="zh-Hant"]' })
    ).toBeInTheDocument();
    expect(
      screen.getByText("支", { selector: '[lang="zh-Hant"]' })
    ).toBeInTheDocument();
    expect(
      screen.getByText("多謝", { selector: '[lang="zh-Hant"]' })
    ).toBeInTheDocument();

    const tagged = Array.from(
      document.querySelectorAll('[lang="zh-Hant"]')
    ).map((el) => el.textContent ?? "");
    expect(tagged).not.toContain("bui1");
    expect(tagged).not.toContain("For gifts or deep gratitude");
  });

  it("colours headword and example Jyutping by tone while keeping the link name plain", () => {
    const entry: DictionaryEntry = {
      id: "m4-goi1",
      english: ["thank you"],
      jyutping: "m4 goi1",
      traditional: "唔該",
      simplified: "唔该",
      examples: [
        {
          jyutping: "m4 goi1, maai4 daan1.",
          cantonese: "唔該，埋單。",
          english: "Excuse me, check please.",
        },
      ],
    };

    const { container } = render(<EntryCard entries={[entry]} />);

    expect(screen.getByRole("link", { name: "m4 goi1" })).toHaveAttribute(
      "href",
      "/word/m4-goi1"
    );

    const toneClasses = Array.from(
      container.querySelectorAll('[aria-hidden="true"] span')
    ).map((el) => (el as HTMLElement).className);
    expect(toneClasses).toContain(TONE_CLASSES[4]);
    expect(toneClasses).toContain(TONE_CLASSES[1]);

    expect(screen.getByText("m4 goi1, maai4 daan1.")).toHaveClass("sr-only");
  });

  it("renders an ungrouped single entry as before", () => {
    const entry: DictionaryEntry = {
      id: "m4-goi1",
      english: ["thank you"],
      jyutping: "m4 goi1",
      traditional: "唔該",
      simplified: "唔该",
      partOfSpeech: "expression",
      register: "spoken",
      examples: [
        {
          jyutping: "m4 goi1, maai4 daan1.",
          cantonese: "唔該，埋單。",
          english: "Excuse me, check please.",
        },
      ],
    };

    render(<EntryCard entries={[entry]} />);

    expect(screen.getByRole("link", { name: "m4 goi1" })).toHaveAttribute(
      "href",
      "/word/m4-goi1"
    );
    expect(screen.getByText(/唔該 · 唔该/)).toBeInTheDocument();
    expect(screen.getByText("thank you")).toBeInTheDocument();
    expect(screen.getByText("Excuse me, check please.")).toBeInTheDocument();
  });

  it("shows the frequency badge when a band is set and nothing when it is absent", () => {
    const { rerender } = render(
      <EntryCard
        entries={[
          {
            id: "m4-goi1",
            english: ["thank you"],
            jyutping: "m4 goi1",
            traditional: "唔該",
            simplified: "唔该",
            frequencyBand: "common",
          },
        ]}
      />
    );
    expect(screen.getByText("Common")).toBeInTheDocument();

    rerender(
      <EntryCard
        entries={[
          {
            id: "m4-goi1",
            english: ["thank you"],
            jyutping: "m4 goi1",
            traditional: "唔該",
            simplified: "唔该",
          },
        ]}
      />
    );
    expect(screen.queryByText("Common")).not.toBeInTheDocument();
    expect(screen.queryByText("Rare")).not.toBeInTheDocument();
  });

  it("shows the frequency badge on each reading in a grouped card", () => {
    render(
      <EntryCard
        entries={[
          {
            id: "hek3-jaak3",
            english: ["eat"],
            jyutping: "jaak3",
            traditional: "吃",
            simplified: "吃",
            frequencyBand: "common",
          },
          {
            id: "hek3-hek3",
            english: ["eat"],
            jyutping: "hek3",
            traditional: "吃",
            simplified: "吃",
            frequencyBand: "rare",
          },
        ]}
      />
    );
    expect(screen.getByText("Common")).toBeInTheDocument();
    expect(screen.getByText("Rare")).toBeInTheDocument();
  });
});

describe("EntryCard save button", () => {
  let EntryCardFresh: ComponentType<{ entries: DictionaryEntry[] }>;

  beforeEach(async () => {
    vi.resetModules();
    localStorage.clear();
    vi.restoreAllMocks();
    const mod = await import("./EntryCard");
    EntryCardFresh = mod.EntryCard;
  });

  it("renders a SaveButton on a single entry card", () => {
    const entry: DictionaryEntry = {
      id: "m4-goi1",
      english: ["thank you"],
      jyutping: "m4 goi1",
      traditional: "唔該",
      simplified: "唔该",
    };

    render(<EntryCardFresh entries={[entry]} />);

    expect(
      screen.getByRole("button", { name: "Save m4 goi1" })
    ).toBeInTheDocument();
  });

  it("renders one SaveButton per reading in a grouped card", () => {
    const entries: DictionaryEntry[] = [
      {
        id: "hek3-jaak3",
        english: ["eat"],
        jyutping: "jaak3",
        traditional: "吃",
        simplified: "吃",
      },
      {
        id: "hek3-hek3",
        english: ["eat"],
        jyutping: "hek3",
        traditional: "吃",
        simplified: "吃",
      },
    ];

    render(<EntryCardFresh entries={entries} />);

    expect(
      screen.getByRole("button", { name: "Save jaak3" })
    ).toBeInTheDocument();
    expect(
      screen.getByRole("button", { name: "Save hek3" })
    ).toBeInTheDocument();
  });

  it("toggling one reading leaves the other untouched", () => {
    const entries: DictionaryEntry[] = [
      {
        id: "hek3-jaak3",
        english: ["eat"],
        jyutping: "jaak3",
        traditional: "吃",
        simplified: "吃",
      },
      {
        id: "hek3-hek3",
        english: ["eat"],
        jyutping: "hek3",
        traditional: "吃",
        simplified: "吃",
      },
    ];

    render(<EntryCardFresh entries={entries} />);

    fireEvent.click(screen.getByRole("button", { name: "Save jaak3" }));

    expect(
      screen.getByRole("button", { name: "Remove jaak3 from saved" })
    ).toHaveAttribute("aria-pressed", "true");
    expect(
      screen.getByRole("button", { name: "Save hek3" })
    ).toHaveAttribute("aria-pressed", "false");
    expect(
      JSON.parse(localStorage.getItem("saycanto:saved-words") ?? "[]")
    ).toEqual(["hek3-jaak3"]);
  });
});
