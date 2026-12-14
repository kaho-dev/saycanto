export type Tone = 1 | 2 | 3 | 4 | 5 | 6;

export type ToneSegment =
  | { kind: "tone"; tone: Tone; text: string }
  | { kind: "plain"; text: string };

/**
 * Tailwind text colour per tone. Chosen for distinct hues with >= 4.5:1
 * contrast on white so small tone digits stay readable on phones.
 */
export const TONE_CLASSES: Record<Tone, string> = {
  1: "text-rose-700",
  2: "text-orange-700",
  3: "text-amber-700",
  4: "text-emerald-700",
  5: "text-sky-700",
  6: "text-violet-700",
};

/**
 * One pass over the text. A letter run followed by a tone digit 1-6 is a tone
 * segment (digit included in the text); any other run — letter runs without a
 * tone digit, spaces, punctuation, and digits 0/7-9 — is plain.
 */
const SEGMENT_RE = /[A-Za-z]+[1-6]|[A-Za-z]+|[^A-Za-z]+/g;

export function parseJyutping(text: string): ToneSegment[] {
  if (text === "") {
    return [];
  }
  const segments: ToneSegment[] = [];
  for (const match of text.matchAll(SEGMENT_RE)) {
    const token = match[0];
    const tone = /^[A-Za-z]+([1-6])$/.exec(token);
    if (tone) {
      segments.push({
        kind: "tone",
        tone: Number(tone[1]) as Tone,
        text: token,
      });
    } else {
      segments.push({ kind: "plain", text: token });
    }
  }
  return segments;
}
