import { Fragment } from "react";
import Link from "next/link";
import { CopyButton } from "@/shared/ui/CopyButton";
import { ListenButton } from "@/shared/ui/ListenButton";
import type { DictionaryEntry, ExampleSentence } from "../types";
import { WORD_TYPE_LABELS } from "../wordTypes";
import { FrequencyBadge } from "./FrequencyBadge";
import { RegisterBadge } from "./RegisterBadge";
import { SaveButton } from "./SaveButton";
import { ToneColoredJyutping } from "./ToneColoredJyutping";

/** Runs of Chinese characters (and compatibility ideographs), tagged zh-Hant when rendered. */
const CHINESE_RUN = /[\u3400-\u9fff\uf900-\ufaff]+/g;

/**
 * Renders a mixed-language string (e.g. classifier "bui1 (杯) / zi1 (支)" or a
 * note) so Chinese characters get lang="zh-Hant" while Jyutping/English stay untagged.
 */
function ChineseText({ text }: { text: string }) {
  const parts = text.split(CHINESE_RUN);
  const matches = text.match(CHINESE_RUN) ?? [];
  return (
    <>
      {parts.map((part, i) => (
        <Fragment key={i}>
          {part}
          {matches[i] ? <span lang="zh-Hant">{matches[i]}</span> : null}
        </Fragment>
      ))}
    </>
  );
}

/** "conjunction, preposition" from wordTypes, or the curated partOfSpeech when there are none. */
function typeLabel(entry: DictionaryEntry): string {
  if (entry.wordTypes && entry.wordTypes.length > 0) {
    return entry.wordTypes.map((t) => WORD_TYPE_LABELS[t].toLowerCase()).join(", ");
  }
  return entry.partOfSpeech ?? "";
}

function exampleKey(example: ExampleSentence): string {
  return `${example.jyutping}\u0000${example.cantonese}\u0000${example.english}`;
}

function dedupeExamples(
  examples: ExampleSentence[] | undefined
): ExampleSentence[] {
  if (!examples) {
    return [];
  }
  const seen = new Set<string>();
  const result: ExampleSentence[] = [];
  for (const example of examples) {
    const key = exampleKey(example);
    if (seen.has(key)) {
      continue;
    }
    seen.add(key);
    result.push(example);
  }
  return result;
}

function charactersLabel(entry: DictionaryEntry): string {
  if (entry.simplified && entry.simplified !== entry.traditional) {
    return `${entry.traditional} · ${entry.simplified}`;
  }
  return entry.traditional;
}

function ExamplesList({ examples }: { examples: ExampleSentence[] }) {
  if (examples.length === 0) {
    return null;
  }
  return (
    <div className="mt-3 space-y-2">
      {examples.map((example) => (
        <div
          key={exampleKey(example)}
          className="rounded-lg bg-slate-50 p-3 text-sm"
        >
          <div className="flex flex-wrap items-center gap-2">
            <p className="font-medium text-indigo-900">
              <ToneColoredJyutping text={example.jyutping} />
            </p>
            <ListenButton
              text={example.cantonese}
              label={`example: ${example.cantonese}`}
            />
          </div>
          <p lang="zh-Hant" className="text-slate-600">{example.cantonese}</p>
          <p className="mt-0.5 text-slate-700">{example.english}</p>
        </div>
      ))}
    </div>
  );
}

function ReadingBody({ entry }: { entry: DictionaryEntry }) {
  return (
    <>
      <p className="mt-3 text-base font-medium text-slate-900">
        {entry.english.join("; ")}
      </p>
      {entry.classifier && (
        <p className="mt-2 text-xs text-slate-600">
          <span className="font-semibold">Classifier:</span>{" "}
          <ChineseText text={entry.classifier} />
        </p>
      )}
      {entry.notes && (
        <p className="mt-2 text-sm text-slate-600">
          <ChineseText text={entry.notes} />
        </p>
      )}
      <ExamplesList examples={dedupeExamples(entry.examples)} />
    </>
  );
}

export function EntryCard({ entries }: { entries: DictionaryEntry[] }) {
  const entry = entries[0];

  if (entries.length === 1) {
    return (
      <article className="rounded-2xl border border-slate-200 bg-white p-4 shadow-sm transition hover:border-indigo-300 sm:p-5">
        <div className="flex flex-wrap items-start justify-between gap-2 sm:gap-3">
          <div className="min-w-0 flex-1">
            <div className="flex flex-wrap items-center gap-2">
              <Link
                href={`/word/${encodeURIComponent(entry.id)}`}
                className="break-words text-xl font-bold tracking-tight text-indigo-700 hover:underline sm:text-2xl"
              >
                <ToneColoredJyutping text={entry.jyutping} />
              </Link>
              <CopyButton text={entry.jyutping} label={`Jyutping ${entry.jyutping}`} />
              <ListenButton text={entry.traditional} label={entry.traditional} />
              <SaveButton id={entry.id} label={entry.jyutping} />
            </div>
            <p className="mt-0.5 text-sm text-slate-500">
              <span lang="zh-Hant">{charactersLabel(entry)}</span>
              {typeLabel(entry) ? ` · ${typeLabel(entry)}` : ""}
            </p>
          </div>
          <div className="flex items-center gap-2">
            <FrequencyBadge band={entry.frequencyBand} />
            <RegisterBadge register={entry.register} />
          </div>
        </div>
        <ReadingBody entry={entry} />
      </article>
    );
  }

  return (
    <article className="rounded-2xl border border-slate-200 bg-white p-4 shadow-sm transition hover:border-indigo-300 sm:p-5">
      <h2 lang="zh-Hant" className="break-words text-xl font-bold tracking-tight text-slate-900 sm:text-2xl">
        {charactersLabel(entry)}
      </h2>
      <div className="mt-3 divide-y divide-slate-100">
        {entries.map((reading) => (
          <div key={reading.id} className="py-3 first:pt-0 last:pb-0">
            <div className="flex flex-wrap items-center gap-2">
              <Link
                href={`/word/${encodeURIComponent(reading.id)}`}
                className="break-words text-lg font-bold tracking-tight text-indigo-700 hover:underline"
              >
                <ToneColoredJyutping text={reading.jyutping} />
              </Link>
              <CopyButton
                text={reading.jyutping}
                label={`Jyutping ${reading.jyutping}`}
              />
              <ListenButton
                text={reading.traditional}
                label={reading.traditional}
              />
              <SaveButton id={reading.id} label={reading.jyutping} />
              <FrequencyBadge band={reading.frequencyBand} />
              <RegisterBadge register={reading.register} />
            </div>
            {typeLabel(reading) && (
              <p className="mt-0.5 text-sm text-slate-500">{typeLabel(reading)}</p>
            )}
            <ReadingBody entry={reading} />
          </div>
        ))}
      </div>
    </article>
  );
}
