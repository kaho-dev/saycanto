"use client";

export const DEFAULT_SUGGESTIONS = [
  "thank you",
  "where",
  "water",
  "good morning",
] as const;

interface SuggestionChipsProps {
  suggestions?: readonly string[];
  activeQuery?: string;
  onSelect: (term: string) => void;
  label?: string;
  groupLabel?: string;
}

export function SuggestionChips({
  suggestions = DEFAULT_SUGGESTIONS,
  activeQuery = "",
  onSelect,
  label = "Try:",
  groupLabel = "Quick search suggestions",
}: SuggestionChipsProps) {
  const normalizedActive = activeQuery.trim().toLowerCase();

  return (
    <div
      role="group"
      className="mt-3 flex flex-wrap items-center gap-2"
      aria-label={groupLabel}
    >
      <span className="text-xs font-medium text-slate-500">{label}</span>
      {suggestions.map((term) => {
        const isActive = normalizedActive === term.toLowerCase();
        return (
          <button
            key={term}
            type="button"
            onClick={() => onSelect(term)}
            aria-pressed={isActive}
            className={`min-h-[44px] max-w-full break-words rounded-full border px-3 py-1 text-xs font-medium transition focus:outline-none focus-visible:ring-2 focus-visible:ring-indigo-300 ${
              isActive
                ? "border-indigo-500 bg-indigo-50 text-indigo-700"
                : "border-slate-200 bg-white text-slate-700 hover:border-indigo-300 hover:bg-indigo-50/60 hover:text-indigo-700"
            }`}
          >
            {term}
          </button>
        );
      })}
    </div>
  );
}
