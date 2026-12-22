"use client";

import { useCallback, useSyncExternalStore } from "react";
import { readSavedIds, writeSavedIds } from "../savedWords";

type Listener = () => void;

let cachedIds: string[] | null = null;
const listeners = new Set<Listener>();

function getSnapshot(): string[] {
  if (cachedIds === null) {
    cachedIds = readSavedIds();
  }
  return cachedIds;
}

function getServerSnapshot(): string[] {
  return [];
}

function emit(): void {
  for (const listener of listeners) {
    listener();
  }
}

function setIds(ids: string[]): void {
  cachedIds = ids;
  writeSavedIds(ids);
  emit();
}

function subscribe(listener: Listener): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

export interface UseSavedWords {
  /** Saved entry IDs, in the order they were saved. */
  savedIds: string[];
  isSaved: (id: string) => boolean;
  toggle: (id: string) => void;
  remove: (id: string) => void;
  clear: () => void;
}

/**
 * Saved-words store backed by LocalStorage. All consumers in the tab share one
 * snapshot via useSyncExternalStore, so every SaveButton and the Saved page
 * stay in sync without any network calls.
 */
export function useSavedWords(): UseSavedWords {
  const savedIds = useSyncExternalStore(subscribe, getSnapshot, getServerSnapshot);

  const isSaved = useCallback((id: string) => savedIds.includes(id), [savedIds]);

  const toggle = useCallback(
    (id: string) => {
      const current = getSnapshot();
      const next = current.includes(id)
        ? current.filter((saved) => saved !== id)
        : [...current, id];
      setIds(next);
    },
    []
  );

  const remove = useCallback((id: string) => {
    setIds(getSnapshot().filter((saved) => saved !== id));
  }, []);

  const clear = useCallback(() => {
    setIds([]);
  }, []);

  return { savedIds, isSaved, toggle, remove, clear };
}
