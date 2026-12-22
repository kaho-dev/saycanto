"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { getWordById } from "@/features/dictionary/api/dictionaryApi";
import { EntryCard } from "@/features/dictionary/components/EntryCard";
import { useSavedWords } from "@/features/dictionary/hooks/useSavedWords";
import { buildCsv } from "@/features/dictionary/savedWords";
import type { DictionaryEntry } from "@/features/dictionary/types";

export default function SavedPage() {
  const { savedIds, clear } = useSavedWords();
  const [entries, setEntries] = useState<DictionaryEntry[]>([]);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    if (savedIds.length === 0) {
      setEntries([]);
      setLoading(false);
      return;
    }

    let cancelled = false;
    setLoading(true);

    Promise.allSettled(savedIds.map((id) => getWordById(id))).then((results) => {
      if (cancelled) {
        return;
      }
      const loaded = results
        .filter(
          (result): result is PromiseFulfilledResult<DictionaryEntry> =>
            result.status === "fulfilled"
        )
        .map((result) => result.value);
      setEntries(loaded);
      setLoading(false);
    });

    return () => {
      cancelled = true;
    };
  }, [savedIds]);

  function exportCsv() {
    const csv = buildCsv(entries);
    const blob = new Blob([csv], { type: "text/csv;charset=utf-8;" });
    const url = URL.createObjectURL(blob);
    const anchor = document.createElement("a");
    anchor.href = url;
    anchor.download = "saycanto-saved-words.csv";
    document.body.appendChild(anchor);
    anchor.click();
    document.body.removeChild(anchor);
    URL.revokeObjectURL(url);
  }

  return (
    <main className="mx-auto max-w-3xl px-4 py-12">
      <Link
        href="/"
        className="mb-6 inline-block text-sm font-medium text-indigo-600 hover:underline"
      >
        ← Back to search
      </Link>
      <header className="mb-6 flex flex-wrap items-center justify-between gap-2">
        <h1 className="text-2xl font-bold tracking-tight text-slate-900 sm:text-3xl">
          Saved words
        </h1>
        {entries.length > 0 && (
          <div className="flex items-center gap-2">
            <button
              type="button"
              onClick={exportCsv}
              className="rounded-lg border border-slate-200 bg-slate-50 px-3 py-2 text-xs font-medium text-slate-600 hover:border-indigo-300 hover:bg-indigo-50 hover:text-indigo-700"
            >
              Export CSV
            </button>
            <button
              type="button"
              onClick={clear}
              className="rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-xs font-medium text-red-700 hover:bg-red-100"
            >
              Clear all
            </button>
          </div>
        )}
      </header>

      {savedIds.length === 0 ? (
        <p className="rounded-xl border border-slate-200 bg-white p-6 text-slate-600">
          No saved words yet. Tap “Save” on any entry to keep it here.
        </p>
      ) : loading ? (
        <p className="text-center text-sm text-slate-500">Loading saved words...</p>
      ) : (
        <section className="space-y-4">
          {entries.map((entry) => (
            <EntryCard key={entry.id} entries={[entry]} />
          ))}
        </section>
      )}
    </main>
  );
}
