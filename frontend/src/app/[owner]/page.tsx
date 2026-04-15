"use client";

import { useEffect, useState } from "react";
import { useParams } from "next/navigation";
import Link from "next/link";
import { getProfile } from "@/lib/api/users";
import { listRepos } from "@/lib/api/repos";
import type { User } from "@/types/user";
import type { Repository } from "@/types/repo";
import { formatRelativeDate, formatDate } from "@/lib/utils/format";
import Avatar from "@/components/ui/Avatar";
import Spinner from "@/components/ui/Spinner";

export default function UserProfilePage() {
  const params = useParams();
  const username = params.owner as string;
  const [user, setUser] = useState<User | null>(null);
  const [repos, setRepos] = useState<Repository[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    async function load() {
      try {
        const [userRes, reposRes] = await Promise.all([
          getProfile(username),
          listRepos(username, 1, 100),
        ]);
        setUser(userRes.data || null);
        setRepos(reposRes.data || []);
      } catch {
        setError("User not found");
      } finally {
        setLoading(false);
      }
    }
    load();
  }, [username]);

  if (loading) {
    return (
      <div className="flex items-center justify-center min-h-[60vh]">
        <Spinner />
      </div>
    );
  }

  if (error || !user) {
    return (
      <div className="flex items-center justify-center min-h-[60vh]">
        <p className="text-[var(--color-text-muted)]">{error || "User not found"}</p>
      </div>
    );
  }

  return (
    <div className="mx-auto max-w-5xl px-4 sm:px-6 py-8">
      <div className="flex flex-col sm:flex-row gap-8">
        {/* Sidebar */}
        <div className="sm:w-72 shrink-0">
          <Avatar name={user.full_name || user.username} avatarUrl={user.avatar_url} size="lg" />
          <h1 className="text-xl font-bold mt-4">{user.full_name || user.username}</h1>
          <p className="text-[var(--color-text-muted)] text-sm">@{user.username}</p>
          {user.bio && (
            <p className="text-sm text-[var(--color-text-secondary)] mt-3">{user.bio}</p>
          )}
          <div className="mt-4 space-y-1.5 text-sm text-[var(--color-text-muted)]">
            {user.location && (
              <p className="flex items-center gap-2">
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><path d="M21 10c0 7-9 13-9 13s-9-6-9-13a9 9 0 0118 0z"/><circle cx="12" cy="10" r="3"/></svg>
                {user.location}
              </p>
            )}
            <p className="flex items-center gap-2">
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><rect x="3" y="4" width="18" height="18" rx="2" ry="2"/><line x1="16" y1="2" x2="16" y2="6"/><line x1="8" y1="2" x2="8" y2="6"/><line x1="3" y1="10" x2="21" y2="10"/></svg>
              Joined {formatDate(user.created_at)}
            </p>
          </div>
        </div>

        {/* Repo list */}
        <div className="flex-1 min-w-0">
          <h2 className="text-lg font-semibold mb-4">
            Repositories
            <span className="ml-2 text-sm font-normal text-[var(--color-text-muted)]">
              ({repos.length})
            </span>
          </h2>

          {repos.length === 0 ? (
            <p className="text-sm text-[var(--color-text-muted)] py-8 text-center">
              No repositories yet.
            </p>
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
                        <span className="text-base font-semibold text-emerald-400 group-hover:text-emerald-300 transition-colors">
                          {repo.name}
                        </span>
                        {repo.is_private && (
                          <span className="px-1.5 py-0.5 text-[10px] font-medium rounded border border-amber-500/30 text-amber-400 bg-amber-500/10">
                            Private
                          </span>
                        )}
                      </div>
                      {repo.description && (
                        <p className="text-sm text-[var(--color-text-muted)] mt-1 line-clamp-2">
                          {repo.description}
                        </p>
                      )}
                    </div>
                    <div className="flex items-center gap-3 ml-4 text-xs text-[var(--color-text-muted)] whitespace-nowrap">
                      {repo.star_count > 0 && (
                        <span className="flex items-center gap-1">
                          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/></svg>
                          {repo.star_count}
                        </span>
                      )}
                      <span>{formatRelativeDate(repo.updated_at)}</span>
                    </div>
                  </div>
                </Link>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
