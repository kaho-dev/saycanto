import { TONE_CLASSES, type Tone } from "../jyutpingTones";

const TONE_NAMES: Record<Tone, string> = {
  1: "High level",
  2: "High rising",
  3: "Mid level",
  4: "Low falling",
  5: "Low rising",
  6: "Low level",
};

const TONES: Tone[] = [1, 2, 3, 4, 5, 6];

/** Compact legend mapping each tone digit to its colour and contour name. */
export function ToneLegend() {
  return (
    <div role="group" aria-label="Jyutping tone colours">
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1.5">
        {TONES.map((tone) => (
          <span key={tone} className="inline-flex items-center gap-1.5">
            <span className={`text-xs font-bold ${TONE_CLASSES[tone]}`}>
              {tone}
            </span>
            <span className="text-xs text-slate-600">{TONE_NAMES[tone]}</span>
          </span>
        ))}
      </div>
    </div>
  );
}
