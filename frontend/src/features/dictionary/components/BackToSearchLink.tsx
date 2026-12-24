"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { lastSearchAddress } from "../searchAddress";

/** Link back to the home page with the tab's last search. */
export function BackToSearchLink() {
  const [href, setHref] = useState("/");

  // sessionStorage is only there in the browser, so read it after the first render.
  useEffect(() => {
    setHref(lastSearchAddress());
  }, []);

  return (
    <Link
      href={href}
      className="mb-6 inline-block text-sm font-medium text-indigo-600 hover:underline"
    >
      ← Back to search
    </Link>
  );
}
