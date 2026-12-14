import type { FrequencyBand } from "../types";

const STYLES: Record<FrequencyBand, string> = {
  common: "bg-indigo-100 text-indigo-800 border-indigo-200",
  uncommon: "bg-slate-100 text-slate-700 border-slate-200",
  rare: "bg-slate-100 text-slate-500 border-slate-200",
  unknown: "bg-slate-50 text-slate-400 border-slate-200",
};

const LABELS: Record<FrequencyBand, string> = {
  common: "Common",
  uncommon: "Uncommon",
  rare: "Rare",
  unknown: "Unknown",
};

export function FrequencyBadge({ band }: { band?: FrequencyBand }) {
  if (!band) {
    return null;
  }
  return (
    <span
      className={`inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-medium ${STYLES[band]}`}
    >
      {LABELS[band]}
    </span>
  );
}
