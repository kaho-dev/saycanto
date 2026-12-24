/** A suggestion never starts or ends with one of these words. */
const BLOCKED = new Set(["a", "an", "the", "is", "am", "are", "it", "i", "you", "to", "do", "does"]);
const MAX_SUGGESTIONS = 6;
const MIN_SINGLES = 3;

/** Non-Latin letters, wildcards and Jyutping tone numbers. */
const NOT_ENGLISH = /[^\p{Script=Latin}\P{L}]|\p{Script=Han}|\*|\?[a-z0-9]|[a-z][1-6](?![0-9])/u;
/** Macron and caron, the tone marks of pinyin. */
const TONE_MARKS = /[\u0304\u030c]/;

/**
 * Also reads a backtick and an acute accent as apostrophes. U+02BC counts as a
 * non-Latin letter, so they are unified before any check.
 */
const normalize = (query: string) => query.toLowerCase().replace(/[\u2018\u2019\u02bc`\u00b4]/g, "'");

function isEnglish(text: string): boolean {
  return /[a-z]/.test(text) && !NOT_ENGLISH.test(text) && !TONE_MARKS.test(text.normalize("NFD"));
}

function splitWords(text: string): string[] {
  // A word starts with a letter or number, so a lone emoji mark is not one.
  const word = /[\p{L}\p{N}][\p{L}\p{M}\p{N}]*(?:'[\p{L}\p{N}][\p{L}\p{M}\p{N}]*)*/gu;
  return text.normalize("NFC").match(word) ?? [];
}

const isBlocked = (word: string) => BLOCKED.has(word.split("'")[0]);
/** As in "u s" from "U.S.": it may end a suggestion but not start one. */
const isSingleLetter = (word: string) => /^\p{L}\p{M}*$/u.test(word);

/** The distinct runs of `length` words, in text order, without the whole query. */
function runsOf(words: string[], length: number): string[] {
  const runs = new Set<string>();
  for (let start = 0; start + length <= words.length; start++) {
    const run = words.slice(start, start + length);
    if (!isSingleLetter(run[0]) && !isBlocked(run[0]) && !isBlocked(run[length - 1])) {
      runs.add(run.join(" "));
    }
  }
  runs.delete(words.join(" "));
  return [...runs].filter((run) => /\p{L}/u.test(run));
}

/** Parts of an English query to try when the whole of it finds nothing. */
export function shorterSearches(query: string): string[] {
  const text = normalize(query);
  if (!isEnglish(text)) {
    return [];
  }
  const words = splitWords(text);
  const phrases = [...runsOf(words, 2), ...runsOf(words, 3)];
  const singles = runsOf(words, 1);
  const singleCount = Math.min(singles.length, Math.max(MIN_SINGLES, MAX_SUGGESTIONS - phrases.length));
  const longest = new Set([...singles].sort((a, b) => b.length - a.length).slice(0, singleCount));
  return [
    ...phrases.slice(0, MAX_SUGGESTIONS - singleCount),
    ...singles.filter((word) => longest.has(word)),
  ];
}
