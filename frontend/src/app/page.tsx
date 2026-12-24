import { Suspense } from "react";
import Link from "next/link";
import {
  HomeSearch,
  HomeSearchFallback,
} from "@/features/dictionary/components/HomeSearch";

export default function HomePage() {
  return (
    <main className="mx-auto max-w-3xl px-4 py-8 sm:py-12">
      <header className="mb-6 text-center sm:mb-8">
        <h1 className="text-3xl font-extrabold tracking-tight text-slate-900 sm:text-4xl">
          Say<span className="text-indigo-600">Canto</span>
        </h1>
        <p className="mt-2 text-sm text-slate-600">
          Open-source English → Cantonese dictionary with Jyutping first.
        </p>
        <nav className="mt-3">
          <Link
            href="/saved"
            className="text-sm font-medium text-indigo-600 hover:underline"
          >
            Saved words
          </Link>
        </nav>
      </header>

      <Suspense fallback={<HomeSearchFallback />}>
        <HomeSearch />
      </Suspense>
    </main>
  );
}
