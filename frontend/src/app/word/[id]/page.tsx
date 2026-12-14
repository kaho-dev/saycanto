import Link from "next/link";
import { getWordById, searchDictionary } from "@/features/dictionary/api/dictionaryApi";
import { EntryCard } from "@/features/dictionary/components/EntryCard";
import { ToneLegend } from "@/features/dictionary/components/ToneLegend";
import { charactersKey } from "@/features/dictionary/groupEntries";
import type { DictionaryEntry } from "@/features/dictionary/types";

export default async function WordDetailPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  let entry: DictionaryEntry | null = null;
  try {
    entry = await getWordById(id);
  } catch {
    entry = null;
  }

  let entries: DictionaryEntry[] = entry ? [entry] : [];
  if (entry) {
    const key = charactersKey(entry);
    try {
      const result = await searchDictionary({ query: key });
      const seen = new Map<string, DictionaryEntry>();
      seen.set(entry.id, entry);
      for (const candidate of result.entries) {
        if (charactersKey(candidate) === key && !seen.has(candidate.id)) {
          seen.set(candidate.id, candidate);
        }
      }
      entries = Array.from(seen.values());
    } catch {
      entries = [entry];
    }
  }

  return (
    <main className="mx-auto max-w-3xl px-4 py-12">
      <Link
        href="/"
        className="mb-6 inline-block text-sm font-medium text-indigo-600 hover:underline"
      >
        ← Back to search
      </Link>
      <div className="mb-6">
        <ToneLegend />
      </div>
      {entries.length > 0 ? (
        <EntryCard entries={entries} />
      ) : (
        <p className="rounded-xl border border-slate-200 bg-white p-6 text-slate-600">
          Word not found.
        </p>
      )}
    </main>
  );
}
