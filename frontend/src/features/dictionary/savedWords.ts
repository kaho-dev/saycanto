import type { DictionaryEntry } from "./types";

const SAVED_WORDS_KEY = "saycanto:saved-words";

function storage(): Storage | null {
  if (typeof window === "undefined") {
    return null;
  }
  try {
    return window.localStorage;
  } catch {
    return null;
  }
}

/**
 * Reads the saved entry IDs from LocalStorage. Missing, corrupt, non-array or
 * unavailable storage all degrade to an empty list. Only non-empty strings are
 * kept, deduplicated while preserving order.
 */
export function readSavedIds(): string[] {
  const store = storage();
  if (!store) {
    return [];
  }
  try {
    const raw = store.getItem(SAVED_WORDS_KEY);
    if (!raw) {
      return [];
    }
    const parsed: unknown = JSON.parse(raw);
    if (!Array.isArray(parsed)) {
      return [];
    }
    const seen = new Set<string>();
    const ids: string[] = [];
    for (const value of parsed) {
      if (typeof value !== "string" || value.trim() === "") {
        continue;
      }
      if (seen.has(value)) {
        continue;
      }
      seen.add(value);
      ids.push(value);
    }
    return ids;
  } catch {
    return [];
  }
}

/** Persists the saved entry IDs. Never throws, even when storage is unavailable. */
export function writeSavedIds(ids: string[]): void {
  const store = storage();
  if (!store) {
    return;
  }
  try {
    store.setItem(SAVED_WORDS_KEY, JSON.stringify(ids));
  } catch {
    // Storage may be full or unavailable (e.g. private browsing).
  }
}

/**
 * Escapes a single CSV field per RFC 4180: wraps in double quotes when the
 * value contains a comma, quote, CR or LF, and doubles any inner quotes.
 */
export function escapeCsvField(value: string): string {
  if (/[",\r\n]/.test(value)) {
    return `"${value.replace(/"/g, '""')}"`;
  }
  return value;
}

/**
 * Builds a CSV document from entries with columns English, Jyutping,
 * Traditional, Simplified and register, joined with CRLF line endings.
 */
export function buildCsv(entries: DictionaryEntry[]): string {
  const header = ["english", "jyutping", "traditional", "simplified", "register"];
  const rows = entries.map((entry) => [
    escapeCsvField(entry.english.join("; ")),
    escapeCsvField(entry.jyutping),
    escapeCsvField(entry.traditional),
    escapeCsvField(entry.simplified),
    escapeCsvField(entry.register ?? ""),
  ]);
  return [header, ...rows].map((row) => row.join(",")).join("\r\n");
}
