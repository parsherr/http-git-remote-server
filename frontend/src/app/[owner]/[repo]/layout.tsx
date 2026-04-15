"use client";

import Link from "next/link";
import { useParams, usePathname } from "next/navigation";
import type { ReactNode } from "react";

export default function RepoLayout({ children }: { children: ReactNode }) {
  const params = useParams();
  const pathname = usePathname();
  const owner = params.owner as string;
  const repo = params.repo as string;

  const isCodeTab =
    !pathname.includes("/commits/") || pathname === `/${owner}/${repo}`;
  const isCommitsTab = pathname.includes("/commits/");

  return (
    <div className="mx-auto max-w-6xl px-4 sm:px-6 py-6">
      {/* Repo Header */}
      <div className="flex items-center gap-2 mb-4">
        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" className="text-[var(--color-text-muted)]">
          <path d="M15 22v-4a4.8 4.8 0 0 0-1-3.5c3 0 6-2 6-5.5.08-1.25-.27-2.48-1-3.5.28-1.15.28-2.35 0-3.5 0 0-1 0-3 1.5-2.64-.5-5.36-.5-8 0C6 2 5 2 5 2c-.3 1.15-.3 2.35 0 3.5A5.403 5.403 0 0 0 4 9c0 3.5 3 5.5 6 5.5-.39.49-.68 1.05-.85 1.65-.17.6-.22 1.23-.15 1.85v4" />
          <path d="M9 18c-4.51 2-5-2-7-2" />
        </svg>
        <Link href={`/${owner}`} className="text-emerald-400 hover:text-emerald-300 font-medium transition-colors">
          {owner}
        </Link>
        <span className="text-[var(--color-text-muted)]">/</span>
        <Link href={`/${owner}/${repo}`} className="text-emerald-400 hover:text-emerald-300 font-bold transition-colors">
          {repo}
        </Link>
      </div>

      {/* Tab Navigation */}
      <div className="flex items-center gap-1 border-b border-[var(--color-border)] mb-6">
        <Link
          href={`/${owner}/${repo}`}
          className={`px-4 py-2.5 text-sm font-medium border-b-2 transition-colors ${
            isCodeTab && !isCommitsTab
              ? "border-emerald-400 text-[var(--color-text)]"
              : "border-transparent text-[var(--color-text-muted)] hover:text-[var(--color-text-secondary)]"
          }`}
        >
          <span className="flex items-center gap-2">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
              <polyline points="16 18 22 12 16 6" />
              <polyline points="8 6 2 12 8 18" />
            </svg>
            Code
          </span>
        </Link>
        <Link
          href={`/${owner}/${repo}/commits/main`}
          className={`px-4 py-2.5 text-sm font-medium border-b-2 transition-colors ${
            isCommitsTab
              ? "border-emerald-400 text-[var(--color-text)]"
              : "border-transparent text-[var(--color-text-muted)] hover:text-[var(--color-text-secondary)]"
          }`}
        >
          <span className="flex items-center gap-2">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
              <circle cx="12" cy="12" r="3" />
              <line x1="3" y1="12" x2="9" y2="12" />
              <line x1="15" y1="12" x2="21" y2="12" />
            </svg>
            Commits
          </span>
        </Link>
      </div>

      {children}
    </div>
  );
}
