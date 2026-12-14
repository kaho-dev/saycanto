"use client";

interface CommonOnlyToggleProps {
  active: boolean;
  onChange: (value: boolean) => void;
}

export function CommonOnlyToggle({ active, onChange }: CommonOnlyToggleProps) {
  return (
    <label className="mt-3 inline-flex min-h-[44px] cursor-pointer items-center gap-2 rounded-full border border-slate-200 bg-white px-3 py-1 text-xs font-medium text-slate-700 transition hover:border-indigo-300 hover:bg-indigo-50/60 hover:text-indigo-700">
      <input
        type="checkbox"
        checked={active}
        onChange={(event) => onChange(event.target.checked)}
        className="h-4 w-4 rounded border-slate-300 text-indigo-600 focus:outline-none focus-visible:ring-2 focus-visible:ring-indigo-300"
        aria-label="Common only"
      />
      Common only
    </label>
  );
}
