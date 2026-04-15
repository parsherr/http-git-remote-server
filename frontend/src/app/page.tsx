"use client";

import Link from "next/link";
import { useAuth } from "@/contexts/AuthContext";
import { useEffect, useState } from "react";
import { listRepos } from "@/lib/api/repos";
import type { Repository } from "@/types/repo";
import { formatRelativeDate } from "@/lib/utils/format";
import Spinner from "@/components/ui/Spinner";

export default function HomePage() {
  const { user, isAuthenticated, isLoading } = useAuth();
  const [repos, setRepos] = useState<Repository[]>([]);
  const [loadingRepos, setLoadingRepos] = useState(false);

  useEffect(() => {
    if (isAuthenticated && user) {
      setLoadingRepos(true);
      listRepos(user.username, 1, 10)
        .then((res) => setRepos(res.data || []))
        .catch(() => {})
        .finally(() => setLoadingRepos(false));
    }
  }, [isAuthenticated, user]);

  if (isLoading) {
    return (
      <div className="flex items-center justify-center min-h-[60vh]">
        <Spinner />
      </div>
    );
  }

  // Authenticated: Dashboard
  if (isAuthenticated && user) {
    return (
      <div className="mx-auto max-w-5xl px-4 sm:px-6 py-8">
        <div className="flex items-center justify-between mb-8">
          <div>
            <h1 className="text-2xl font-bold text-[var(--color-text)]">
              Welcome back, {user.full_name || user.username}
            </h1>
            <p className="text-[var(--color-text-muted)] mt-1">
              Here are your recent repositories
            </p>
          </div>
          <Link
            href="/new"
            className="inline-flex items-center gap-2 px-4 py-2 text-sm font-medium rounded-lg bg-gradient-to-r from-emerald-500 to-cyan-500 text-white hover:from-emerald-400 hover:to-cyan-400 transition-all shadow-lg shadow-emerald-500/25"
          >
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
              <path d="M12 5v14M5 12h14" />
            </svg>
            New repository
          </Link>
        </div>

        {loadingRepos ? (
          <div className="flex items-center justify-center py-12">
            <Spinner />
          </div>
        ) : repos.length === 0 ? (
          <div className="text-center py-16 border border-dashed border-[var(--color-border)] rounded-xl">
            <div className="w-16 h-16 mx-auto mb-4 rounded-2xl bg-[var(--color-surface-hover)] flex items-center justify-center">
              <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" className="text-[var(--color-text-muted)]">
                <path d="M15 22v-4a4.8 4.8 0 0 0-1-3.5c3 0 6-2 6-5.5.08-1.25-.27-2.48-1-3.5.28-1.15.28-2.35 0-3.5 0 0-1 0-3 1.5-2.64-.5-5.36-.5-8 0C6 2 5 2 5 2c-.3 1.15-.3 2.35 0 3.5A5.403 5.403 0 0 0 4 9c0 3.5 3 5.5 6 5.5-.39.49-.68 1.05-.85 1.65-.17.6-.22 1.23-.15 1.85v4" />
                <path d="M9 18c-4.51 2-5-2-7-2" />
              </svg>
            </div>
            <h3 className="text-lg font-medium text-[var(--color-text)]">No repositories yet</h3>
            <p className="text-sm text-[var(--color-text-muted)] mt-1">
              Create your first repository to get started.
            </p>
            <Link
              href="/new"
              className="inline-flex items-center gap-2 mt-4 px-4 py-2 text-sm font-medium rounded-lg bg-gradient-to-r from-emerald-500 to-cyan-500 text-white hover:from-emerald-400 hover:to-cyan-400 transition-all"
            >
              Create repository
            </Link>
          </div>
        ) : (
          <div className="space-y-2">
            {repos.map((repo) => (
              <Link
                key={repo.id}
                href={`/${repo.owner}/${repo.name}`}
                className="block p-4 rounded-xl border border-[var(--color-border)] hover:border-[var(--color-border-hover)] bg-[var(--color-surface)] hover:bg-[var(--color-surface-hover)] transition-all group"
              >
                <div className="flex items-start justify-between">
                  <div className="min-w-0">
                    <div className="flex items-center gap-2">
                      <span className="text-base font-semibold text-emerald-400 group-hover:text-emerald-300 transition-colors truncate">
                        {repo.owner}/{repo.name}
                      </span>
                      {repo.is_private && (
                        <span className="px-1.5 py-0.5 text-[10px] font-medium rounded border border-amber-500/30 text-amber-400 bg-amber-500/10">
                          Private
                        </span>
                      )}
                    </div>
                    {repo.description && (
                      <p className="text-sm text-[var(--color-text-muted)] mt-1 line-clamp-1">
                        {repo.description}
                      </p>
                    )}
                  </div>
                  <span className="text-xs text-[var(--color-text-muted)] whitespace-nowrap ml-4">
                    {formatRelativeDate(repo.updated_at)}
                  </span>
                </div>
              </Link>
            ))}
          </div>
        )}
      </div>
    );
  }

  // Guest: Landing page
  return (
    <div className="flex flex-col items-center justify-center min-h-[70vh] px-4 text-center">
      <div className="w-20 h-20 rounded-2xl bg-gradient-to-br from-emerald-400 to-cyan-500 flex items-center justify-center mb-8 shadow-2xl shadow-emerald-500/30">
        <svg width="40" height="40" viewBox="0 0 24 24" fill="none" stroke="white" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
          <path d="M15 22v-4a4.8 4.8 0 0 0-1-3.5c3 0 6-2 6-5.5.08-1.25-.27-2.48-1-3.5.28-1.15.28-2.35 0-3.5 0 0-1 0-3 1.5-2.64-.5-5.36-.5-8 0C6 2 5 2 5 2c-.3 1.15-.3 2.35 0 3.5A5.403 5.403 0 0 0 4 9c0 3.5 3 5.5 6 5.5-.39.49-.68 1.05-.85 1.65-.17.6-.22 1.23-.15 1.85v4" />
          <path d="M9 18c-4.51 2-5-2-7-2" />
        </svg>
      </div>
      <h1 className="text-4xl sm:text-5xl font-bold tracking-tight">
        <span className="bg-gradient-to-r from-emerald-400 to-cyan-400 bg-clip-text text-transparent">
          SetScript
        </span>
      </h1>
      <p className="text-lg text-[var(--color-text-muted)] mt-4 max-w-md">
        A modern, self-hosted Git platform. Host your repositories, collaborate with your team.
      </p>
      <div className="flex items-center gap-3 mt-8">
        <Link
          href="/register"
          className="px-6 py-3 text-sm font-medium rounded-xl bg-gradient-to-r from-emerald-500 to-cyan-500 text-white hover:from-emerald-400 hover:to-cyan-400 transition-all shadow-lg shadow-emerald-500/25"
        >
          Get started
        </Link>
        <Link
          href="/login"
          className="px-6 py-3 text-sm font-medium rounded-xl border border-[var(--color-border)] text-[var(--color-text-secondary)] hover:text-[var(--color-text)] hover:border-[var(--color-border-hover)] transition-colors"
        >
          Sign in
        </Link>
      </div>
    </div>
  );
}
