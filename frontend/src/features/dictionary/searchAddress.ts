import type { RegisterType, WordType } from "./types";
import { WORD_TYPES } from "./wordTypes";

const LAST_SEARCH_KEY = "saycanto:last-search";
/** A longer query is left out of the address. */
const MAX_QUERY_LENGTH = 200;

export interface SearchFilters {
  query: string;
  register: RegisterType;
  wordType: WordType | "";
  commonOnly: boolean;
}

/** Reads the filters from address parameters; unknown values become the default. */
export function parseSearchAddress(params: {
  get(name: string): string | null;
}): SearchFilters {
  const register = params.get("register");
  const type = params.get("type");
  return {
    query: params.get("q") ?? "",
    register: register === "spoken" || register === "formal" ? register : "",
    wordType: WORD_TYPES.find((t) => t === type) ?? "",
    commonOnly: params.get("common") === "true",
  };
}

/** The home page address for these filters, without the default values. */
export function buildSearchAddress(filters: SearchFilters): string {
  const params = new URLSearchParams();
  const query = filters.query.trim();
  if (query && [...query].length <= MAX_QUERY_LENGTH) {
    params.set("q", query);
  }
  if (filters.register) {
    params.set("register", filters.register);
  }
  if (filters.wordType) {
    params.set("type", filters.wordType);
  }
  if (filters.commonOnly) {
    params.set("common", "true");
  }
  const search = params.toString();
  return search ? `/?${search}` : "/";
}

/** Remembers the search for this tab. Never throws. */
export function rememberSearchAddress(address: string): void {
  try {
    window.sessionStorage.setItem(LAST_SEARCH_KEY, address);
  } catch {
    // Storage may be full or unavailable.
  }
}

/**
 * The last search in this tab, or "/". The stored value is rebuilt from its
 * parameters, so it can never lead off the site.
 */
export function lastSearchAddress(): string {
  let stored = "";
  try {
    stored = window.sessionStorage.getItem(LAST_SEARCH_KEY) ?? "";
  } catch {
    return "/";
  }
  const start = stored.indexOf("?");
  const search = start === -1 ? "" : stored.slice(start + 1);
  return buildSearchAddress(parseSearchAddress(new URLSearchParams(search)));
}
