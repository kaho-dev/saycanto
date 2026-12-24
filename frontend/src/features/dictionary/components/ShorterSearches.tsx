"use client";

import { SuggestionChips } from "@/features/dictionary/components/SuggestionChips";
import { shorterSearches } from "@/features/dictionary/shorterSearches";

interface ShorterSearchesProps {
  query: string;
  onSelect: (term: string) => void;
}

/** Parts of a query that found nothing, as chips. */
export function ShorterSearches({ query, onSelect }: ShorterSearchesProps) {
  const terms = shorterSearches(query);
  if (terms.length === 0) {
    return null;
  }
  return (
    <SuggestionChips
      suggestions={terms}
      label="Try a shorter search:"
      groupLabel="Shorter searches"
      onSelect={onSelect}
    />
  );
}
