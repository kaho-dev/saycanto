"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { useSearchParams } from "next/navigation";
import { searchDictionary } from "../api/dictionaryApi";
import {
  buildSearchAddress,
  parseSearchAddress,
  rememberSearchAddress,
  type SearchFilters,
} from "../searchAddress";
import type { DictionaryEntry, RegisterType, WordType } from "../types";

export interface UseSearchState {
  query: string;
  setQuery: (q: string) => void;
  register: RegisterType;
  setRegister: (r: RegisterType) => void;
  wordType: WordType | "";
  setWordType: (t: WordType | "") => void;
  commonOnly: boolean;
  setCommonOnly: (v: boolean) => void;
  entries: DictionaryEntry[];
  total: number;
  typeCounts: Partial<Record<WordType, number>>;
  untyped: number;
  /** The base form the last answer also searched for, or "". */
  baseForm: string;
  /** True when the results shown answer the current query and filters. */
  settled: boolean;
  loading: boolean;
  error: string | null;
}

/** Minimum time between address writes; browsers limit how often history can change. */
const WRITE_INTERVAL_MS = 800;

/** Keeps the home page address and the tab's last search in step with the filters. */
function useSearchAddress(
  { query, register, wordType, commonOnly }: SearchFilters,
  onPopState: (filters: SearchFilters) => void
) {
  const flush = useRef<(() => void) | null>(null);
  const lastWrite = useRef(-Infinity);

  useEffect(() => {
    const address = buildSearchAddress({ query, register, wordType, commonOnly });
    rememberSearchAddress(address);
    const current = parseSearchAddress(new URLSearchParams(window.location.search));
    if (address === buildSearchAddress(current)) {
      return;
    }

    const write = () => {
      flush.current = null;
      if (window.location.pathname !== "/") {
        return;
      }
      lastWrite.current = Date.now();
      try {
        window.history.replaceState(null, "", address);
      } catch {
        // Safari throws when history changes too often.
      }
    };
    const wait = lastWrite.current + WRITE_INTERVAL_MS - Date.now();
    if (wait <= 0) {
      write();
      return;
    }
    const timer = setTimeout(write, wait);
    flush.current = () => {
      clearTimeout(timer);
      write();
    };
    return () => {
      clearTimeout(timer);
      flush.current = null;
    };
  }, [query, register, wordType, commonOnly]);

  useEffect(() => {
    // A write that fires while a link's page loads makes Next drop the navigation.
    const handleClick = (event: MouseEvent) => {
      if (event.target instanceof Element && event.target.closest("a[href]")) {
        flush.current?.();
      }
    };
    const handlePopState = () => {
      if (window.location.pathname === "/") {
        onPopState(parseSearchAddress(new URLSearchParams(window.location.search)));
      }
    };
    document.addEventListener("click", handleClick, true);
    window.addEventListener("popstate", handlePopState);
    return () => {
      document.removeEventListener("click", handleClick, true);
      window.removeEventListener("popstate", handlePopState);
    };
  }, [onPopState]);
}

export function useSearch(debounceMs = 200): UseSearchState {
  // Read once: copying later address changes back into state would overwrite typing.
  const params = useSearchParams();
  const [initial] = useState(() => parseSearchAddress(params));
  const [query, setQuery] = useState(initial.query);
  const [register, setRegister] = useState<RegisterType>(initial.register);
  const [wordType, setWordType] = useState<WordType | "">(initial.wordType);
  const [commonOnly, setCommonOnly] = useState(initial.commonOnly);
  const [entries, setEntries] = useState<DictionaryEntry[]>([]);
  const [total, setTotal] = useState(0);
  const [typeCounts, setTypeCounts] = useState<Partial<Record<WordType, number>>>({});
  const [untyped, setUntyped] = useState(0);
  const [baseForm, setBaseForm] = useState("");
  const [answeredKey, setAnsweredKey] = useState("");
  const [loading, setLoading] = useState(initial.query.trim() !== "");
  const [error, setError] = useState<string | null>(null);

  const restore = useCallback((filters: SearchFilters) => {
    setQuery(filters.query);
    setRegister(filters.register);
    setWordType(filters.wordType);
    setCommonOnly(filters.commonOnly);
  }, []);
  useSearchAddress({ query, register, wordType, commonOnly }, restore);
  const searchKey = JSON.stringify([query.trim(), register, wordType, commonOnly]);

  useEffect(() => {
    const trimmed = query.trim();
    if (!trimmed) {
      setEntries([]);
      setTotal(0);
      setTypeCounts({});
      setUntyped(0);
      setBaseForm("");
      setAnsweredKey("");
      setError(null);
      setLoading(false);
      return;
    }

    const controller = new AbortController();
    const timer = setTimeout(async () => {
      setLoading(true);
      setError(null);
      try {
        const res = await searchDictionary({
          query: trimmed,
          register,
          wordType,
          common: commonOnly,
          signal: controller.signal,
        });
        setEntries(res.entries);
        setTotal(res.total);
        setTypeCounts(res.typeCounts ?? {});
        setUntyped(res.untyped ?? 0);
        setBaseForm(res.baseForm ?? "");
        setAnsweredKey(searchKey);
      } catch (err) {
        if ((err as Error).name !== "AbortError") {
          setError(err instanceof Error ? err.message : "Search failed");
        }
      } finally {
        if (!controller.signal.aborted) {
          setLoading(false);
        }
      }
    }, debounceMs);

    return () => {
      clearTimeout(timer);
      controller.abort();
    };
  }, [query, register, wordType, commonOnly, searchKey, debounceMs]);

  return {
    query,
    setQuery,
    register,
    setRegister,
    wordType,
    setWordType,
    commonOnly,
    setCommonOnly,
    entries,
    total,
    typeCounts,
    untyped,
    baseForm,
    settled: answeredKey === searchKey && !loading && !error,
    loading,
    error,
  };
}
