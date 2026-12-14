import type { DictionaryEntry } from "./types";

/** Canonical characters used to group readings of the same word together. */
export function charactersKey(entry: DictionaryEntry): string {
  return entry.traditional || entry.simplified;
}

/**
 * Groups entries that share the same characters, keeping their original order.
 * Each returned group holds one or more readings of the same word.
 */
export function groupByCharacters(
  entries: DictionaryEntry[]
): DictionaryEntry[][] {
  const groups = new Map<string, DictionaryEntry[]>();
  const order: string[] = [];
  for (const entry of entries) {
    const key = charactersKey(entry);
    const group = groups.get(key);
    if (group) {
      group.push(entry);
    } else {
      groups.set(key, [entry]);
      order.push(key);
    }
  }
  const result: DictionaryEntry[][] = [];
  for (const key of order) {
    const group = groups.get(key);
    if (group) {
      result.push(group);
    }
  }
  return result;
}
