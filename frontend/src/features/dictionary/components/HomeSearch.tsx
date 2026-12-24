"use client";

import { useRef } from "react";
import { EntryCard } from "@/features/dictionary/components/EntryCard";
import { SearchBar } from "@/features/dictionary/components/SearchBar";
import { ShorterSearches } from "@/features/dictionary/components/ShorterSearches";
import { SuggestionChips } from "@/features/dictionary/components/SuggestionChips";
import { ToneLegend } from "@/features/dictionary/components/ToneLegend";
import { CommonOnlyToggle } from "@/features/dictionary/components/CommonOnlyToggle";
import { WordTypeChips } from "@/features/dictionary/components/WordTypeChips";
import { groupByCharacters } from "@/features/dictionary/groupEntries";
import { useSearch } from "@/features/dictionary/hooks/useSearch";
import { useStarterWords } from "@/features/dictionary/hooks/useStarterWords";

/** The home page below the header. Reads the address, so it needs a Suspense boundary. */
export function HomeSearch() {
  const {
    query,
    setQuery,
    register,
    setRegister,
    wordType,
    setWordType,
    commonOnly,
    setCommonOnly,
    entries,
    total,
    typeCounts,
    untyped,
    baseForm,
    settled,
    loading,
    error,
  } = useSearch();
  const isSearching = query.trim() !== "";
  const starter = useStarterWords(register, !isSearching);
  const displayedEntries = isSearching ? entries : starter.entries;
  const groups = groupByCharacters(displayedEntries);
  const nothingFound = isSearching && settled && entries.length === 0;
  const resultsRef = useRef<HTMLElement>(null);

  const searchShorter = (term: string) => {
    setQuery(term);
    // The tapped chip disappears, so move focus to where the results will be.
    resultsRef.current?.focus({ preventScroll: true });
  };

  return (
    <>
      <SearchBar
        query={query}
        onQueryChange={setQuery}
        register={register}
        onRegisterChange={setRegister}
      />

      <SuggestionChips activeQuery={query} onSelect={setQuery} />

      <div className="mt-4">
        <ToneLegend />
      </div>

      {isSearching && (
        <div className="flex flex-wrap items-end justify-between gap-2">
          <WordTypeChips
            counts={typeCounts}
            untyped={untyped}
            active={wordType}
            onChange={setWordType}
          />
          <CommonOnlyToggle active={commonOnly} onChange={setCommonOnly} />
        </div>
      )}

      <section
        ref={resultsRef}
        tabIndex={-1}
        aria-label="Results"
        className="mt-6 space-y-4 focus:outline-none"
      >
        {isSearching && loading && (
          <p className="text-center text-sm text-slate-500">Searching...</p>
        )}
        {isSearching && error && (
          <p className="rounded-xl bg-red-50 p-4 text-sm text-red-700">
            {error}
          </p>
        )}
        {nothingFound && (
          <p className="text-center text-sm text-slate-500">
            No entries found for &ldquo;{query}&rdquo;
            {wordType ? " with this word type" : ""}.
          </p>
        )}
        {nothingFound && <ShorterSearches query={query} onSelect={searchShorter} />}
        {isSearching && settled && baseForm && entries.length > 0 && (
          <p className="text-xs text-slate-500">
            Including results for &ldquo;{baseForm}&rdquo;
          </p>
        )}
        {isSearching && !error && entries.length > 0 && total > entries.length && (
          <p className="text-xs text-slate-500">
            Showing the top {entries.length} of {total} matches.
          </p>
        )}
        {!isSearching && starter.loading && starter.entries.length === 0 && (
          <p className="text-center text-sm text-slate-500">
            Loading starter words...
          </p>
        )}
        {!isSearching && starter.entries.length > 0 && (
          <div className="flex items-center justify-between">
            <h2 className="text-xs font-semibold uppercase tracking-wider text-slate-500">
              Starter words
            </h2>
          </div>
        )}
        {groups.map((group) => (
          <EntryCard key={group[0].id} entries={group} />
        ))}
      </section>
    </>
  );
}

/** The search controls, shown until the address can be read. */
export function HomeSearchFallback() {
  return (
    <>
      <SearchBar
        query=""
        onQueryChange={() => {}}
        register=""
        onRegisterChange={() => {}}
      />

      <SuggestionChips onSelect={() => {}} />

      <div className="mt-4">
        <ToneLegend />
      </div>
    </>
  );
}
