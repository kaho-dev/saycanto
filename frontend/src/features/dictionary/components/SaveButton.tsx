"use client";

import { useSavedWords } from "../hooks/useSavedWords";

interface SaveButtonProps {
  /** Entry ID to save or remove. */
  id: string;
  /** What is being saved, for the accessible name, e.g. a Jyutping reading. */
  label: string;
}

export function SaveButton({ id, label }: SaveButtonProps) {
  const { isSaved, toggle } = useSavedWords();
  const saved = isSaved(id);

  return (
    <button
      type="button"
      onClick={() => toggle(id)}
      aria-pressed={saved}
      aria-label={saved ? `Remove ${label} from saved` : `Save ${label}`}
      className={`inline-flex min-h-[44px] items-center gap-1 rounded-lg border px-2.5 py-2 text-xs font-medium transition focus:outline-none focus-visible:ring-2 focus-visible:ring-indigo-300 ${
        saved
          ? "border-indigo-300 bg-indigo-50 text-indigo-700 hover:bg-indigo-100"
          : "border-slate-200 bg-slate-50 text-slate-600 hover:border-indigo-300 hover:bg-indigo-50 hover:text-indigo-700"
      }`}
    >
      <span aria-hidden="true">{saved ? "★" : "☆"}</span>
      <span>{saved ? "Saved" : "Save"}</span>
    </button>
  );
}
